package playwright

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"asistente-facturacion/api/infrastructure/llm"
	"asistente-facturacion/internal/core/domain"
	"asistente-facturacion/internal/core/ports"
)

// agenteDeReglas imita a un agente: llena por etiqueta, resuelve el CAPTCHA, da clic y descarga.
type agenteDeReglas struct{}

var porEtiqueta = map[string]string{"usuario": "usuario_portal", "contraseña": "contrasena_portal", "folio de ticket": "folio",
	"web id": "codigo_facturacion", "total": "total", "rfc": "rfc", "uso de cfdi": "uso_cfdi"}

func (agenteDeReglas) SiguienteAccion(_ string, _ []string, elementos []ports.ElementoPagina, _ string, historial []string) (ports.AccionAgente, error) {
	hecho := func(etiqueta string) bool {
		for _, h := range historial {
			if strings.HasPrefix(h, "OK") && strings.Contains(h, "\""+etiqueta+"\"") {
				return true
			}
		}
		return false
	}
	for _, e := range elementos {
		if hecho(e.Etiqueta) || strings.HasSuffix(e.Etiqueta, "(ya hecho)") {
			continue
		}
		switch {
		case e.Tipo == "captcha":
			return ports.AccionAgente{Accion: "captcha", Elemento: e.Indice}, nil
		case e.Tipo == "select":
			return ports.AccionAgente{Accion: "seleccionar", Elemento: e.Indice, Variable: porEtiqueta[strings.ToLower(e.Etiqueta)]}, nil
		case e.Tipo == "input" || e.Tipo == "password":
			return ports.AccionAgente{Accion: "llenar", Elemento: e.Indice, Variable: porEtiqueta[strings.ToLower(e.Etiqueta)]}, nil
		case e.Tipo == "link" && (strings.Contains(e.Etiqueta, "XML") || strings.Contains(e.Etiqueta, "PDF")):
			return ports.AccionAgente{Accion: "descargar", Elemento: e.Indice}, nil
		case e.Tipo == "button":
			return ports.AccionAgente{Accion: "clic", Elemento: e.Indice}, nil
		}
	}
	return ports.AccionAgente{Accion: "terminar"}, nil
}

func (agenteDeReglas) ElegirElemento(string, []ports.ElementoPagina) (int, error) { return -1, nil }

func explorarYRepetir(t *testing.T, agente ports.AgenteNavegador) {
	s := servicioPrueba(t)
	srv := httptest.NewServer(&portalPrueba{})
	defer srv.Close()
	vars := varsPortalPrueba(srv.URL + "/")
	pedidos := 0
	res, err := s.Explorar(srv.URL+"/", "Generar la factura del ticket y descargar XML y PDF", vars, agente,
		ports.ManejadorEjecucion{PedirCaptcha: captchaQueResponde(t, &pedidos)})
	if err != nil {
		t.Fatalf("el agente no completó el portal: %v\npágina: %s", err, res.Mensaje)
	}
	if string(res.XML) != xmlPrueba || string(res.PDF) != pdfPrueba {
		t.Fatalf("archivos: %q %q", res.XML, res.PDF)
	}
	j, _ := json.MarshalIndent(res.PasosExplorados, "", " ")
	for _, secreto := range []string{contrasenaPrueba, usuarioPrueba, "LIR2405255F9"} {
		if strings.Contains(string(j), secreto) {
			t.Errorf("los pasos guardaron un dato del usuario: %s", secreto)
		}
	}
	// Los pasos explorados son una receta que funciona sin IA
	receta := &domain.RecetaPortal{Dominio: "127.0.0.1", Pasos: res.PasosExplorados}
	res2, err := s.EjecutarReceta(receta, vars, ports.ManejadorEjecucion{PedirCaptcha: captchaQueResponde(t, &pedidos)})
	if err != nil || string(res2.PDF) != pdfPrueba {
		t.Fatalf("la receta explorada no se pudo repetir: %v\n%s", err, j)
	}
}

func TestExplorar_AgenteDeReglas(t *testing.T) { explorarYRepetir(t, agenteDeReglas{}) }

// Con el modelo local de Ollama. Solo corre con AGENTE_OLLAMA=1 (usa LLM_AGENTE_MODEL o qwen3:8b).
func TestExplorar_OllamaLocal(t *testing.T) {
	if os.Getenv("AGENTE_OLLAMA") == "" {
		t.Skip("define AGENTE_OLLAMA=1 para probar con Ollama local")
	}
	url := os.Getenv("OLLAMA_URL")
	if url == "" {
		url = "http://localhost:11434"
	}
	explorarYRepetir(t, llm.NewAgente(url, os.Getenv("LLM_AGENTE_MODEL")))
}

// Portal con inicio de sesión y sin cuenta guardada: se detiene de inmediato, sin pedir CAPTCHA.
func TestExplorar_SinCuentaSeDetiene(t *testing.T) {
	s := servicioPrueba(t)
	srv := httptest.NewServer(&portalPrueba{})
	defer srv.Close()
	vars := varsPortalPrueba(srv.URL + "/")
	delete(vars, "usuario_portal")
	delete(vars, "contrasena_portal")
	_, err := s.Explorar(srv.URL+"/", "facturar", vars, agenteDeReglas{}, ports.ManejadorEjecucion{
		PedirCaptcha: func([]byte) (string, error) { t.Error("no debe pedir CAPTCHA sin cuenta"); return "", nil },
	})
	if !errors.Is(err, ports.ErrRequiereCuenta) {
		t.Fatalf("esperaba ErrRequiereCuenta: %v", err)
	}
}

// Campo que sugiere opciones al escribir (como la estación en FacturaGAS): se escribe el dato y se
// elige la sugerencia.
func TestLlenarAutocompletar(t *testing.T) {
	s := servicioPrueba(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<html><body><input id="est_Input" class="rcbInput" role="combobox"><input id="elegida" type="hidden">
			<div class="rcbSlide"><ul class="rcbList"></ul></div>
			<script>
			const c = document.getElementById('est_Input'), l = document.querySelector('.rcbList');
			c.addEventListener('keyup', () => {
				l.innerHTML = '';
				if (c.value.length < 4) return;
				for (const t of ['PL/9999/EXP/ES/2015: OTRA', 'PL/1234/EXP/ES/2015: ESTACION PRUEBA'])
					if (t.startsWith(c.value)) { const li = document.createElement('li'); li.className = 'rcbItem'; li.textContent = t;
						li.onclick = () => { c.value = t; document.getElementById('elegida').value = t.split(':')[0]; l.innerHTML = ''; }; l.appendChild(li); }
			});
			</script></body></html>`))
	}))
	defer srv.Close()
	ses, err := s.nuevaSesion()
	if err != nil {
		t.Fatal(err)
	}
	defer ses.cerrar()
	res := &ports.ResultadoEjecucion{}
	vars := map[string]string{"portal": srv.URL, "permiso_cre": "PL/1234/EXP/ES/2015"}
	for _, p := range []domain.PasoReceta{
		{Accion: domain.PasoIr, Valor: "{{portal}}"},
		{Accion: domain.PasoLlenar, Selector: "#est_Input", Valor: "{{permiso_cre}}", Tipo: "autocompletar", Descripcion: "estación"},
	} {
		if err := hacerPaso(ses, p, vars, ports.ManejadorEjecucion{}, res); err != nil {
			t.Fatal(err)
		}
	}
	v, _ := ses.pagina.Locator("#elegida").InputValue()
	if v != "PL/1234/EXP/ES/2015" {
		t.Fatalf("no se eligió la sugerencia: %q", v)
	}
}
