package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/repository"
	"base-tecnica-grupo6/internal/store"
)

// ErrCredencialesInvalidas cubre correo inexistente, clave incorrecta y cuenta inactiva
// por igual, para no revelar cuál de los tres casos ocurrió.
var ErrCredencialesInvalidas = errors.New("correo o clave incorrectos")

// Acciones de sesión que quedan en auditoria, con el recurso sesiones.
const (
	AccionIniciarSesion  = "sesiones.iniciar"
	AccionRechazarSesion = "sesiones.rechazar"
	AccionCerrarSesion   = "sesiones.cerrar"
)

// Motivos de un inicio rechazado. Solo quedan en auditoria: la respuesta no los distingue.
const (
	motivoCorreoDesconocido = "correo_desconocido"
	motivoClaveIncorrecta   = "clave_incorrecta"
	motivoCuentaInactiva    = "cuenta_inactiva"
)

// DatosSesiones es lo que necesitan el inicio y el cierre de sesión. *store.BaseDatos lo cumple.
type DatosSesiones interface {
	BuscarUsuarioParaLogin(ctx context.Context, correo string) (repository.BuscarUsuarioParaLoginRow, error)
	ListarPermisosDelRol(ctx context.Context, rolID pgtype.UUID) ([]string, error)
	RegistrarEventoSesion(ctx context.Context, evento store.EventoSesion) error
}

type Sesiones struct {
	datos  DatosSesiones
	emisor *auth.EmisorJWT
}

type SesionIniciada struct {
	ID       string
	Correo   string
	Nombre   string
	Rol      string
	Permisos []string
	Token    string
}

func NuevasSesiones(datos DatosSesiones, emisor *auth.EmisorJWT) *Sesiones {
	return &Sesiones{datos: datos, emisor: emisor}
}

// Iniciar valida las credenciales y firma el JWT. Cada intento, exitoso o rechazado, queda en
// auditoria; si no se puede registrar, el inicio falla. Los tres rechazos hacen la misma escritura,
// así el tiempo de respuesta tampoco revela qué correos existen.
func (s *Sesiones) Iniciar(ctx context.Context, correo, clave string) (SesionIniciada, error) {
	usuario, err := s.datos.BuscarUsuarioParaLogin(ctx, strings.TrimSpace(correo))
	if errors.Is(err, store.ErrUsuarioNoEncontrado) {
		// Mismo costo que una comparación real: el tiempo no revela qué correos existen.
		auth.GastarTiempoDeComparacion(clave)
		// El correo no se guarda: es texto libre de quien intenta entrar.
		return SesionIniciada{}, s.rechazar(ctx, pgtype.UUID{}, motivoCorreoDesconocido)
	}
	if err != nil {
		return SesionIniciada{}, fmt.Errorf("buscar usuario para iniciar sesión: %w", err)
	}

	// La clave se compara antes de mirar el estado, así una cuenta inactiva tarda lo mismo.
	if !auth.CompararClave(usuario.ClaveHash, clave) {
		return SesionIniciada{}, s.rechazar(ctx, usuario.ID, motivoClaveIncorrecta)
	}
	if !usuario.Activo {
		return SesionIniciada{}, s.rechazar(ctx, usuario.ID, motivoCuentaInactiva)
	}

	permisos, err := s.datos.ListarPermisosDelRol(ctx, usuario.RolID)
	if err != nil {
		return SesionIniciada{}, fmt.Errorf("listar permisos para iniciar sesión: %w", err)
	}
	if permisos == nil {
		permisos = []string{}
	}

	id := usuario.ID.String()
	token, err := s.emisor.FirmarSesion(auth.DatosSesion{
		Sujeto: id, Correo: usuario.Correo, Nombre: usuario.Nombre, Rol: usuario.Rol, Permisos: permisos,
	})
	if err != nil {
		return SesionIniciada{}, fmt.Errorf("firmar token de sesión: %w", err)
	}

	err = s.registrar(ctx, usuario.ID, usuario.ID, AccionIniciarSesion, map[string]any{"rol": usuario.Rol})
	if err != nil {
		return SesionIniciada{}, err
	}

	return SesionIniciada{
		ID: id, Correo: usuario.Correo, Nombre: usuario.Nombre, Rol: usuario.Rol, Permisos: permisos, Token: token,
	}, nil
}

// Cerrar registra el cierre de la sesión del sujeto de un JWT ya verificado.
func (s *Sesiones) Cerrar(ctx context.Context, sujeto string) error {
	id, err := convertirID(sujeto)
	if err != nil {
		return ErrSesionNoVigente
	}
	return s.registrar(ctx, id, id, AccionCerrarSesion, map[string]any{})
}

// rechazar registra el intento fallido sin actor, porque nadie se autenticó, y devuelve
// ErrCredencialesInvalidas si el registro quedó guardado.
func (s *Sesiones) rechazar(ctx context.Context, cuentaID pgtype.UUID, motivo string) error {
	err := s.registrar(ctx, pgtype.UUID{}, cuentaID, AccionRechazarSesion, map[string]any{"motivo": motivo})
	if err != nil {
		return err
	}
	return ErrCredencialesInvalidas
}

func (s *Sesiones) registrar(ctx context.Context, actorID, cuentaID pgtype.UUID, accion string, detalle map[string]any) error {
	datos, err := json.Marshal(detalle)
	if err != nil {
		return fmt.Errorf("armar detalle de auditoría de sesión: %w", err)
	}
	return s.datos.RegistrarEventoSesion(ctx, store.EventoSesion{
		ActorID: actorID, CuentaID: cuentaID, Accion: accion, Detalle: datos,
	})
}
