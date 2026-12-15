// Package portales resuelve el portal de facturación de comercios que tienen un portal por
// sucursal.
//
// G500: cada gasolinera es independiente y factura en su propio portal (FacturaGAS de ControlGAS).
// La página https://g500network.com/facturacion-en-linea/ busca la estación por su permiso de la
// CRE —impreso en el ticket— y regresa la liga a su portal. Aquí se usa esa misma búsqueda.
package portales

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const urlBusquedaG500 = "https://g500network.com/wp-admin/admin-ajax.php"

// DirectorioG500 implementa ports.DirectorioEstaciones con el buscador de estaciones de G500.
type DirectorioG500 struct {
	url    string
	client *http.Client
}

func NewDirectorioG500() *DirectorioG500 {
	return &DirectorioG500{url: urlBusquedaG500, client: &http.Client{Timeout: 10 * time.Second}}
}

type estacionG500 struct {
	CRE    string `json:"cre"`
	Nombre string `json:"esn"`
	Portal string `json:"bill"`
}

func normalizarPermiso(p string) string {
	return strings.ToUpper(strings.ReplaceAll(p, " ", ""))
}

// PortalPorPermisoCRE regresa la liga al portal de facturación de la estación ("" si no es G500).
func (d *DirectorioG500) PortalPorPermisoCRE(permiso string) (string, error) {
	permiso = normalizarPermiso(permiso)
	if permiso == "" {
		return "", nil
	}
	cuerpo := url.Values{"action": {"get_stations"}, "term": {permiso}, "opt": {"1"}}
	resp, err := d.client.PostForm(d.url, cuerpo)
	if err != nil {
		return "", fmt.Errorf("buscando estación G500: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("buscador de estaciones G500 respondió %d", resp.StatusCode)
	}
	datos, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	var estaciones []estacionG500
	if err := json.Unmarshal(datos, &estaciones); err != nil {
		return "", fmt.Errorf("respuesta inesperada del buscador G500: %w", err)
	}
	for _, e := range estaciones {
		if normalizarPermiso(e.CRE) == permiso && strings.HasPrefix(e.Portal, "https://") {
			return e.Portal, nil
		}
	}
	return "", nil // no es una estación G500
}
