package service

import (
	"context"
	"errors"
	"testing"

	"base-tecnica-grupo6/internal/repository"
	"base-tecnica-grupo6/internal/store"
)

const actorDePrueba = "4472ad91-0000-0000-0000-000000000000"

// altasFalsas registra lo que el servicio pide al store. Los demás métodos no se usan aquí.
type altasFalsas struct {
	DatosUsuarios
	idempotencia *store.ClaveIdempotencia
	repetida     bool
	err          error
}

func (a *altasFalsas) CrearUsuario(_ context.Context, nuevo store.NuevoUsuario, _ store.RegistroAuditoria, idempotencia *store.ClaveIdempotencia) (repository.BuscarUsuarioPorIDRow, bool, error) {
	a.idempotencia = idempotencia
	if a.err != nil {
		return repository.BuscarUsuarioPorIDRow{}, false, a.err
	}
	return repository.BuscarUsuarioPorIDRow{ID: idDePrueba, Correo: nuevo.Correo, Nombre: nuevo.Nombre, Rol: nuevo.Rol}, a.repetida, nil
}

func altaDePrueba(correo, nombre string) DatosNuevoUsuario {
	return DatosNuevoUsuario{Correo: correo, Nombre: nombre, Clave: claveDePrueba, Rol: "operador"}
}

func TestCrearSinIdempotencyKeyNoGuardaClave(t *testing.T) {
	datos := &altasFalsas{}
	_, repetida, err := NuevosUsuarios(datos).Crear(context.Background(), actorDePrueba, altaDePrueba("ana@x.cl", "Ana"), "")
	if err != nil || repetida || datos.idempotencia != nil {
		t.Fatalf("sin cabecera no debe haber idempotencia: %v %v %+v", err, repetida, datos.idempotencia)
	}
}

// La huella compara los datos normalizados: un reintento con otro formato es el mismo, otro
// nombre no lo es, y la clave de la cuenta no influye.
func TestCrearConIdempotencyKeyCalculaLaHuella(t *testing.T) {
	huella := func(alta DatosNuevoUsuario) string {
		t.Helper()
		datos := &altasFalsas{}
		if _, _, err := NuevosUsuarios(datos).Crear(context.Background(), actorDePrueba, alta, "clave-1"); err != nil {
			t.Fatal(err)
		}
		if datos.idempotencia == nil || datos.idempotencia.Clave != "clave-1" || len(datos.idempotencia.Huella) != 64 {
			t.Fatalf("idempotencia inesperada: %+v", datos.idempotencia)
		}
		return datos.idempotencia.Huella
	}

	base := huella(altaDePrueba("ana@x.cl", "Ana"))
	if huella(altaDePrueba("  ANA@x.cl ", " Ana ")) != base {
		t.Fatal("el mismo alta con otro formato debe tener la misma huella")
	}
	otraClave := altaDePrueba("ana@x.cl", "Ana")
	otraClave.Clave = "otra-clave-distinta"
	if huella(otraClave) != base {
		t.Fatal("la clave de la cuenta no debe entrar en la huella")
	}
	if huella(altaDePrueba("ana@x.cl", "Ana María")) == base {
		t.Fatal("otro nombre debe cambiar la huella")
	}
}

func TestCrearTraduceLaRespuestaDeIdempotencia(t *testing.T) {
	datos := &altasFalsas{repetida: true}
	usuario, repetida, err := NuevosUsuarios(datos).Crear(context.Background(), actorDePrueba, altaDePrueba("ana@x.cl", "Ana"), "clave-1")
	if err != nil || !repetida || usuario.Correo != "ana@x.cl" {
		t.Fatalf("un reintento debe devolver la cuenta marcada como repetida: %+v %v %v", usuario, repetida, err)
	}

	datos = &altasFalsas{err: store.ErrClaveIdempotenciaReutilizada}
	_, repetida, err = NuevosUsuarios(datos).Crear(context.Background(), actorDePrueba, altaDePrueba("ana@x.cl", "Ana"), "clave-1")
	if !errors.Is(err, ErrIdempotenciaReutilizada) || repetida {
		t.Fatalf("una clave reutilizada con otros datos debe dar ErrIdempotenciaReutilizada: %v", err)
	}
}
