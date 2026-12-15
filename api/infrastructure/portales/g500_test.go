package portales

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestPortalPorPermisoCRE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("action") != "get_stations" || r.Form.Get("opt") != "1" {
			t.Errorf("petición inesperada: %v", r.Form)
		}
		if r.Form.Get("term") == "PL/1234/EXP/ES/2015" {
			w.Write([]byte(`[{"id":"1","cre":"PL\/1234\/EXP\/ES\/2015","esn":"Estacion Ejemplo","bill":"https:\/\/g500facturagas.azurewebsites.net\/?PermisoCRE=PL\/1234\/EXP\/ES\/2015&seccion="}]`))
			return
		}
		w.Write([]byte(`[]`))
	}))
	defer srv.Close()
	d := &DirectorioG500{url: srv.URL, client: srv.Client()}

	portal, err := d.PortalPorPermisoCRE("pl/1234/exp/es/2015")
	if err != nil || portal != "https://g500facturagas.azurewebsites.net/?PermisoCRE=PL/1234/EXP/ES/2015&seccion=" {
		t.Fatalf("portal = %q, err = %v", portal, err)
	}
	if portal, err := d.PortalPorPermisoCRE("PL/9999/EXP/ES/2020"); err != nil || portal != "" {
		t.Fatalf("una estación que no es G500 debe dar vacío: %q %v", portal, err)
	}
}

// Consulta el buscador real de G500. Solo corre con G500_REAL=1.
func TestPortalPorPermisoCRE_Real(t *testing.T) {
	if os.Getenv("G500_REAL") == "" {
		t.Skip("define G500_REAL=1 para consultar g500network.com")
	}
	portal, err := NewDirectorioG500().PortalPorPermisoCRE("PL/1751/EXP/ES/2015")
	t.Logf("portal=%q err=%v", portal, err)
	if err != nil || portal == "" {
		t.Fatal("no se encontró el portal")
	}
}
