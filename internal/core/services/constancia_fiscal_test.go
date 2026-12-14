package services

import (
	"errors"
	"testing"
)

// Textos con el formato de la Constancia de Situación Fiscal del SAT, con datos ficticios.
// Los extractores de PDF suelen juntar renglones o partir etiquetas, por eso hay variantes
// con y sin saltos de línea.

const constanciaPersonaMoral = `CONSTANCIA DE SITUACIÓN FISCAL
CÉDULA DE IDENTIFICACIÓN FISCAL
EXL010101AB1
Registro Federal de Contribuyentes
EJEMPLO LONAS E IMPRESIONES
Nombre, denominación o razón social
Datos de Identificación del Contribuyente:
RFC: EXL010101AB1
Denominación/Razón Social: EJEMPLO LONAS E IMPRESIONES
Régimen Capital: SOCIEDAD ANONIMA DE CAPITAL VARIABLE
Nombre Comercial:
Fecha inicio de operaciones: 01 DE ENERO DE 2001
Estatus en el padrón: ACTIVO
Datos del domicilio registrado
Código Postal:06600 Tipo de Vialidad: CALLE
Nombre de Vialidad: REFORMA Número Exterior: 100
Actividades Económicas:
Orden Actividad Económica Porcentaje Fecha Inicio Fecha Fin
1 Alquiler de oficinas y locales comerciales 10 01/01/2001
2 Impresión de formas continuas y otros impresos 90 01/01/2001
Regímenes:
Régimen Fecha Inicio Fecha Fin
Régimen General de Ley Personas Morales 01/01/2001
Obligaciones:
Descripción de la Obligación Descripción Vencimiento Fecha Inicio Fecha Fin
`

const constanciaPersonaFisicaEnUnRenglon = `CONSTANCIA DE SITUACION FISCAL Datos de Identificación del Contribuyente: RFC: PEGJ800101AB2 CURP: PEGJ800101HDFRRN09 Nombre (s): JUAN Primer Apellido: PÉREZ Segundo Apellido: GARCÍA Fecha inicio de operaciones: 01 DE MARZO DE 2015 Estatus en el padrón: ACTIVO Datos del domicilio registrado Código Postal: 44100 Tipo de Vialidad: AVENIDA Correo electrónico: juan.ejemplo@correo.mx Actividades Económicas: Orden Actividad Económica 1 Servicios de consultoría en computación 100 Regímenes: Régimen Fecha Inicio Fecha Fin Régimen Simplificado de Confianza 01/01/2022 Obligaciones: ...`

// Formato real que produce el extractor con el PDF del SAT (datos ficticios): la sección de
// datos pierde los espacios y el RFC queda pegado a la siguiente etiqueta. Así venía
// "CSF LONAS E IMP.pdf", el caso reportado.
const constanciaFormatoExtractorSAT = `Página 1 de 3
CÉDULA DE IDENTIFICACIÓN FISCAL
EIM2405255A1Registro Federal de ContribuyentesEJEMPLO LONAS E IMPRESOS RCNombre, denominación o razón socialidCIF: 12345678901VALIDA TU INFORMACIÓN FISCAL
CONSTANCIA DE SITUACIÓN FISCAL
Datos de Identificación del Contribuyente:
RFC:EIM2405255A1Denominación/RazónSocial:EJEMPLOLONASEIMPRESOSRCRégimenCapital:SociedadporAccionesSimplificadadeCapitalVariableNombreComercial:EJEMPLOFechainiciodeoperaciones:25DEMAYODE2024
Datos del domicilio registrado
CódigoPostal:52140TipodeVialidad:CALLENombredeVialidad:HIDALGO
Actividades Económicas:
Página 2 de 31Inmobiliariasycorredoresdebienesraíces1527/08/2024
Regímenes:
Régimen
Fecha Inicio
Fecha FinRégimen Simplificado de Confianza25/05/2024
Obligaciones:
Fecha FinEntero de retenciones mensuales de ISR por sueldos y salarios25/05/2024
,denuncias@sat.gob.mx
`

func TestParsearConstancia_FormatoRealDelExtractor(t *testing.T) {
	if !EsConstanciaSituacionFiscal(constanciaFormatoExtractorSAT) {
		t.Fatal("no reconoció la constancia")
	}
	d := ParsearConstanciaSituacionFiscal(constanciaFormatoExtractorSAT)

	if d.RFC != "EIM2405255A1" {
		t.Errorf("RFC = %q (el RFC viene pegado a 'Denominación')", d.RFC)
	}
	if d.Nombre != "EJEMPLO LONAS E IMPRESOS RC" {
		t.Errorf("Nombre = %q (debe tomarse del encabezado, con espacios)", d.Nombre)
	}
	if d.CodigoPostal != "52140" {
		t.Errorf("CodigoPostal = %q (la etiqueta viene sin espacio)", d.CodigoPostal)
	}
	// "sueldos y salarios" aparece en Obligaciones; el régimen es el de la sección Regímenes
	if d.RegimenFiscal != "626" {
		t.Errorf("RegimenFiscal = %q", d.RegimenFiscal)
	}
	// el correo de denuncias del SAT no es el del contribuyente
	if d.Correo != "" {
		t.Errorf("Correo = %q, se esperaba vacío", d.Correo)
	}
}

func TestParsearConstancia_PersonaMoral(t *testing.T) {
	d := ParsearConstanciaSituacionFiscal(constanciaPersonaMoral)

	if d.RFC != "EXL010101AB1" {
		t.Errorf("RFC = %q", d.RFC)
	}
	// CFDI 4.0: la razón social va sin el régimen capital (S.A. de C.V.)
	if d.Nombre != "EJEMPLO LONAS E IMPRESIONES" {
		t.Errorf("Nombre = %q", d.Nombre)
	}
	if d.CodigoPostal != "06600" {
		t.Errorf("CodigoPostal = %q", d.CodigoPostal)
	}
	// "Alquiler" aparece en actividades; el régimen debe salir de la sección Regímenes
	if d.RegimenFiscal != "601" {
		t.Errorf("RegimenFiscal = %q (%s)", d.RegimenFiscal, d.RegimenDescripcion)
	}
	if f := d.Faltantes(); len(f) != 0 {
		t.Errorf("no deberían faltar campos: %v", f)
	}
}

func TestParsearConstancia_PersonaFisicaSinSaltosDeLinea(t *testing.T) {
	d := ParsearConstanciaSituacionFiscal(constanciaPersonaFisicaEnUnRenglon)

	if d.RFC != "PEGJ800101AB2" {
		t.Errorf("RFC = %q", d.RFC)
	}
	if d.Nombre != "JUAN PÉREZ GARCÍA" {
		t.Errorf("Nombre = %q", d.Nombre)
	}
	if d.CodigoPostal != "44100" {
		t.Errorf("CodigoPostal = %q", d.CodigoPostal)
	}
	if d.RegimenFiscal != "626" {
		t.Errorf("RegimenFiscal = %q", d.RegimenFiscal)
	}
	if d.Correo != "juan.ejemplo@correo.mx" {
		t.Errorf("Correo = %q", d.Correo)
	}
}

func TestParsearConstancia_ReportaFaltantes(t *testing.T) {
	d := ParsearConstanciaSituacionFiscal("RFC: EXL010101AB1")
	f := d.Faltantes()
	if d.RFC == "" || len(f) != 3 {
		t.Errorf("se esperaban 3 faltantes con RFC presente, se obtuvo RFC=%q faltantes=%v", d.RFC, f)
	}
}

func TestEsConstanciaSituacionFiscal(t *testing.T) {
	if !EsConstanciaSituacionFiscal(constanciaPersonaMoral) {
		t.Error("no reconoció una constancia con acentos")
	}
	if !EsConstanciaSituacionFiscal(constanciaPersonaFisicaEnUnRenglon) {
		t.Error("no reconoció una constancia sin acentos")
	}
	if EsConstanciaSituacionFiscal("OXXO TICKET TOTAL $125.00 GRACIAS POR SU COMPRA") {
		t.Error("confundió un ticket con una constancia")
	}
}

type extractorPDFFalso struct {
	texto string
	err   error
}

func (e extractorPDFFalso) ExtraerTexto([]byte) (string, error) { return e.texto, e.err }

func nuevoOnboardingConstancia(t *testing.T) (*OnboardingService, *MockLLMService) {
	t.Helper()
	llm := NewMockLLMService()
	svc := NewOnboardingService(1, NewMockUsuarioEmisorRepository(), NewMockRFCEmisorRepository(),
		NewMockTelegramService(), NewMockDriveService(true), NewMockSheetsService(true), llm)
	return svc, llm
}

// Reproduce el error reportado: la constancia "CSF LONAS E IMP.pdf" no se leía porque la
// extracción era un stub que siempre regresaba datos vacíos.
func TestExtraerCartaSituacion_LeeElPDFConExtractor(t *testing.T) {
	svc, _ := nuevoOnboardingConstancia(t)
	svc.SetExtractorPDF(extractorPDFFalso{texto: constanciaPersonaMoral})

	if !svc.EsConstanciaSituacionFiscal([]byte("%PDF")) {
		t.Fatal("no reconoció la constancia por su contenido")
	}
	datos, err := svc.ExtraerCartaSituacion([]byte("%PDF"))
	if err != nil {
		t.Fatal(err)
	}
	if datos["rfc"] != "EXL010101AB1" || datos["regimen_fiscal"] != "601" || datos["codigo_postal"] != "06600" {
		t.Errorf("datos inesperados: %v", datos)
	}
}

func TestExtraerCartaSituacion_SinTextoUsaLLM(t *testing.T) {
	svc, llm := nuevoOnboardingConstancia(t)
	svc.SetExtractorPDF(extractorPDFFalso{err: errors.New("PDF escaneado sin texto")})
	llm.datosCarta = map[string]interface{}{"rfc": "PEGJ800101AB2"}

	if svc.EsConstanciaSituacionFiscal([]byte("%PDF")) {
		t.Error("sin texto no debería reconocerse como constancia por contenido")
	}
	datos, err := svc.ExtraerCartaSituacion([]byte("%PDF"))
	if err != nil {
		t.Fatal(err)
	}
	if datos["rfc"] != "PEGJ800101AB2" {
		t.Errorf("no recurrió al LLM: %v", datos)
	}
}
