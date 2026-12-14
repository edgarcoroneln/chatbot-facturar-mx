# Evaluación de Seguridad — Bot Telegram CFDI (MVP Comercial)

> **Fecha:** 14-dic-2026 | **Rama:** `feat/mvp-comercial` | **Entorno:** Local (desarrollo)

---

## 1. Estado Actual de Seguridad

| Componente | Estado | Observación |
|------------|--------|-------------|
| Token de Telegram | ⚠️ Riesgo | Token anterior expuesto en historial de git. Debe rotarse en @BotFather. |
| Cifrado de credenciales | ✅ Implementado | AES-256-GCM por tenant en `EncryptionService`. |
| Clave de cifrado | ⚠️ Por defecto | Si no se define `ENCRYPTION_KEY`, se usa clave por defecto (solo dev). |
| Variables de entorno | ✅ Correctas | `.env.example` con placeholders, `.env` no se commitea. |
| SQLite | ⚠️ Local | Archivo local sin cifrado en repositorio. |
| Logs | ✅ Limpios | No se escriben contraseñas ni tokens en `bot.log`. |
| Autenticación | ⚠️ Básica | Solo `chat_id` de Telegram. Sin 2FA. |
| Inyección SQL | ✅ Mitigado | Prepared statements (`?`) en todas las consultas. |
| Rate limiting | ❌ Ausente | Sin límite de mensajes por usuario. |
| Validación de entrada | ✅ Parcial | RFC y CP validados. |

---

## 2. Vulnerabilidades y Mitigaciones

### V-01: Token de Telegram expuesto (Crítica)
El token `<TOKEN_REDACTADO>` estuvo commiteado.
**Mitigación:** Rotar token en @BotFather antes de cualquier prueba. Usar variable de entorno, nunca hardcodear.

### V-02: Clave de cifrado por defecto (Media)
En desarrollo se usa `0123456789abcdef0123456789abcdef` si no hay `ENCRYPTION_KEY`.
**Mitigación:** Definir `ENCRYPTION_KEY` de 32 bytes en `.env` para cada tenant en producción.

### V-03: Autenticación solo por chat_id (Media)
Cualquier persona que conozca el token del bot podría interactuar si el bot está en grupo público.
**Mitigación:** Mantener el bot privado, solo chat_id autorizados. Considerar lista blanca de chat_ids.

### V-04: Sin rate limiting (Baja)
Posible abuso oDoS vía mensajes masivos.
**Mitigación:** Implementar límite de mensajes por chat_id en el bot.

### V-05: SQLite sin cifrado en repositorio (Media)
Si el repositorio se expone, los datos de facturas son legibles.
**Mitigación:** Volumen Docker persistente, cifrado de disco en producción, nunca commitear `data/`.

### V-06: Webhook no implementado (Informativo)
Solo polling disponible. Webhook retorna error.
**Mitigación:** Implementar webhook con HTTPS para producción en VPS.

---

## 3. Checklist de Seguridad antes de Pruebas

- [ ] Token de Telegram rotado en @BotFather
- [ ] `ENCRYPTION_KEY` definido en `.env` (32 bytes)
- [ ] `.env` en `.gitignore` (verificado)
- [ ] `bot.log` y `*.log` en `.gitignore` (verificado)
- [ ] Ningún secret en el código fuente
- [ ] Base de datos `data/` no commiteada
- [ ] Logs revisados: sin contraseñas ni tokens
