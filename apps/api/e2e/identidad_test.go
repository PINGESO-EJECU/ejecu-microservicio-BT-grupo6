package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	correoAdminE2E = "admin-e2e@base-tecnica.test"
	claveAdminE2E  = "clave-admin-e2e"
	claveNuevaE2E  = "clave-cuenta-nueva-e2e"
	rutaUsuarios   = "/api/usuarios"
	rutaRoles      = "/api/roles"
	idInexistente  = "99999999-9999-4999-8999-999999999999"
)

// clienteE2E envía peticiones con la cookie de sesión que se le asigne.
type clienteE2E struct {
	t         *testing.T
	direccion string
	sesion    string
	http      http.Client
}

func nuevoCliente(t *testing.T, direccion string) *clienteE2E {
	return &clienteE2E{t: t, direccion: direccion, http: http.Client{Timeout: 10 * time.Second}}
}

func (c *clienteE2E) enviar(metodo, ruta, cuerpo string) (int, []byte) {
	c.t.Helper()
	codigo, datos, _ := c.enviarConCabeceras(metodo, ruta, cuerpo, nil)
	return codigo, datos
}

func (c *clienteE2E) enviarConCabeceras(metodo, ruta, cuerpo string, cabeceras map[string]string) (int, []byte, http.Header) {
	c.t.Helper()
	peticion, err := http.NewRequest(metodo, c.direccion+ruta, strings.NewReader(cuerpo))
	if err != nil {
		c.t.Fatal(err)
	}
	if cuerpo != "" {
		peticion.Header.Set("Content-Type", "application/json")
	}
	for nombre, valor := range cabeceras {
		peticion.Header.Set(nombre, valor)
	}
	if c.sesion != "" {
		peticion.AddCookie(&http.Cookie{Name: "sesion", Value: c.sesion})
	}

	respuesta, err := c.http.Do(peticion)
	if err != nil {
		c.t.Fatal(err)
	}
	defer respuesta.Body.Close()
	datos, err := io.ReadAll(respuesta.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return respuesta.StatusCode, datos, respuesta.Header
}

// iniciarSesion devuelve el código de la respuesta y, si fue 200, deja la cookie en el cliente.
func (c *clienteE2E) iniciarSesion(correo, clave string) int {
	c.t.Helper()
	cuerpo := fmt.Sprintf(`{"correo":%q,"clave":%q}`, correo, clave)
	peticion, err := http.NewRequest(http.MethodPost, c.direccion+"/api/sesiones", strings.NewReader(cuerpo))
	if err != nil {
		c.t.Fatal(err)
	}
	peticion.Header.Set("Content-Type", "application/json")

	respuesta, err := c.http.Do(peticion)
	if err != nil {
		c.t.Fatal(err)
	}
	defer respuesta.Body.Close()
	for _, cookie := range respuesta.Cookies() {
		if cookie.Name == "sesion" && respuesta.StatusCode == http.StatusOK {
			c.sesion = cookie.Value
		}
	}
	return respuesta.StatusCode
}

type usuarioE2E struct {
	ID     string `json:"id"`
	Correo string `json:"correo"`
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
	Activo bool   `json:"activo"`
}

func leerUsuario(t *testing.T, datos []byte) usuarioE2E {
	t.Helper()
	var usuario usuarioE2E
	if err := json.Unmarshal(datos, &usuario); err != nil || usuario.ID == "" {
		t.Fatalf("respuesta de usuario inválida: %v %s", err, datos)
	}
	return usuario
}

func cuerpoNuevoUsuario(correo, nombre, clave, rol string) string {
	return fmt.Sprintf(`{"correo":%q,"nombre":%q,"clave":%q,"rol":%q}`, correo, nombre, clave, rol)
}

func probarIdentidad(t *testing.T, ctx context.Context, conexion *pgx.Conn, direccion string, reporte *strings.Builder) {
	t.Helper()
	idAdmin := crearCuenta(t, ctx, conexion, correoAdminE2E, "administrador", claveAdminE2E, true)

	paso := func(nombre string, codigo int) {
		anotar(reporte, nombre, strconv.Itoa(codigo))
	}

	anonimo := nuevoCliente(t, direccion)
	codigo, _ := anonimo.enviar(http.MethodGet, rutaRoles, "")
	paso("Listar roles sin sesión", codigo)

	admin := nuevoCliente(t, direccion)
	paso("Inicio de sesión del administrador", admin.iniciarSesion(correoAdminE2E, claveAdminE2E))
	verificarPermisosJWTAdmin(t, admin.sesion)

	codigo, datos := admin.enviar(http.MethodGet, rutaRoles, "")
	paso("Listar roles con sus permisos", codigo)
	verificarRolesDesdeBase(t, datos)

	codigo, _ = admin.enviar(http.MethodGet, rutaUsuarios, "")
	paso("Listar usuarios", codigo)

	// Correo con mayúsculas y espacios: se guarda normalizado.
	codigo, datos = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("  Nueva.Cuenta@Base-Tecnica.test ", " Nueva Cuenta ", claveNuevaE2E, "operador"))
	paso("Crear usuario válido", codigo)
	creado := leerUsuario(t, datos)
	if creado.Correo != "nueva.cuenta@base-tecnica.test" || creado.Nombre != "Nueva Cuenta" || creado.Rol != "operador" || !creado.Activo {
		t.Fatalf("el usuario creado no quedó normalizado: %+v", creado)
	}
	verificarHashGuardado(t, ctx, conexion, creado.ID, reporte)

	nueva := nuevoCliente(t, direccion)
	paso("Inicio de sesión con la cuenta creada", nueva.iniciarSesion(creado.Correo, claveNuevaE2E))
	codigo, _ = nueva.enviar(http.MethodGet, rutaUsuarios, "")
	paso("La cuenta creada (operador) lista usuarios", codigo)
	codigo, _ = nueva.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("intruso@base-tecnica.test", "Intruso", claveNuevaE2E, "administrador"))
	paso("La cuenta creada (operador) intenta crear un administrador", codigo)

	codigo, _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("NUEVA.CUENTA@base-tecnica.test", "Copia", claveNuevaE2E, "operador"))
	paso("Crear usuario con el mismo correo en mayúsculas", codigo)
	codigo, _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("otro@base-tecnica.test", "Otro", claveNuevaE2E, "superadmin"))
	paso("Crear usuario con rol inexistente", codigo)
	codigo, _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("otro@base-tecnica.test", "   ", claveNuevaE2E, "operador"))
	paso("Crear usuario con nombre en blanco", codigo)
	codigo, _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("otro@base-tecnica.test", "Otro", strings.Repeat("c", 73), "operador"))
	paso("Crear usuario con clave de 73 bytes", codigo)

	rutaCreado := rutaUsuarios + "/" + creado.ID
	codigo, _ = admin.enviar(http.MethodGet, rutaCreado, "")
	paso("Consultar usuario creado", codigo)
	codigo, _ = admin.enviar(http.MethodGet, rutaUsuarios+"/"+idInexistente, "")
	paso("Consultar usuario inexistente", codigo)

	codigo, _ = admin.enviar(http.MethodPatch, rutaCreado, `{"nombre":"Cuenta Renombrada"}`)
	paso("Renombrar usuario", codigo)
	codigo, _ = admin.enviar(http.MethodPatch, rutaCreado, `{"rol":"superadmin"}`)
	paso("Actualizar usuario con rol inexistente", codigo)
	codigo, _ = admin.enviar(http.MethodPatch, rutaUsuarios+"/"+idInexistente, `{"nombre":"Nadie"}`)
	paso("Actualizar usuario inexistente", codigo)

	codigo, datos = admin.enviar(http.MethodPatch, rutaCreado, `{"activo":false}`)
	paso("Desactivar usuario", codigo)
	desactivado := leerUsuario(t, datos)
	if desactivado.Activo || desactivado.Nombre != "Cuenta Renombrada" || desactivado.Rol != "operador" {
		t.Fatalf("desactivar cambió más campos de los pedidos: %+v", desactivado)
	}

	// El token de la cuenta sigue firmado y vigente, pero la cuenta ya no.
	codigo, _ = nueva.enviar(http.MethodGet, rutaUsuarios, "")
	paso("La sesión previa de la cuenta desactivada lista usuarios", codigo)
	paso("Inicio de sesión con la cuenta desactivada", nuevoCliente(t, direccion).iniciarSesion(creado.Correo, claveNuevaE2E))

	// Quien administra no puede dejarse sin acceso a sí mismo.
	rutaAdmin := rutaUsuarios + "/" + idAdmin
	codigo, _ = admin.enviar(http.MethodPatch, rutaAdmin, `{"activo":false}`)
	paso("El administrador intenta desactivar su propia cuenta", codigo)
	codigo, _ = admin.enviar(http.MethodPatch, rutaAdmin, `{"rol":"invitado"}`)
	paso("El administrador intenta quitarse el rol", codigo)
	codigo, _ = admin.enviar(http.MethodGet, rutaUsuarios, "")
	paso("El administrador sigue listando usuarios", codigo)

	probarAltasSimultaneas(t, ctx, conexion, admin, reporte)
	probarIdempotencia(t, ctx, conexion, admin, reporte)
	verificarAuditoria(t, ctx, conexion, idAdmin, reporte)
}

// verificarPermisosJWTAdmin confirma que el token del administrador incluye el permiso que
// exige Productos para crear, editar y eliminar, y la audiencia que valida ese servicio.
func verificarPermisosJWTAdmin(t *testing.T, token string) {
	t.Helper()
	var claims struct {
		Permisos []string `json:"permisos"`
		jwt.RegisteredClaims
	}
	if _, _, err := jwt.NewParser().ParseUnverified(token, &claims); err != nil {
		t.Fatalf("leer los claims del JWT del administrador: %v", err)
	}
	if !slices.Contains(claims.Permisos, "productos:administrar") {
		t.Fatalf("el JWT del administrador no incluye productos:administrar: %v", claims.Permisos)
	}
	if !slices.Contains(claims.Audience, "productos") {
		t.Fatalf("el JWT del administrador no incluye la audiencia productos: %v", claims.Audience)
	}
}

// verificarRolesDesdeBase confirma que el catálogo sale de PostgreSQL y no de datos fijos.
func verificarRolesDesdeBase(t *testing.T, datos []byte) {
	t.Helper()
	var roles []struct {
		Nombre   string   `json:"nombre"`
		Permisos []string `json:"permisos"`
	}
	if err := json.Unmarshal(datos, &roles); err != nil {
		t.Fatal(err)
	}
	permisos := map[string][]string{}
	for _, rol := range roles {
		permisos[rol.Nombre] = rol.Permisos
	}

	esperados := map[string][]string{
		"administrador": {
			"auditoria:leer", "boletas:anular", "boletas:consultar", "boletas:emitir",
			"catalogo:administrar", "catalogo:operar",
			"historial:consultar", "inventario:consultar", "inventario:operar",
			"iva:consultar", "iva:exportar", "iva:operar", "productos:administrar",
			"reportes:operar", "roles:leer", "sesiones:leer",
			"stock:administrar", "stock:consultar", "stock:operar",
			"usuarios:crear", "usuarios:editar", "usuarios:leer",
			"ventas:consultar", "ventas:operar",
		},
		"auditor": {
			"auditoria:leer", "boletas:consultar", "historial:consultar", "inventario:consultar",
			"iva:consultar", "iva:exportar",
			"roles:leer", "sesiones:leer", "stock:consultar", "usuarios:leer", "ventas:consultar",
		},
		"invitado": {"sesiones:leer"},
		"operador": {
			"boletas:consultar", "boletas:emitir", "catalogo:operar",
			"historial:consultar", "inventario:consultar", "inventario:operar",
			"iva:consultar", "iva:operar", "reportes:operar",
			"roles:leer", "sesiones:leer", "stock:consultar", "stock:operar",
			"usuarios:leer", "ventas:consultar", "ventas:operar",
		},
	}
	if len(permisos) != len(esperados) {
		t.Fatalf("catálogo de roles inesperado: %v", permisos)
	}
	for rol, esperado := range esperados {
		if !slices.Equal(permisos[rol], esperado) {
			t.Fatalf("permisos de %s: se esperaba %v y llegó %v", rol, esperado, permisos[rol])
		}
	}
}

// verificarHashGuardado revisa en la tabla que la clave quedó como hash bcrypt con el costo del servicio.
func verificarHashGuardado(t *testing.T, ctx context.Context, conexion *pgx.Conn, id string, reporte *strings.Builder) {
	t.Helper()
	var hash string
	if err := conexion.QueryRow(ctx, "SELECT clave_hash FROM usuarios WHERE id = $1", id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	costo, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		t.Fatalf("la clave no quedó guardada como hash bcrypt: %v", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(claveNuevaE2E)) != nil {
		t.Fatal("el hash guardado no corresponde a la clave enviada")
	}
	anotar(reporte, "Costo bcrypt del hash guardado en PostgreSQL", strconv.Itoa(costo))
}

// probarAltasSimultaneas envía a la vez dos altas con el mismo correo en distinta capitalización:
// el índice único sobre lower(correo) debe dejar pasar solo una.
func probarAltasSimultaneas(t *testing.T, ctx context.Context, conexion *pgx.Conn, admin *clienteE2E, reporte *strings.Builder) {
	t.Helper()
	correos := []string{"carrera@base-tecnica.test", "CARRERA@base-tecnica.test"}

	codigos := make([]int, len(correos))
	partida := make(chan struct{})
	var grupo sync.WaitGroup
	for i, correo := range correos {
		grupo.Go(func() {
			<-partida
			codigos[i], _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario(correo, "Carrera", claveNuevaE2E, "invitado"))
		})
	}
	close(partida)
	grupo.Wait()

	slices.Sort(codigos)
	var filas int
	if err := conexion.QueryRow(ctx, "SELECT count(*) FROM usuarios WHERE lower(correo) = 'carrera@base-tecnica.test'").Scan(&filas); err != nil {
		t.Fatal(err)
	}
	anotar(reporte, "Dos altas simultáneas con el mismo correo", fmt.Sprintf("%v, %d fila en PostgreSQL", codigos, filas))
}

// probarIdempotencia reintenta altas con Idempotency-Key, como haría un cliente al que se le cortó
// la respuesta. Ningún reintento puede crear una segunda cuenta ni otro registro de auditoría.
func probarIdempotencia(t *testing.T, ctx context.Context, conexion *pgx.Conn, admin *clienteE2E, reporte *strings.Builder) {
	t.Helper()
	alta := func(paso, clave, correo, nombre string) (int, string) {
		t.Helper()
		codigo, datos, cabeceras := admin.enviarConCabeceras(http.MethodPost, rutaUsuarios,
			cuerpoNuevoUsuario(correo, nombre, claveNuevaE2E, "operador"), map[string]string{"Idempotency-Key": clave})
		repetida := cabeceras.Get("Idempotent-Replayed")
		if repetida == "" {
			repetida = "sin cabecera"
		}
		anotar(reporte, paso, fmt.Sprintf("%d, Idempotent-Replayed: %s", codigo, repetida))
		if codigo != http.StatusCreated {
			return codigo, ""
		}
		return codigo, leerUsuario(t, datos).ID
	}
	contar := func(correo string) string {
		t.Helper()
		var cuentas, auditorias int
		err := conexion.QueryRow(ctx, `
			SELECT (SELECT count(*) FROM usuarios WHERE lower(correo) = $1),
			       (SELECT count(*) FROM auditoria WHERE accion = 'usuarios.crear' AND detalle->>'correo' = $1)`,
			correo).Scan(&cuentas, &auditorias)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%d cuenta y %d registro de auditoría en PostgreSQL", cuentas, auditorias)
	}

	_, primera := alta("Alta con Idempotency-Key", "alta-ana-1", "ana.idem@base-tecnica.test", "Ana Idem")
	_, reintento := alta("Reintento con la misma clave y los mismos datos", "alta-ana-1", " ANA.IDEM@base-tecnica.test ", "Ana Idem")
	if reintento != primera {
		t.Fatalf("el reintento devolvió otra cuenta: %s y %s", primera, reintento)
	}
	alta("Reintento con la misma clave y otro nombre", "alta-ana-1", "ana.idem@base-tecnica.test", "Ana Otra")
	alta("Idempotency-Key de 256 caracteres", strings.Repeat("k", 256), "ana.larga@base-tecnica.test", "Ana Larga")
	codigo, _ := admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("ana.idem@base-tecnica.test", "Ana Idem", claveNuevaE2E, "operador"))
	anotar(reporte, "El mismo alta sin Idempotency-Key", strconv.Itoa(codigo))
	anotar(reporte, "Después de los reintentos", contar("ana.idem@base-tecnica.test"))

	// Dos reintentos simultáneos: el segundo espera al primero y devuelve la misma cuenta.
	ids := make([]string, 2)
	codigos := make([]int, 2)
	partida := make(chan struct{})
	var grupo sync.WaitGroup
	for i := range ids {
		grupo.Go(func() {
			<-partida
			var datos []byte
			codigos[i], datos, _ = admin.enviarConCabeceras(http.MethodPost, rutaUsuarios,
				cuerpoNuevoUsuario("simultanea@base-tecnica.test", "Simultánea", claveNuevaE2E, "invitado"),
				map[string]string{"Idempotency-Key": "alta-simultanea"})
			if codigos[i] == http.StatusCreated {
				ids[i] = leerUsuario(t, datos).ID
			}
		})
	}
	close(partida)
	grupo.Wait()
	if ids[0] == "" || ids[0] != ids[1] {
		t.Fatalf("los reintentos simultáneos no devolvieron la misma cuenta: %v %v", codigos, ids)
	}
	anotar(reporte, "Dos altas simultáneas con la misma Idempotency-Key", fmt.Sprintf("%v, la misma cuenta, %s", codigos, contar("simultanea@base-tecnica.test")))
}

// verificarAuditoria lista los cambios a usuarios registrados a nombre del administrador. Las
// operaciones rechazadas no dejan registro, porque la auditoría va en la misma transacción que el
// cambio. Sus inicios de sesión se revisan en verificarAuditoriaDeSesiones.
func verificarAuditoria(t *testing.T, ctx context.Context, conexion *pgx.Conn, idAdmin string, reporte *strings.Builder) {
	t.Helper()
	filas, err := conexion.Query(ctx, `
		SELECT a.accion, a.recurso, a.detalle::text, u.id IS NOT NULL
		FROM auditoria a
		LEFT JOIN usuarios u ON u.id::text = a.recurso_id
		WHERE a.usuario_id = $1 AND a.recurso = 'usuarios'
		ORDER BY a.creado_en, a.id`, idAdmin)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()

	reporte.WriteString("- Auditoría registrada a nombre del administrador:\n")
	for filas.Next() {
		var accion, recurso, detalle string
		var recursoExiste bool
		if err := filas.Scan(&accion, &recurso, &detalle, &recursoExiste); err != nil {
			t.Fatal(err)
		}
		if !recursoExiste {
			t.Fatalf("el registro %s no apunta a un usuario existente", accion)
		}
		if strings.Contains(detalle, "clave") || strings.Contains(detalle, "$2") {
			t.Fatalf("la auditoría guardó datos de la clave: %s", detalle)
		}
		fmt.Fprintf(reporte, "  - %s %s %s\n", accion, recurso, detalle)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
}
