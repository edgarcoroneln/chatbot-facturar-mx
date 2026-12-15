package playwright

import (
	"encoding/json"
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
