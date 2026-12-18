package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"base-tecnica-grupo6/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUsuarioNoEncontrado = errors.New("usuario no encontrado")

const recursoSesiones = "sesiones"

type BaseDatos struct {
	conexiones *pgxpool.Pool
	consultas  *repository.Queries
}

// No falla si la base de datos aún no está arriba: las conexiones se abren al usarlas.
func Conectar(ctx context.Context, urlBaseDatos string) (*BaseDatos, error) {
	conexiones, err := pgxpool.New(ctx, urlBaseDatos)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL no es válida: %w", err)
	}

	return &BaseDatos{conexiones: conexiones, consultas: repository.New(conexiones)}, nil
}

func (b *BaseDatos) BuscarUsuarioParaLogin(ctx context.Context, correo string) (repository.BuscarUsuarioParaLoginRow, error) {
	usuario, err := b.consultas.BuscarUsuarioParaLogin(ctx, correo)
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.BuscarUsuarioParaLoginRow{}, ErrUsuarioNoEncontrado
	}
	return usuario, err
}

func (b *BaseDatos) ListarPermisosDelRol(ctx context.Context, rolID pgtype.UUID) ([]string, error) {
	return b.consultas.ListarPermisosDelRol(ctx, rolID)
}

// EventoSesion es un inicio, un rechazo o un cierre de sesión para la tabla auditoria.
type EventoSesion struct {
	// ActorID queda vacío cuando nadie se autenticó, como en un inicio rechazado.
	ActorID pgtype.UUID
	// CuentaID es la cuenta afectada; queda vacío si el correo no existe.
	CuentaID pgtype.UUID
	Accion   string
	Detalle  []byte
}

// RegistrarEventoSesion guarda el evento en auditoria con el recurso sesiones.
func (b *BaseDatos) RegistrarEventoSesion(ctx context.Context, evento EventoSesion) error {
	recursoID := pgtype.Text{}
	if evento.CuentaID.Valid {
		recursoID = pgtype.Text{String: evento.CuentaID.String(), Valid: true}
	}
	err := b.consultas.RegistrarAuditoria(ctx, repository.RegistrarAuditoriaParams{
		UsuarioID: evento.ActorID,
		Accion:    evento.Accion,
		Recurso:   recursoSesiones,
		RecursoID: recursoID,
		Detalle:   evento.Detalle,
	})
	if err != nil {
		return fmt.Errorf("registrar auditoría de sesión: %w", err)
	}
	return nil
}

func (b *BaseDatos) RevisarConexion(ctx context.Context) error {
	ctx, cancelar := context.WithTimeout(ctx, 2*time.Second)
	defer cancelar()

	return b.conexiones.Ping(ctx)
}

func (b *BaseDatos) Cerrar() {
	b.conexiones.Close()
}
