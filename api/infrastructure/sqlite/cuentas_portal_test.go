package sqlite

// Prueba generada con qwen3:8b (Ollama local) y revisada.

import (
	"testing"

	"asistente-facturacion/internal/core/domain"
)

func TestCuentasPortal(t *testing.T) {
	repo := nuevoRepoTemporal(t)
	// 1. Verificar que el sitio existente tenga RequiereCuenta == "si"
	sitio, err := repo.ObtenerSitio("g500facturagas.azurewebsites.net")
	if err != nil {
		t.Fatalf("Error al obtener sitio: %v", err)
	}
	if sitio.RequiereCuenta != domain.CuentaRequerida {
		t.Fatalf("El sitio g500facturagas.azurewebsites.net no requiere cuenta")
	}

	// 2. Verificar que sitio inexistente devuelva nil sin error
	_, err = repo.ObtenerSitio("nada.mx")
	if err != nil {
		t.Fatalf("Error inesperado al obtener sitio inexistente: %v", err)
	}

	// 3. Guardar sitio con Nombre y RequiereCuenta, luego intentar actualizar
	sitio = &domain.SitioFacturacion{
		Dominio:        "portal.mx",
		Nombre:         "Portal",
		RequiereCuenta: domain.CuentaRequerida,
	}
	if err := repo.GuardarSitio(sitio); err != nil {
		t.Fatalf("Error al guardar sitio: %v", err)
	}

	sitio.Nombre = ""
	sitio.RequiereCuenta = domain.CuentaPorConfirmar
	if err := repo.GuardarSitio(sitio); err != nil {
		t.Fatalf("Error al actualizar sitio: %v", err)
	}

	sitio, err = repo.ObtenerSitio("portal.mx")
	if err != nil {
		t.Fatalf("Error al obtener sitio actualizado: %v", err)
	}
	if sitio.Nombre != "Portal" || sitio.RequiereCuenta != domain.CuentaRequerida {
		t.Fatalf("Nombre o RequiereCuenta no se mantuvieron correctamente")
	}

	// 4. Sumar bloqueos sin cuenta
	if err := repo.SumarBloqueoSinCuenta("portal.mx"); err != nil {
		t.Fatalf("Error al sumar bloqueo sin cuenta: %v", err)
	}
	if err := repo.SumarBloqueoSinCuenta("portal.mx"); err != nil {
		t.Fatalf("Error al sumar bloqueo sin cuenta segunda vez: %v", err)
	}

	sitio, err = repo.ObtenerSitio("portal.mx")
	if err != nil {
		t.Fatalf("Error al obtener sitio con bloqueos: %v", err)
	}
	if sitio.BloqueosSinCuenta != 2 {
		t.Fatalf("Bloqueos sin cuenta no se actualizan correctamente")
	}

	sitio = &domain.SitioFacturacion{
		Dominio: "nuevo.mx",
	}
	if err := repo.GuardarSitio(sitio); err != nil {
		t.Fatalf("Error al guardar sitio nuevo: %v", err)
	}
	if err := repo.SumarBloqueoSinCuenta("nuevo.mx"); err != nil {
		t.Fatalf("Error al sumar bloqueo sin cuenta para sitio nuevo: %v", err)
	}

	sitio, err = repo.ObtenerSitio("nuevo.mx")
	if err != nil {
		t.Fatalf("Error al obtener sitio nuevo: %v", err)
	}
	if sitio.BloqueosSinCuenta != 1 {
		t.Fatalf("Bloqueos sin cuenta para sitio nuevo no son 1")
	}

	// 5. Guardar y leer cuenta portal
	cuenta := &domain.CuentaPortal{
		TenantID:          1,
		RFC:               "AAA010101AAA",
		Dominio:           "portal.mx",
		Usuario:           "yo@correo.mx",
		ContrasenaCifrada: "c1",
	}
	if err := repo.GuardarCuentaPortal(cuenta); err != nil {
		t.Fatalf("Error al guardar cuenta portal: %v", err)
	}

	cuentaLeida, err := repo.ObtenerCuentaPortal(1, "AAA010101AAA", "portal.mx", "")
	if err != nil {
		t.Fatalf("Error al leer cuenta portal: %v", err)
	}
	if cuentaLeida.Estado != domain.CuentaPorVerificar {
		t.Fatalf("Estado de cuenta no es CuentaPorVerificar")
	}

	cuenta.ContrasenaCifrada = "c2"
	if err := repo.GuardarCuentaPortal(cuenta); err != nil {
		t.Fatalf("Error al actualizar cuenta portal: %v", err)
	}

	cuentas, err := repo.ListarCuentasPortal(1)
	if err != nil {
		t.Fatalf("Error al listar cuentas portal: %v", err)
	}
	if len(cuentas) != 1 {
		t.Fatalf("Número de cuentas incorrecto")
	}
	if cuentas[0].ContrasenaCifrada != "c2" {
		t.Fatalf("Contraseña no se actualizó correctamente")
	}

	// 6. Obtener cuenta por sucursal
	cuenta = &domain.CuentaPortal{
		TenantID:          1,
		RFC:               "AAA010101AAA",
		Dominio:           "portal.mx",
		Sucursal:          "PL/1/EXP/ES/2015",
		Usuario:           "otro",
		ContrasenaCifrada: "c3",
	}
	if err := repo.GuardarCuentaPortal(cuenta); err != nil {
		t.Fatalf("Error al guardar cuenta con sucursal: %v", err)
	}

	cuentaLeida, err = repo.ObtenerCuentaPortal(1, "AAA010101AAA", "portal.mx", "PL/1/EXP/ES/2015")
	if err != nil {
		t.Fatalf("Error al obtener cuenta por sucursal: %v", err)
	}
	if cuentaLeida.Usuario != "otro" {
		t.Fatalf("Usuario no coincide con la cuenta por sucursal")
	}

	// 7. Verificar que otro RFC no ve la cuenta
	cuentaLeida, err = repo.ObtenerCuentaPortal(1, "BBB010101BBB", "portal.mx", "")
	if err != nil {
		t.Fatalf("Error inesperado al obtener cuenta de otro RFC: %v", err)
	}
	if cuentaLeida != nil {
		t.Fatalf("Otro RFC ve la cuenta")
	}

	cuentaLeida, err = repo.ObtenerCuentaPortal(2, "AAA010101AAA", "portal.mx", "")
	if err != nil {
		t.Fatalf("Error inesperado al obtener cuenta de otro tenant: %v", err)
	}
	if cuentaLeida != nil {
		t.Fatalf("Tenant 2 ve la cuenta")
	}

	// 8. Marcar cuenta como verificada y verificar error al marcar inexistente
	if err := repo.MarcarCuentaPortal(1, "AAA010101AAA", "portal.mx", "", domain.CuentaVerificada); err != nil {
		t.Fatalf("Error al marcar cuenta como verificada: %v", err)
	}

	cuentaLeida, err = repo.ObtenerCuentaPortal(1, "AAA010101AAA", "portal.mx", "")
	if err != nil {
		t.Fatalf("Error al leer cuenta verificada: %v", err)
	}
	if cuentaLeida.Estado != domain.CuentaVerificada {
		t.Fatalf("Estado no es CuentaVerificada")
	}

	if err := repo.MarcarCuentaPortal(1, "ZZZ010101ZZZ", "portal.mx", "", domain.CuentaVerificada); err == nil {
		t.Fatalf("No se detectó error al marcar cuenta inexistente")
	}

	// 9. Borrar cuenta y verificar que la lista esté vacía
	if err := repo.BorrarCuentaPortal(1, "AAA010101AAA", "portal.mx", "PL/1/EXP/ES/2015"); err != nil {
		t.Fatalf("Error al borrar cuenta: %v", err)
	}

	if err := repo.BorrarCuentasPortalTenant(1); err != nil {
		t.Fatalf("Error al borrar todas las cuentas del tenant: %v", err)
	}

	cuentas, err = repo.ListarCuentasPortal(1)
	if err != nil {
		t.Fatalf("Error al listar cuentas después de borrar: %v", err)
	}
	if len(cuentas) != 0 {
		t.Fatalf("La lista de cuentas no está vacía")
	}
}
