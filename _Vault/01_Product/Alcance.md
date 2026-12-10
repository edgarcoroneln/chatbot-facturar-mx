# Alcance — asistente facturación

## Objetivo
Sistema que reciba fotos de tickets, PDFs, etc. y genere lo necesario para navegar autónomamente los sitios web de los comercios y emita por sí mismo las facturas CFDI de acuerdo con la ley mexicana.

## Alcance incluido (MVP)
1. Recepción de comprobantes (fotos, PDFs) — inicialmente por Telegram, futuro app de escritorio o web
2. Extracción de datos del comprobante (RFC, nombre, monto, fecha, productos, etc.)
3. Navegación autónoma de portales de comercios para emitir factura CFDI
4. Emisión de factura por correo electrónico cuando el comercio no tiene portal
5. Descarga de XML y PDF generados
6. Organización y nombrado de archivos en Google Drive
7. Registro de datos en Google Sheets
8. Agente configurable con múltiples LLMs, costo mínimo, modelo de frontera solo si es estrictamente necesario
9. Ejecución local inicialmente, completamente arquitectado con contenedores Docker
10. Arquitectura hexagonal en Go

## Alcance excluido (post-MVP)
- Facturación para comercios fuera de México / SAT no CFDI
- Integración con PAC (Proveedor Autorizado de Certificación) directo — solo navegación web de comercios
- App móvil nativa (solo web/Telegram)

## Restricciones
- Costo mínimo: usar modelos de frontera solo si es estrictamente necesario
- LLM múltiple, configurable y paramétrico para no desperdiciar tokens
- Correr en local inicialmente
- Contenedores Docker desde el inicio
- Arquitectura hexagonal en Go
