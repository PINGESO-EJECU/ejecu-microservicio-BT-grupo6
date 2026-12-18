package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/repository"
	"base-tecnica-grupo6/internal/store"
)

const claveDePrueba = "clave-de-prueba"

type datosFalsos struct {
	usuarios       map[string]repository.BuscarUsuarioParaLoginRow
	permisos       []string
	errBusqueda    error
	errPermisos    error
	errEvento      error
	correoRecibido string
	eventos        []store.EventoSesion
}

func (d *datosFalsos) BuscarUsuarioParaLogin(_ context.Context, correo string) (repository.BuscarUsuarioParaLoginRow, error) {
	d.correoRecibido = correo
	if d.errBusqueda != nil {
		return repository.BuscarUsuarioParaLoginRow{}, d.errBusqueda
	}
	// Igual que la consulta real: lower(correo) = lower($1)
	usuario, ok := d.usuarios[strings.ToLower(correo)]
	if !ok {
		return repository.BuscarUsuarioParaLoginRow{}, store.ErrUsuarioNoEncontrado
	}
	return usuario, nil
}

func (d *datosFalsos) ListarPermisosDelRol(_ context.Context, _ pgtype.UUID) ([]string, error) {
	return d.permisos, d.errPermisos
}

func (d *datosFalsos) RegistrarEventoSesion(_ context.Context, evento store.EventoSesion) error {
	if d.errEvento != nil {
		return d.errEvento
	}
	d.eventos = append(d.eventos, evento)
	return nil
}

// unicoEvento devuelve el único evento registrado y su detalle como texto.
func (d *datosFalsos) unicoEvento(t *testing.T) (store.EventoSesion, string) {
	t.Helper()
	if len(d.eventos) != 1 {
		t.Fatalf("se esperaba un evento de auditoría, hay %d: %+v", len(d.eventos), d.eventos)
	}
	return d.eventos[0], string(d.eventos[0].Detalle)
}

var idDePrueba = pgtype.UUID{Bytes: [16]byte{0x44, 0x72, 0xad, 0x91}, Valid: true}

func nuevosDatos(t *testing.T, clave string) *datosFalsos {
	t.Helper()
	hash, err := auth.GenerarHashClave(clave)
	if err != nil {
		t.Fatal(err)
	}
	id := idDePrueba
	return &datosFalsos{
		usuarios: map[string]repository.BuscarUsuarioParaLoginRow{
			"admin@base-tecnica.test": {ID: id, Correo: "admin@base-tecnica.test", Nombre: "Admin Demo", ClaveHash: hash, Activo: true, Rol: "administrador"},
			"baja@base-tecnica.test":  {ID: id, Correo: "baja@base-tecnica.test", ClaveHash: hash, Activo: false, Rol: "operador"},
		},
		permisos: []string{"roles:leer", "usuarios:crear"},
	}
}

func nuevoEmisor(t *testing.T) *auth.EmisorJWT {
	t.Helper()
	emisor, err := auth.NuevoEmisorJWT("")
	if err != nil {
		t.Fatal(err)
	}
	return emisor
}

func TestIniciarSesionConCredencialesValidas(t *testing.T) {
	datos := nuevosDatos(t, claveDePrueba)
	emisor := nuevoEmisor(t)
	sesion, err := NuevasSesiones(datos, emisor).Iniciar(context.Background(), "  ADMIN@base-tecnica.test ", claveDePrueba)
	if err != nil {
		t.Fatalf("login válido rechazado: %v", err)
	}
	if datos.correoRecibido != "ADMIN@base-tecnica.test" {
		t.Fatalf("el correo no se recortó antes de consultar: %q", datos.correoRecibido)
	}
	if sesion.ID != "4472ad91-0000-0000-0000-000000000000" || sesion.Correo != "admin@base-tecnica.test" || sesion.Nombre != "Admin Demo" || sesion.Rol != "administrador" {
		t.Fatalf("datos de sesión inesperados: %+v", sesion)
	}
	if !slices.Equal(sesion.Permisos, []string{"roles:leer", "usuarios:crear"}) {
		t.Fatalf("permisos inesperados: %v", sesion.Permisos)
	}
	claims, err := emisor.VerificarSesion(sesion.Token)
	if err != nil || claims.Subject != sesion.ID || claims.Nombre != "Admin Demo" || claims.Rol != "administrador" {
		t.Fatalf("el token no refleja la sesión: %+v (%v)", claims, err)
	}
	evento, detalle := datos.unicoEvento(t)
	if evento.Accion != AccionIniciarSesion || evento.ActorID != idDePrueba || evento.CuentaID != idDePrueba || detalle != `{"rol":"administrador"}` {
		t.Fatalf("auditoría del inicio inesperada: %+v %s", evento, detalle)
	}
}

func TestIniciarSesionRechazaCredencialesInvalidas(t *testing.T) {
	casos := map[string]struct{ correo, clave, motivo string }{
		"correo inexistente":          {"nadie@base-tecnica.test", claveDePrueba, motivoCorreoDesconocido},
		"clave incorrecta":            {"admin@base-tecnica.test", "otra-clave", motivoClaveIncorrecta},
		"cuenta inactiva":             {"baja@base-tecnica.test", claveDePrueba, motivoCuentaInactiva},
		"inactiva y clave incorrecta": {"baja@base-tecnica.test", "otra-clave", motivoClaveIncorrecta},
		"inexistente con clave larga": {"nadie@base-tecnica.test", strings.Repeat("x", auth.MaxBytesClave+10), motivoCorreoDesconocido},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			datos := nuevosDatos(t, claveDePrueba)
			_, err := NuevasSesiones(datos, nuevoEmisor(t)).Iniciar(context.Background(), caso.correo, caso.clave)
			if !errors.Is(err, ErrCredencialesInvalidas) {
				t.Fatalf("se esperaba ErrCredencialesInvalidas, llegó %v", err)
			}

			evento, detalle := datos.unicoEvento(t)
			// Nadie se autenticó, así que el rechazo no tiene actor.
			if evento.Accion != AccionRechazarSesion || evento.ActorID.Valid || detalle != `{"motivo":"`+caso.motivo+`"}` {
				t.Fatalf("auditoría del rechazo inesperada: %+v %s", evento, detalle)
			}
			if evento.CuentaID.Valid != (caso.motivo != motivoCorreoDesconocido) {
				t.Fatalf("la cuenta afectada no corresponde al caso: %+v", evento)
			}
			if strings.Contains(detalle, "@") || strings.Contains(detalle, caso.clave) {
				t.Fatalf("la auditoría guardó el correo o la clave: %s", detalle)
			}
		})
	}
}

// bcrypt solo considera 72 bytes: sin el control, cualquier sufijo sería aceptado.
func TestIniciarSesionRechazaSufijoSobreElLimite(t *testing.T) {
	claveDe72 := strings.Repeat("a", auth.MaxBytesClave)
	datos := nuevosDatos(t, claveDe72)
	sesiones := NuevasSesiones(datos, nuevoEmisor(t))

	if _, err := sesiones.Iniciar(context.Background(), "admin@base-tecnica.test", claveDe72); err != nil {
		t.Fatalf("la clave de 72 bytes exactos debe funcionar: %v", err)
	}
	_, err := sesiones.Iniciar(context.Background(), "admin@base-tecnica.test", claveDe72+"sufijo")
	if !errors.Is(err, ErrCredencialesInvalidas) {
		t.Fatalf("se aceptó una clave distinta que solo coincide en los primeros 72 bytes: %v", err)
	}
}

func TestIniciarSesionDistingueFallosDeBaseDeDatos(t *testing.T) {
	fallo := errors.New("conexión rechazada")

	datos := nuevosDatos(t, claveDePrueba)
	datos.errBusqueda = fallo
	_, err := NuevasSesiones(datos, nuevoEmisor(t)).Iniciar(context.Background(), "admin@base-tecnica.test", claveDePrueba)
	if !errors.Is(err, fallo) || errors.Is(err, ErrCredencialesInvalidas) {
		t.Fatalf("un fallo al buscar no debe parecer credenciales inválidas: %v", err)
	}

	datos = nuevosDatos(t, claveDePrueba)
	datos.errPermisos = fallo
	_, err = NuevasSesiones(datos, nuevoEmisor(t)).Iniciar(context.Background(), "admin@base-tecnica.test", claveDePrueba)
	if !errors.Is(err, fallo) {
		t.Fatalf("un fallo al listar permisos debe propagarse: %v", err)
	}
}

func TestIniciarSesionConRolSinPermisos(t *testing.T) {
	datos := nuevosDatos(t, claveDePrueba)
	datos.permisos = nil
	sesion, err := NuevasSesiones(datos, nuevoEmisor(t)).Iniciar(context.Background(), "admin@base-tecnica.test", claveDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	if sesion.Permisos == nil || len(sesion.Permisos) != 0 {
		t.Fatalf("se esperaba una lista vacía y no nula: %#v", sesion.Permisos)
	}
}

// Si el intento no queda en auditoria, el inicio no sigue: ni con credenciales válidas ni inválidas.
func TestIniciarSesionFallaSiNoSePuedeAuditar(t *testing.T) {
	fallo := errors.New("insert rechazado")
	casos := map[string]struct{ correo, clave string }{
		"credenciales válidas": {"admin@base-tecnica.test", claveDePrueba},
		"clave incorrecta":     {"admin@base-tecnica.test", "otra-clave"},
		"correo inexistente":   {"nadie@base-tecnica.test", claveDePrueba},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			datos := nuevosDatos(t, claveDePrueba)
			datos.errEvento = fallo
			sesion, err := NuevasSesiones(datos, nuevoEmisor(t)).Iniciar(context.Background(), caso.correo, caso.clave)
			if !errors.Is(err, fallo) || errors.Is(err, ErrCredencialesInvalidas) || sesion.Token != "" {
				t.Fatalf("se esperaba el error de auditoría y ningún token: %v %+v", err, sesion)
			}
		})
	}
}

func TestCerrarSesionQuedaAuditado(t *testing.T) {
	datos := nuevosDatos(t, claveDePrueba)
	sesiones := NuevasSesiones(datos, nuevoEmisor(t))
	if err := sesiones.Cerrar(context.Background(), "4472ad91-0000-0000-0000-000000000000"); err != nil {
		t.Fatal(err)
	}
	evento, detalle := datos.unicoEvento(t)
	if evento.Accion != AccionCerrarSesion || evento.ActorID != idDePrueba || evento.CuentaID != idDePrueba || detalle != "{}" {
		t.Fatalf("auditoría del cierre inesperada: %+v %s", evento, detalle)
	}

	if err := sesiones.Cerrar(context.Background(), "no-es-uuid"); !errors.Is(err, ErrSesionNoVigente) {
		t.Fatalf("un sujeto inválido debe rechazarse: %v", err)
	}
}
