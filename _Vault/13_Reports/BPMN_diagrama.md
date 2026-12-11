# Diagrama BPMN — asistente facturación

## Descripción
Mapea los procesos de comunicación, herramientas (tools), actores y sistemas para la facturación CFDI (México) recibiendo tickets por Telegram, navegando portales de comercios, enviando por correo cuando no hay portal, organizando en Google Drive y registrando en Google Sheets.

## Actores
- **Usuario**: envía fotos/PDFs de tickets por Telegram, provee credenciales de comercio cuando se solicitan, revisa fallas manualmente.
- **Telegram Bot**: canal de entrada de tickets y canal de salida de notificaciones.
- **Agente IA (Go + ADK)**: orquesta extracción, navegación, decisión de LLM, reintentos y reporte.
- **LLM Múltiple**: enrutador paramétrico (Ollama local para clasificación/extracción simple; Gemini como frontera solo si es estrictamente necesario).
- **Playwright headless**: navegación autónoma de portales de comercios (Chrome/Chromium en contenedor).
- **Comercio**: portal web de facturación o buzón de correo para solicitud de factura.
- **SMTP / Gmail API**: envío de solicitud de factura por correo electrónico.
- **Google Drive API**: almacenamiento de XML y PDF generados, organizados por mes.
- **Google Sheets API**: registro de cada factura (estatus, comercio, monto, fecha, links).
- **SQLite**: catálogo de comercios aprendido y estado de cada factura.

## Diagrama (Mermaid BPMN-style)

```mermaid
flowchart TD
    %% Inicio
    A([Inicio]) --> B[Usuario envía ticket<br/>foto o PDF por Telegram]

    %% Recepción y validación
    B --> C{Telegram Bot recibe archivo}
    C --> D[Agente extrae datos del ticket:<br/>RFC, nombre, monto, fecha, productos,<br/>comercio, correo si aplica]
    D --> E{¿Datos válidos?}
    E -->|No| F[Telegram: solicitar al usuario<br/>ticket legible o datos faltantes]
    F --> B
    E -->|Sí| G[Guardar en SQLite:<br/>factura estado = PENDIENTE]

    %% Catálogo de comercios (aprendizaje)
    G --> H{¿Comercio en catálogo SQLite?}
    H -->|No| I[Telegram: solicitar al usuario<br/>portal de facturación y credenciales<br/>si el sitio las requiere]
    I --> J[Guardar comercio en catálogo SQLite]
    J --> K[Navegar portal del comercio<br/>con Playwright headless]
    H -->|Sí| K

    %% Navegación y facturación
    K --> L{¿Factura generada y timbrada?}
    L -->|Sí| M[Descargar XML y PDF del comercio]
    L -->|No / Fallo| N[Reintento 1 y 2<br/>con Playwright]
    N --> O{¿Éxito tras reintentos?}
    O -->|No| P[Telegram: notificar al usuario<br/>fallo tras 2 reintentos<br/>solicitar solución o alternativa]
    O -->|Sí| M
    P --> Q([Espera intervención manual])

    %% Comercios sin portal (correo)
    L -->|Comercio sin portal| R[Enviar solicitud de factura por correo<br/>SMTP / Gmail API]
    R --> S{¿Respuesta con XML/PDF?}
    S -->|Sí| M
    S -->|No / Tiempo agotado| P

    %% Almacenamiento y registro
    M --> T[Guardar XML y PDF en Google Drive<br/>organizados por mes,<br/>nombrados: Comercio_Fecha_RFC]
    T --> U[Registrar en Google Sheets:<br/>comercio, monto, fecha, RFC,<br/>estatus, link Drive]

    %% Notificación al usuario
    U --> V[Factura estado = COMPLETADA en SQLite]

    %% Reporte ejecutivo diario
    W[Cron: 23:59 CDMX cada día] --> X{¿Hay facturas nuevas hoy?}
    X -->|No| Y[Fin del día, no se envía reporte]
    X -->|Sí| Z[Telegram: reporte ejecutivo diario<br/>con todas las facturas del día y su estatus]
    Z --> AA([Fin])

    %% Estilos
    style A fill:#e1f5e1,stroke:#2e7d32
    style AA fill:#e1f5e1,stroke:#2e7d32
    style Q fill:#fff3e0,stroke:#ef6c00
    style Y fill:#e1f5e1,stroke:#2e7d32
    style P fill:#ffebee,stroke:#c62828

    linkStyle default stroke:#666,stroke-width:2px
    linkStyle 0,1,2,3,4,5 stroke:#1976d2,stroke-width:2px
```

## Flujos clave

| Flujo | Descripción |
|-------|-------------|
| Entrada | Usuario envía ticket por Telegram → Bot recibe → Agente extrae datos |
| Validación | Si datos inválidos → solicita ticket legible al usuario |
| Catálogo | Si comercio nuevo → solicita portal y credenciales → guarda en SQLite |
| Navegación | Playwright navega portal del comercio → genera CFDI |
| Reintentos | Si falla → 2 reintentos automáticos → si sigue fallando, notifica al usuario |
| Sin portal | Envía solicitud por correo SMTP/Gmail → espera respuesta con XML/PDF |
| Almacenamiento | Guarda XML/PDF en Google Drive (por mes, nombrado) |
| Registro | Registra en Google Sheets con estatus |
| Reporte | Cada 23:59 CDMX, si hay facturas nuevas → reporte ejecutivo por Telegram; si no hay, no envía |

## Tools (herramientas del agente)
- `extraer_datos_ticket(imagen)` → LLM local (Ollama)
- `navegar_portal(url, campos)` → Playwright headless
- `enviar_correo(destinatario, asunto, cuerpo)` → SMTP/Gmail API
- `subir_drive(archivo, carpeta_mes)` → Google Drive API
- `registrar_sheets(fila)` → Google Sheets API
- `consultar_catalogo(comercio)` → SQLite
- `guardar_estado(factura, estatus)` → SQLite

## Reglas de negocio
1. Costo mínimo: LLM local para clasificación/extracción; Gemini solo si es estrictamente necesario.
2. Máximo 2 reintentos automáticos por falla de portal.
3. Reporte diario solo si hay facturas nuevas.
4. Todo documentado en Vault; código fuera del Vault (solo docs y planes dentro).
