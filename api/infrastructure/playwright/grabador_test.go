package playwright

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mxschmitt/playwright-go"

	"asistente-facturacion/internal/core/ports"
	"asistente-facturacion/internal/core/services"
)

// Ciclo completo del modo «enséñame»: el usuario factura una vez (aquí simulado con Playwright)
// mientras se graba; la grabación se vuelve receta; la receta se repite sola y descarga la factura.
func TestGrabarYRepetir(t *testing.T) {
	s := servicioPrueba(t)
	s.grabacionSinVentana = true
	srv := httptest.NewServer(&portalPrueba{})
	defer srv.Close()

	sesion, err := s.IniciarGrabacion(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	p := sesion.(*sesionGrabacion).pagina
	escribir := func(sel, valor string) {
		if err := p.Locator(sel).Fill(valor); err != nil {
			t.Fatalf("llenar %s: %v", sel, err)
		}
	}
	clic := func(sel string) {
		if err := p.Locator(sel).Click(); err != nil {
			t.Fatalf("clic %s: %v", sel, err)
		}
		p.WaitForLoadState(playwright.PageWaitForLoadStateOptions{State: playwright.LoadStateLoad})
	}
	// Lo que haría la persona en el portal
	escribir("#usuario", usuarioPrueba)
	escribir("#clave", contrasenaPrueba)
	escribir("#codigo", captchaPrueba)
	clic("#entrar")
	escribir("#folio", "000000123499")
	escribir("#webid", "00847-0065-0CSJME-4")
	escribir("#total", "300.00")
	escribir("#rfc", "LIR2405255F9")
	if _, err := p.Locator("#uso").SelectOption(playwright.SelectOptionValues{Values: &[]string{"G03"}}); err != nil {
		t.Fatal(err)
	}
	clic(`button:has-text("Generar factura")`)
	for _, sel := range []string{"#xml", "#pdf"} {
		if _, err := p.ExpectDownload(func() error { return p.Locator(sel).Click() }); err != nil {
			t.Fatalf("descarga %s: %v", sel, err)
		}
	}
	time.Sleep(300 * time.Millisecond) // que lleguen los últimos eventos
	xml, pdf := sesion.Descargas()
	eventos, err := sesion.Terminar()
	if err != nil {
		t.Fatal(err)
	}
	if string(xml) != xmlPrueba || string(pdf) != pdfPrueba {
		t.Fatalf("la grabación no guardó las descargas: %q %q", xml, pdf)
	}

	vars := varsPortalPrueba(srv.URL + "/")
	receta, usuario, contrasena := services.RecetaDesdeGrabacion(srv.URL+"/", eventos, vars)
	if usuario != usuarioPrueba || contrasena != contrasenaPrueba {
		t.Errorf("credenciales grabadas: %q %q", usuario, contrasena)
	}
	j, _ := json.Marshal(receta.Pasos)
	for _, secreto := range []string{contrasenaPrueba, usuarioPrueba, "LIR2405255F9", "123499"} {
		if strings.Contains(string(j), secreto) {
			t.Errorf("la receta guardó un dato del usuario: %s\n%s", secreto, j)
		}
	}
	t.Logf("receta aprendida:\n%s", services.DescribirReceta(receta))

	// La receta aprendida funciona sola
	pedidos := 0
	res, err := s.EjecutarReceta(receta, vars, ports.ManejadorEjecucion{PedirCaptcha: captchaQueResponde(t, &pedidos)})
	if err != nil {
		t.Fatalf("la receta aprendida falló: %v\npasos: %s\npágina: %s", err, j, res.Mensaje)
	}
	if string(res.XML) != xmlPrueba || string(res.PDF) != pdfPrueba || pedidos != 1 {
		t.Fatalf("resultado: xml=%q pdf=%q captchas=%d", res.XML, res.PDF, pedidos)
	}
}
