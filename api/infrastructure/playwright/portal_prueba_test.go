package playwright

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// Portal de facturación falso, parecido a los reales: inicio de sesión con CAPTCHA, formulario
// con los datos del ticket y descarga de XML/PDF. Con v2=true cambia los nombres e ids de los
// campos (como cuando un portal se rediseña) para probar la reparación automática.

const (
	usuarioPrueba    = "yo@correo.mx"
	contrasenaPrueba = "S3creta!"
	captchaPrueba    = "AB12"
	xmlPrueba        = `<?xml version="1.0"?><cfdi:Comprobante Total="300.00"/>`
	pdfPrueba        = "%PDF-1.4 factura de prueba"
)

type portalPrueba struct {
	v2 bool
	mu sync.Mutex
	// últimos datos recibidos al generar la factura
	recibido map[string]string
}

func (p *portalPrueba) nombre(v1, v2 string) string {
	if p.v2 {
		return v2
	}
	return v1
}

func imagenCaptcha() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 80, 30))
	for x := 0; x < 80; x++ {
		for y := 0; y < 30; y++ {
			img.Set(x, y, color.RGBA{uint8(x * 3), uint8(y * 8), 120, 255})
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

func (p *portalPrueba) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	sesion, _ := r.Cookie("sesion")
	switch {
	case r.URL.Path == "/captcha.png":
		w.Header().Set("Content-Type", "image/png")
		w.Write(imagenCaptcha())
	case r.URL.Path == "/" && r.Method == http.MethodGet:
		fmt.Fprintf(w, `<html><body><h1>FacturaPrueba</h1><form method="post" action="/login">
			<label for="%s">Usuario</label><input id="%s" name="%s" type="text">
			<label for="clave">Contraseña</label><input id="clave" name="clave" type="password">
			<img id="imgCaptcha" src="/captcha.png" alt="captcha">
			<label for="codigo">Código de seguridad</label><input id="codigo" name="codigo" type="text">
			<button id="%s" type="submit">Ingresar</button></form></body></html>`,
			p.nombre("usuario", "login_user"), p.nombre("usuario", "login_user"), p.nombre("usuario", "login_user"), p.nombre("entrar", "btnLogin"))
	case r.URL.Path == "/login":
		r.ParseForm()
		if r.Form.Get(p.nombre("usuario", "login_user")) != usuarioPrueba || r.Form.Get("clave") != contrasenaPrueba || r.Form.Get("codigo") != captchaPrueba {
			fmt.Fprint(w, `<html><body><p class="error">Usuario, contraseña o código incorrectos</p><a href="/">Volver</a></body></html>`)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "sesion", Value: "ok", Path: "/"})
		http.Redirect(w, r, "/facturar", http.StatusSeeOther)
	case r.URL.Path == "/facturar":
		if sesion == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		fmt.Fprintf(w, `<html><body><h2>Datos del ticket</h2><form method="post" action="/generar">
			<label for="%[1]s">Folio de ticket</label><input id="%[1]s" name="%[1]s">
			<label for="%[2]s">Web ID</label><input id="%[2]s" name="%[2]s">
			<label for="total">Total</label><input id="total" name="total">
			<label for="rfc">RFC</label><input id="rfc" name="rfc">
			<label for="uso">Uso de CFDI</label><select id="uso" name="uso"><option value="">Elige</option>
				<option value="G01">G01 - Adquisición de mercancías</option><option value="G03">G03 - Gastos en general</option>
				<option value="S01">S01 - Sin efectos fiscales</option></select>
			<button type="submit">%[3]s</button></form></body></html>`,
			p.nombre("folio", "txtFolioTicket"), p.nombre("webid", "txtWebId"), p.nombre("Generar factura", "Generar factura"))
	case r.URL.Path == "/generar":
		if sesion == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		r.ParseForm()
		p.mu.Lock()
		p.recibido = map[string]string{"folio": r.Form.Get(p.nombre("folio", "txtFolioTicket")), "webid": r.Form.Get(p.nombre("webid", "txtWebId")),
			"total": r.Form.Get("total"), "rfc": r.Form.Get("rfc"), "uso": r.Form.Get("uso")}
		p.mu.Unlock()
		if r.Form.Get(p.nombre("folio", "txtFolioTicket")) != "000000123499" || r.Form.Get("total") != "300.00" {
			fmt.Fprint(w, `<html><body><p class="error">El ticket no existe o el monto no coincide</p></body></html>`)
			return
		}
		fmt.Fprint(w, `<html><body><h2>Factura generada</h2>
			<a id="xml" href="/descargar/factura.xml">Descargar XML</a> <a id="pdf" href="/descargar/factura.pdf">Descargar PDF</a></body></html>`)
	case strings.HasPrefix(r.URL.Path, "/descargar/"):
		nombre := strings.TrimPrefix(r.URL.Path, "/descargar/")
		w.Header().Set("Content-Disposition", "attachment; filename="+nombre)
		if strings.HasSuffix(nombre, ".xml") {
			w.Header().Set("Content-Type", "application/xml")
			w.Write([]byte(xmlPrueba))
		} else {
			w.Header().Set("Content-Type", "application/pdf")
			w.Write([]byte(pdfPrueba))
		}
	default:
		http.NotFound(w, r)
	}
}

func varsPortalPrueba(url string) map[string]string {
	return map[string]string{
		"portal": url, "rfc": "LIR2405255F9", "folio": "000000123499", "codigo_facturacion": "00847-0065-0CSJME-4",
		"total": "300.00", "uso_cfdi": "G03", "usuario_portal": usuarioPrueba, "contrasena_portal": contrasenaPrueba,
	}
}

// Receta escrita a mano para la versión 1 del portal de prueba.
func recetaPortalPrueba(dominio string) *domain.RecetaPortal {
	return &domain.RecetaPortal{Dominio: dominio, Estado: domain.RecetaAprobada, Pasos: []domain.PasoReceta{
		{Accion: domain.PasoIr, Valor: "{{portal}}"},
		{Accion: domain.PasoLlenar, Selector: "#usuario", Valor: "{{usuario_portal}}", Descripcion: "campo Usuario"},
		{Accion: domain.PasoLlenar, Selector: "#clave", Valor: "{{contrasena_portal}}", Descripcion: "campo Contraseña"},
		{Accion: domain.PasoCaptcha, Selector: "#codigo", ImagenSelector: "#imgCaptcha", Descripcion: "CAPTCHA Código de seguridad"},
		{Accion: domain.PasoClic, Selector: "#entrar", Descripcion: "botón Ingresar"},
		{Accion: domain.PasoLlenar, Selector: "#folio", Valor: "{{folio}}", Descripcion: "campo Folio de ticket"},
		{Accion: domain.PasoLlenar, Selector: "#webid", Valor: "{{codigo_facturacion}}", Descripcion: "campo Web ID"},
		{Accion: domain.PasoLlenar, Selector: "#total", Valor: "{{total}}", Descripcion: "campo Total"},
		{Accion: domain.PasoLlenar, Selector: "#rfc", Valor: "{{rfc}}", Descripcion: "campo RFC"},
		{Accion: domain.PasoSeleccionar, Selector: "#uso", Valor: "{{uso_cfdi}}", Descripcion: "lista Uso de CFDI"},
		{Accion: domain.PasoClic, Selector: `button:has-text("Generar factura")`, Descripcion: "botón Generar factura"},
		{Accion: domain.PasoDescargar, Selector: "#xml", Tipo: "xml", Descripcion: "descargar XML"},
		{Accion: domain.PasoDescargar, Selector: "#pdf", Tipo: "pdf", Descripcion: "descargar PDF"},
	}}
}

func servicioPrueba(t *testing.T) *Service {
	t.Helper()
	if os.Getenv("SIN_NAVEGADOR") != "" || testing.Short() {
		t.Skip("sin navegador")
	}
	s := NewService(true, "")
	if err := s.Iniciar(); err != nil {
		t.Skipf("Chromium no disponible: %v", err)
	}
	t.Cleanup(func() { s.Cerrar() })
	return s
}

func captchaQueResponde(t *testing.T, imagenes *int) func([]byte) (string, error) {
	return func(img []byte) (string, error) {
		if len(img) == 0 {
			t.Error("la imagen del CAPTCHA llegó vacía")
		}
		*imagenes++
		return captchaPrueba, nil
	}
}

func TestEjecutarReceta_PortalCompleto(t *testing.T) {
	s := servicioPrueba(t)
	portal := &portalPrueba{}
	srv := httptest.NewServer(portal)
	defer srv.Close()

	pedidos := 0
	res, err := s.EjecutarReceta(recetaPortalPrueba("127.0.0.1"), varsPortalPrueba(srv.URL+"/"),
		ports.ManejadorEjecucion{PedirCaptcha: captchaQueResponde(t, &pedidos)})
	if err != nil {
		t.Fatalf("la receta falló: %v (página: %s)", err, res.Mensaje)
	}
	if string(res.XML) != xmlPrueba || string(res.PDF) != pdfPrueba {
		t.Fatalf("archivos inesperados: xml=%q pdf=%q", res.XML, res.PDF)
	}
	if pedidos != 1 {
		t.Errorf("el CAPTCHA debe pedirse una vez, se pidió %d", pedidos)
	}
	if portal.recibido["uso"] != "G03" || portal.recibido["webid"] != "00847-0065-0CSJME-4" {
		t.Errorf("el portal recibió: %v", portal.recibido)
	}
}

func TestEjecutarReceta_DatoFaltanteNoAdivina(t *testing.T) {
	s := servicioPrueba(t)
	srv := httptest.NewServer(&portalPrueba{})
	defer srv.Close()
	vars := varsPortalPrueba(srv.URL + "/")
	delete(vars, "contrasena_portal")
	_, err := s.EjecutarReceta(recetaPortalPrueba("127.0.0.1"), vars, ports.ManejadorEjecucion{
		PedirCaptcha: func([]byte) (string, error) { return captchaPrueba, nil },
		Reparar: func(domain.PasoReceta, []ports.ElementoPagina) (string, error) {
			t.Error("un dato faltante no debe mandarse a reparar")
			return "", nil
		},
	})
	fallo, ok := err.(*ports.ErrPasoFallido)
	if !ok || fallo.Indice != 2 || !strings.Contains(fallo.Detalle, "contrasena_portal") {
		t.Fatalf("esperaba falla en el paso de contraseña: %v", err)
	}
}

// reparadorPorEtiqueta imita a la IA: elige el elemento cuya etiqueta coincide con la descripción.
func reparadorPorEtiqueta(reparados *[]string) func(domain.PasoReceta, []ports.ElementoPagina) (string, error) {
	return func(p domain.PasoReceta, elementos []ports.ElementoPagina) (string, error) {
		buscado := strings.ToLower(p.Descripcion)
		for _, pre := range []string{"campo ", "botón ", "lista ", "captcha "} {
			buscado = strings.TrimPrefix(buscado, pre)
		}
		for _, e := range elementos {
			if strings.EqualFold(e.Etiqueta, buscado) {
				*reparados = append(*reparados, e.Selector)
				return e.Selector, nil
			}
		}
		return "", fmt.Errorf("no encontré %q", buscado)
	}
}

// El portal cambió sus ids (v2): la receta de v1 se repara sola eligiendo el elemento por etiqueta.
func TestEjecutarReceta_PortalRediseñadoSeRepara(t *testing.T) {
	s := servicioPrueba(t)
	srv := httptest.NewServer(&portalPrueba{v2: true})
	defer srv.Close()

	var reparados []string
	pedidos := 0
	res, err := s.EjecutarReceta(recetaPortalPrueba("127.0.0.1"), varsPortalPrueba(srv.URL+"/"), ports.ManejadorEjecucion{
		PedirCaptcha: captchaQueResponde(t, &pedidos),
		Reparar:      reparadorPorEtiqueta(&reparados),
	})
	if err != nil {
		t.Fatalf("no se reparó: %v (página: %s)", err, res.Mensaje)
	}
	if len(res.PasosReparados) != 4 { // usuario, ingresar, folio, web id
		t.Errorf("pasos reparados = %v", res.PasosReparados)
	}
	if string(res.PDF) != pdfPrueba {
		t.Fatal("no se descargó el PDF")
	}
}
