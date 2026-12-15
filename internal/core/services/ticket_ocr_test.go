package services

import (
	"strings"
	"testing"
	"time"

	"asistente-facturacion/internal/core/domain"
)

// Texto tal como lo regresa el OCR de macOS (un renglón por altura) para el ticket de ejemplo.
const textoOCRVision = `TIENDAS EJEMPLO S.A. DE C.V.
RFC: TEJ010101AB1
SUC. 0457 METEPEC CENTRO
AV. TECNOLOGICO 100, METEPEC MEX
FECHA: 15/12/2026 HORA: 09:41
TICKET: 4581237  CAJA: 03
1 AGUA NATURAL 1L  18.00
2 GALLETAS MARIAS  34.00
1 CAFE AMERICANO  37.00
SUBTOTAL  76.72
IVA 16%  12.28
TOTAL  89.00
PAGO TARJETA DEBITO  89.00
FACTURA EN: facturacion.tiendasejemplo.mx
CODIGO DE FACTURACION: A7K3-92QX
FACTURE DENTRO DEL MES DE SU COMPRA
GRACIAS POR SU COMPRA`

// Gasolinera ficticia: importe en el renglón siguiente, pago en efectivo con cambio, fecha con
// mes en letras y "Web ID" para facturar.
const textoOCRGasolinera = `BIENVENIDO
Servicio Gasolinero del Valle
R.F.C. SGV-150301-QW2
Estación 8821
Fecha: 03-dic-2026 18:22
Transacción No. 0099812
Magna 40.12 L
TOTAL A PAGAR
$1,250.00
EFECTIVO 1,300.00
CAMBIO 50.00
Web ID: 7731-AB90
Factura en https://www.gasvalle.com.mx/facturacion`

const textoOCRRestaurante = `La Cocina de Prueba
Folio 000A12
2026/11/28
Subtotal 431.03
IVA 68.97
Total 500.00
Tarjeta de credito ****1234
Solicite su factura en factura.cocinaprueba.com o al correo facturas@cocinaprueba.com`

func TestParsearTextoTicket(t *testing.T) {
	casos := []struct {
		nombre, texto                              string
		comercio, folio, codigo, portal, rfc, pago string
		total                                      float64
		fecha                                      string
	}{
		{"vision", textoOCRVision, "TIENDAS EJEMPLO S.A. DE C.V.", "4581237", "A7K3-92QX", "https://facturacion.tiendasejemplo.mx", "TEJ010101AB1", "Tarjeta de débito", 89.00, "2026-12-15"},
		{"gasolinera", textoOCRGasolinera, "Servicio Gasolinero del Valle", "0099812", "7731-AB90", "https://www.gasvalle.com.mx/facturacion", "SGV150301QW2", "Efectivo", 1250.00, "2026-12-03"},
		{"restaurante", textoOCRRestaurante, "La Cocina de Prueba", "000A12", "", "https://factura.cocinaprueba.com", "", "Tarjeta de crédito", 500.00, "2026-11-28"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := ParsearTextoTicket(c.texto)
			if d.Comercio != c.comercio {
				t.Errorf("Comercio = %q, esperado %q", d.Comercio, c.comercio)
			}
			if d.Total != c.total {
				t.Errorf("Total = %.2f, esperado %.2f", d.Total, c.total)
			}
			if d.Fecha.Format("2006-01-02") != c.fecha {
				t.Errorf("Fecha = %s, esperado %s", d.Fecha.Format("2006-01-02"), c.fecha)
			}
			if d.Folio != c.folio {
				t.Errorf("Folio = %q, esperado %q", d.Folio, c.folio)
			}
			if d.CodigoFacturacion != c.codigo {
				t.Errorf("Código = %q, esperado %q", d.CodigoFacturacion, c.codigo)
			}
			if d.PortalFacturacion != c.portal {
				t.Errorf("Portal = %q, esperado %q", d.PortalFacturacion, c.portal)
			}
			if d.RFCComercio != c.rfc {
				t.Errorf("RFC = %q, esperado %q", d.RFCComercio, c.rfc)
			}
			if d.FormaPago != c.pago {
				t.Errorf("FormaPago = %q, esperado %q", d.FormaPago, c.pago)
			}
		})
	}
}

func TestParsearTextoTicket_FechaFuturaNoSeAcepta(t *testing.T) {
	futuro := time.Now().AddDate(1, 0, 0).Format("02/01/2006")
	d := ParsearTextoTicket("Tienda X\nFECHA: " + futuro + "\nTOTAL 10.00")
	if !d.Fecha.IsZero() {
		t.Errorf("una fecha futura no debe aceptarse: %v", d.Fecha)
	}
}

func TestCorregirCampoTicket(t *testing.T) {
	var d DatosTicket
	if err := CorregirCampoTicket(&d, "total", "$1,234.5"); err != nil || d.Total != 1234.5 {
		t.Errorf("total: %v %v", err, d.Total)
	}
	if err := CorregirCampoTicket(&d, "fecha", "15/12/2026"); err != nil || d.Fecha.Format("2006-01-02") != "2026-12-15" {
		t.Errorf("fecha: %v %v", err, d.Fecha)
	}
	if err := CorregirCampoTicket(&d, "portal", "facturacion.tienda.com"); err != nil || d.PortalFacturacion != "https://facturacion.tienda.com" {
		t.Errorf("portal: %v %q", err, d.PortalFacturacion)
	}
	if err := CorregirCampoTicket(&d, "folio", "ninguno"); err != nil || d.Folio != "" {
		t.Errorf("folio: %v %q", err, d.Folio)
	}
	if err := CorregirCampoTicket(&d, "total", "mucho"); err == nil {
		t.Error("un total no numérico debe rechazarse")
	}
	if err := CorregirCampoTicket(&d, "fecha", "ayer"); err == nil {
		t.Error("una fecha sin formato debe rechazarse")
	}
}

type ocrFalso struct{ texto string }

func (o ocrFalso) ExtraerTexto([]byte) (string, error) { return o.texto, nil }

type pdfFalso struct{ texto string }

func (p pdfFalso) ExtraerTexto([]byte) (string, error) { return p.texto, nil }

// Con OCR conectado, llava no se usa: sus datos inventados no deben llegar a la factura.
func TestLeerTicket_UsaOCRYNoElModelo(t *testing.T) {
	svc, repo, _ := nuevoServicioTicket(t, respuestaLlavaSucia) // llava diría "OXXO" y $1,234.50
	svc.SetLectorTicket(ocrFalso{texto: textoOCRVision}, pdfFalso{})

	ticket, err := svc.LeerTicket(12345, []byte("foto"))
	if err != nil {
		t.Fatal(err)
	}
	if ticket.Comercio != "TIENDAS EJEMPLO S.A. DE C.V." || ticket.Total != 89.00 {
		t.Fatalf("se usaron datos del modelo y no del OCR: %+v", ticket)
	}
	if facturas, _ := repo.ListarFacturasPorEstado(domain.EstadoEsperando, 1); len(facturas) != 0 {
		t.Fatal("leer el ticket no debe crear la factura antes de que el usuario confirme")
	}

	ticket.Total = 90.00 // el usuario corrigió el total
	if err := svc.ConfirmarTicket(12345, *ticket); err != nil {
		t.Fatal(err)
	}
	facturas, _ := repo.ListarFacturasPorEstado(domain.EstadoEsperando, 1)
	if len(facturas) != 1 || facturas[0].Monto != 90.00 || facturas[0].CodigoFacturacion != "A7K3-92QX" {
		t.Fatalf("la factura debe usar los datos confirmados: %+v", facturas)
	}
}

func TestLeerTicket_PDFUsaElTextoDelPDF(t *testing.T) {
	svc, _, _ := nuevoServicioTicket(t, respuestaLlavaSucia)
	svc.SetLectorTicket(nil, pdfFalso{texto: textoOCRRestaurante})
	ticket, err := svc.LeerTicket(12345, []byte("%PDF-1.7 ..."))
	if err != nil {
		t.Fatal(err)
	}
	if ticket.Total != 500.00 || ticket.Comercio != "La Cocina de Prueba" {
		t.Fatalf("PDF mal leído: %+v", ticket)
	}
}

// Un comercio nuevo detectado en un ticket anterior no debe arrastrarse al siguiente.
func TestConfirmarTicket_NoArrastraComercioAnterior(t *testing.T) {
	svc, _, _ := nuevoServicioTicket(t, respuestaLlavaSucia)
	svc.SetLectorTicket(ocrFalso{texto: textoOCRVision}, nil)
	ticket, _ := svc.LeerTicket(1, []byte("foto"))
	_ = svc.ConfirmarTicket(1, *ticket)
	if svc.ObtenerComercioDetectado() == nil {
		t.Fatal("esperaba comercio nuevo")
	}
	incompleto := *ticket
	incompleto.Total = 0
	_ = svc.ConfirmarTicket(1, incompleto)
	if svc.ObtenerComercioDetectado() != nil {
		t.Fatal("el comercio del ticket anterior siguió marcado como detectado")
	}
}

func TestParsearTextoTicket_LetrasCirilicas(t *testing.T) {
	d := ParsearTextoTicket("Tienda X\nTICK\u0415T: 4581237\nTOTAL 10.00\nFECHA 01/12/2026")
	if d.Folio != "4581237" {
		t.Errorf("Folio = %q (la Е cirílica debe leerse como E)", d.Folio)
	}
}

// Caso real reportado: el OCR partió la dirección del portal y se tomaba "https://rk.com/".
func TestParsearTextoTicket_URLPartidaPorElOCR(t *testing.T) {
	casos := map[string]string{
		"Mi APP G500 descarga, factura y gana https://miappg500.g500network.com/":   "https://miappg500.g500network.com/",
		"Mi APP G500 descarga, factura y gana https://miappg500.g500netwo rk.com/":  "https://miappg500.g500network.com/",
		"Mi APP G500 descarga, factura y gana https://miappg500. g500network.com/":  "https://miappg500.g500network.com/",
		"Mi APP G500 descarga, factura y gana https : //miappg500.g500network.com/": "https://miappg500.g500network.com/",
		"Factura en www. tienda-ejemplo.com.mx/facturacion o en caja":               "https://www.tienda-ejemplo.com.mx/facturacion",
		"Facture en https://factura.ejemplo.com/ correo: ayuda@ejemplo.com":         "https://factura.ejemplo.com/",
	}
	for linea, esperado := range casos {
		if got := ParsearTextoTicket("SERVICIO X\nTOTAL 300.00\n" + linea).PortalFacturacion; got != esperado {
			t.Errorf("%q -> %q, esperado %q", linea, got, esperado)
		}
	}
	// "Factura en:" y la dirección en el renglón de abajo
	if got := ParsearTextoTicket("TIENDA\nTOTAL 1.00\nwww.otrositio.com\nFACTURA EN:\nfacturas.tienda.mx").PortalFacturacion; got != "https://facturas.tienda.mx" {
		t.Errorf("dirección en el renglón siguiente: %q", got)
	}
}

// Estructura de un ticket real de gasolinera G500 (datos de la estación cambiados): la dirección
// del portal viene cortada en dos renglones, el folio trae un guion y el WebID va abajo.
const textoOCRGasolineraG500 = `G500
SERVICIO EJEMPLO 1
AV. DE PRUEBA 100
50000 Centro
Toluca
Tel. : 5215500000000
RFC  : SEJ960402AB1
PermisoCRE: PL/0000/EXP/ES/2015
Fecha: 11/12/2026 15:21
***** ORIGINAL *****
Comprobante: 123456
FOLIO:  - 000000123499
PUBLICO EN GENERAL
Producto  6 Super
Litros  12,610
-Emporte  300,00
TOTAL  : 300.00
F. Pago  : Tarjeta de Debito
1Muchas Gracias!
LA VENTA PODRA SER FACTURADA
ANTES DE FIN DE MES
WEBID PARA FACTURA
00847-0065-0CSJME-4
Mi APP 6500 descarga, factura y
gana https://miappg500.g500netwo
rK.com/`

func TestParsearTextoTicket_GasolineraG500(t *testing.T) {
	d := ParsearTextoTicket(textoOCRGasolineraG500)
	if d.PortalFacturacion != "https://miappg500.g500network.com/" {
		t.Errorf("Portal = %q", d.PortalFacturacion)
	}
	if d.CodigoFacturacion != "00847-0065-0CSJME-4" {
		t.Errorf("WebID = %q", d.CodigoFacturacion)
	}
	if d.Folio != "000000123499" {
		t.Errorf("Folio = %q", d.Folio)
	}
	if d.Total != 300.00 || d.Fecha.Format("2006-01-02") != "2026-12-11" || d.RFCComercio != "SEJ960402AB1" || d.FormaPago != "Tarjeta de débito" {
		t.Errorf("datos inesperados: %+v", d)
	}
}

func TestMensajeFacturaManual(t *testing.T) {
	f := &domain.Factura{Comercio: "SERVICIO EJEMPLO 1", CodigoFacturacion: "00847-0065-0CSJME-4", FolioTicket: "000000123499",
		Monto: 300, Fecha: time.Date(2026, 12, 11, 0, 0, 0, 0, time.Local), RFCReceptor: "LIR2405255F9", UsoCFDI: "G03"}
	m := mensajeFacturaManual(f, &domain.Comercio{PortalURL: "https://miappg500.g500network.com/"})
	for _, esperado := range []string{"https://miappg500.g500network.com/", "00847-0065-0CSJME-4", "000000123499", "$300.00", "11/12/2026", "LIR2405255F9", "G03"} {
		if !strings.Contains(m, esperado) {
			t.Errorf("falta %q en:\n%s", esperado, m)
		}
	}
}

type directorioFalso struct{ portales map[string]string }

func (d directorioFalso) PortalPorPermisoCRE(p string) (string, error) { return d.portales[p], nil }

// Gasolinera G500: la dirección impresa es la app de lealtad; el portal real de la estación sale
// del directorio por su permiso CRE.
func TestLeerTicket_GasolineraUsaPortalDeLaEstacion(t *testing.T) {
	if d := ParsearTextoTicket(textoOCRGasolineraG500); d.PermisoCRE != "PL/0000/EXP/ES/2015" {
		t.Fatalf("PermisoCRE = %q", d.PermisoCRE)
	}
	svc, repo, _ := nuevoServicioTicket(t, nil)
	svc.SetLectorTicket(ocrFalso{texto: textoOCRGasolineraG500}, nil)
	portalEstacion := "https://g500facturagas.azurewebsites.net/?PermisoCRE=PL/0000/EXP/ES/2015&seccion="
	svc.SetDirectorioEstaciones(directorioFalso{portales: map[string]string{"PL/0000/EXP/ES/2015": portalEstacion}})

	ticket, err := svc.LeerTicket(1, []byte("foto"))
	if err != nil {
		t.Fatal(err)
	}
	if ticket.PortalFacturacion != portalEstacion {
		t.Fatalf("Portal = %q, esperado el de la estación", ticket.PortalFacturacion)
	}
	_ = repo
}

// Si el comercio ya estaba en el catálogo con otro portal y el usuario confirma uno nuevo, se
// usa y se guarda el confirmado.
func TestConfirmarTicket_ActualizaPortalDelCatalogo(t *testing.T) {
	svc, _, _ := nuevoServicioTicket(t, nil)
	comercios := svc.comercioRepo.(*MockComercioRepository)
	comercios.obtenerNotFound = false
	viejo := &domain.Comercio{TenantID: 1, Nombre: "SERVICIO EJEMPLO 1", PortalURL: "https://miappg500.g500network.com/"}
	comercios.GuardarComercio(viejo)

	ticket := ParsearTextoTicket(textoOCRGasolineraG500)
	ticket.PortalFacturacion = "https://g500facturagas.azurewebsites.net/?PermisoCRE=PL/0000/EXP/ES/2015&seccion="
	_ = svc.ConfirmarTicket(1, ticket)
	if c, _ := comercios.ObtenerComercioPorNombre("SERVICIO EJEMPLO 1", 1); c.PortalURL != ticket.PortalFacturacion {
		t.Fatalf("el catálogo sigue con %q", c.PortalURL)
	}
}
