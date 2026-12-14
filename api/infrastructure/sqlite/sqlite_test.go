package sqlite

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func nuevoRepoTemporal(t *testing.T) *Repository {
	t.Helper()
	repo, err := NewRepository(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("no se pudo crear el repositorio: %v", err)
	}
	return repo
}

// Un chat nuevo no tenía forma de obtener tenant, por lo que /config y el botón
// "Configurar mis datos" quedaban bloqueados con "Primero configura tu cuenta".
func TestRegistrarTenantParaChat_AltaDeChatNuevo(t *testing.T) {
	repo := nuevoRepoTemporal(t)

	if _, err := repo.ObtenerUsuarioPorChatID(111); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("se esperaba sql.ErrNoRows para un chat sin cuenta, se obtuvo: %v", err)
	}

	u, err := repo.RegistrarTenantParaChat(111)
	if err != nil {
		t.Fatalf("RegistrarTenantParaChat falló: %v", err)
	}
	if u.TenantID != 1 || u.ChatID != 111 {
		t.Errorf("tenant/chat inesperados: tenant=%d chat=%d", u.TenantID, u.ChatID)
	}
	if u.Configurado || u.Plan != "gratis" || u.CuotaRestante != 3 {
		t.Errorf("valores iniciales inesperados: %+v", u)
	}
}

func TestRegistrarTenantParaChat_EsIdempotenteYAislaTenants(t *testing.T) {
	repo := nuevoRepoTemporal(t)

	a1, err := repo.RegistrarTenantParaChat(111)
	if err != nil {
		t.Fatal(err)
	}
	a2, err := repo.RegistrarTenantParaChat(111)
	if err != nil {
		t.Fatal(err)
	}
	if a1.TenantID != a2.TenantID {
		t.Errorf("registrar dos veces el mismo chat cambió el tenant: %d -> %d", a1.TenantID, a2.TenantID)
	}

	b, err := repo.RegistrarTenantParaChat(222)
	if err != nil {
		t.Fatal(err)
	}
	if b.TenantID == a1.TenantID {
		t.Errorf("dos chats distintos comparten tenant %d", b.TenantID)
	}
}

func TestRegistrarTenantParaChat_OnboardingConservaTenant(t *testing.T) {
	repo := nuevoRepoTemporal(t)
	u, err := repo.RegistrarTenantParaChat(111)
	if err != nil {
		t.Fatal(err)
	}

	// Simula lo que hace OnboardingService.ConfigurarUsuarioEmisor al terminar /config
	u.RFC = "XAXX010101000"
	u.Nombre = "Prueba"
	u.Configurado = true
	if err := repo.GuardarUsuarioEmisor(u); err != nil {
		t.Fatal(err)
	}

	got, err := repo.ObtenerUsuarioPorChatID(111)
	if err != nil {
		t.Fatal(err)
	}
	if got.TenantID != u.TenantID || !got.Configurado || got.RFC != "XAXX010101000" {
		t.Errorf("el onboarding no quedó guardado en el mismo tenant: %+v", got)
	}
}
