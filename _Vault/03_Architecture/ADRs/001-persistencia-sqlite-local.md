# ADR-001: Persistencia local con SQLite

## Estado
Aceptado

## Contexto
El agente necesita persistir el catálogo de comercios aprendido (nombre, portal, campos de facturación, credenciales opcionales) y el estado de cada factura (pendiente, completada, fallida, reintentos). Las opciones consideradas fueron:
- SQLite local dentro del contenedor Docker
- Archivos de log en Google Drive
- PostgreSQL / MySQL externos

## Decisión
Usar **SQLite local** como base de datos principal dentro del contenedor Docker.

## Razones
- Costo cero, sin servidor externo que mantener
- Cumple el requisito de "correr en local primero"
- Arquitectura hexagonal: el dominio depende de un puerto de repositorio; el adaptador es SQLite, fácil de cambiar si fuera necesario
- Google Drive se reserva para entrega de archivos (XML/PDF) y registro en Sheets, no como base de datos transaccional
- Archivos de log en Drive añaden latencia y dependen de credenciales de Google para operaciones de estado simples

## Consecuencias
- Positivo: simplicidad, cero costo, funciona offline localmente
- Negativo: si el contenedor se destruye sin volumen persistente, se pierden los datos; se debe montar un volumen Docker para `data/`

## Seguimiento
Se crea un volumen Docker `asistente-facturacion_data` mapeado a `/app/data` para persistir la base de datos SQLite.
