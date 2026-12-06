# 13 — Runbook de operaciones

> Guía para diagnosticar y resolver incidentes en producción.

> Para seguir logs en vivo, filtros de errores y eventos de checkout, ver [22 — Logs en vivo](22-logs-en-vivo.md).

---

## 1. Alarmas y primeras acciones

| Alarma | Umbral | Primera acción |
|---|---|---|
| `api-5xx` | ≥ 10 en 2 de 3 ventanas de 5 min | Revisar access logs y logs del API; confirmar que no sea throttling |
| `api-throttles` | ≥ 1 throttle en 5 min | Revisar cuota de concurrencia de Lambda y `ConcurrentExecutions` |
| `api-latency` | p99 ≥ 8 s en 2 de 3 ventanas | Revisar dependencia lenta (DynamoDB, tienda principal, Culqi) |
| `api-errors` | ≥ 1 error en 5 min | Ver `request_id` y stack trace |
| `web-errors` | ≥ 1 error en 5 min | Revisar Lambda Web (SSR) |
| `web-5xx` | CloudFront 5xx ≥ 1 % en 2 de 3 ventanas | Revisar distribución, origen y WAF |
| `checkout-dlq` | ≥ 1 mensaje | Revisar mensaje; corregir causa; replay |
| `checkout-queue-age` | > 5 min | Revisar worker y dependencia de la tienda principal |
| `checkout-worker-errors` | ≥ 1 error en 5 min | Ver `order_id` y stack trace |
| `sync-errors` | ≥ 1 error en 5 min | Ver logs de la Lambda sync |
| `sync-stale` | > 30 min sin éxito | Revisar credenciales/token, red, rate limit |
| `cleanup-errors` | ≥ 1 error en 15 min | Revisar Lambda cleanup |
| `Budget` | 50/80/100 % de $5 | Revisar Cost Explorer; apagar recursos innecesarios |

Dashboard y logs de acceso:

- API: `afrodita-<env>-api` y `/aws/apigateway/afrodita-<env>-api-access`.
- Checkout: `afrodita-<env>-checkout`.
- Web: `afrodita-<env>-web`.
- Órdenes `sync_failed`: en `/admin/ordenes?status=sync_failed` puedes reintentar manualmente; el
  reintento automático sigue corriendo cada hora desde la Lambda de cleanup.

---

## 2. DLQ: inspección y replay

### 2.1 Inspeccionar

```bash
aws sqs receive-message \
  --queue-url <dlq-url> \
  --max-number-of-messages 10 \
  --attribute-names All \
  --message-attribute-names All
```

### 2.2 Replay (mover mensajes a la cola principal)

```bash
cd backend
PAYMENT_QUEUE_URL="<queue-url>" PAYMENT_DLQ_URL="<dlq-url>" \
  go run ./cmd/replay-dlq -dry-run
```

Sin `-dry-run` reenvía y borra el mensaje original. Usar `-limit N` para lotes pequeños.

Detalle completo en [`25-dlq-reconciliacion.md`](25-dlq-reconciliacion.md).

Reglas:

- Revisar el `lastError` y el `orderId` antes de reenviar.
- No reenviar si la orden ya está `synced` (idempotencia).
- Reenviar en lotes pequeños.
- Documentar el incidente.

---

## 3. Sync atascado

Síntomas: `SyncStale`, watermark no avanza, admin muestra error.

1. Revisar logs de la Lambda `sync`.
2. Verificar token y `brand_id`.
3. Probar el endpoint manualmente:

```bash
curl -s -H "Authorization: Bearer $TOKEN" \
  "https://ec-shop.store/api/v1/sync/inventory?per_page=1" | jq
```

4. Si es `429`, respetar `Retry-After` y esperar.
5. Si es `5xx`, reintentar; si persiste, contactar a la tienda principal.
6. Forzar sync desde el admin (Fase 6) o invocar la Lambda manualmente:

```bash
aws lambda invoke --function-name afrodita-prod-sync /tmp/sync.json
cat /tmp/sync.json
```

7. Si hay un lock huérfano, esperar el TTL (10 min) o eliminarlo con cuidado.

---

## 4. Tienda principal caída

1. El checkout **no debe cobrar** si no puede reservar stock.
2. Mostrar mensaje claro al usuario.
3. Monitorear la cola SQS y la DLQ.
4. Cuando vuelva, reintentar confirmaciones pendientes.
5. Ejecutar reconciliación:

```bash
aws lambda invoke --function-name afrodita-prod-sync /tmp/reconcile.json
```

6. Comparar órdenes `paid` locales con el estado remoto.

---

## 5. Culqi

| Síntoma | Acción |
|---|---|
| Cobros rechazados masivos | Revisar estado de Culqi; llaves correctas; logs |
| Webhook no llega | Verificar URL, secreto, logs de API Gateway |
| Doble cobro | Revisar idempotencia; reembolsar el duplicado |
| Reembolso | Usar API de Culqi y registrar en la orden |

Nunca loggear números de tarjeta, CVV ni tokens completos.

---

## 6. Rollback de DNS

Si la nueva tienda falla en producción:

1. Cambiar el `A`/`ALIAS` del apex a la IP del VPS antiguo (TTL 300 s).
2. Verificar `https://afrodita-joyeria.com`.
3. Comunicar el incidente.
4. Mantener la nueva infraestructura para diagnóstico.
5. Corregir y reintentar el cutover.

El VPS antiguo se mantiene encendido al menos 2 semanas después del cutover.

---

## 7. Rotación de secretos

1. Generar nuevo valor (Culqi, token, webhook).
2. `aws ssm put-parameter --overwrite`.
3. Forzar nuevas invocaciones en frío (deploy o actualización de env).
4. Verificar que los flujos funcionan.
5. Revocar el valor anterior en el proveedor.

---

## 8. Restauración de DynamoDB

- PITR activado en prod (35 días).
- Restaurar a una tabla nueva:

```bash
aws dynamodb restore-table-to-point-in-time \
  --source-table-name afrodita-prod-orders \
  --target-table-name afrodita-prod-orders-restored \
  --restore-date-time 2026-11-25T10:00:00Z
```

- Validar datos.
- Cambiar la variable de entorno de la Lambda a la tabla restaurada.
- Documentar el incidente.

---

## 9. Checklist de incidente

- [ ] Identificar la alarma y el impacto.
- [ ] Revisar logs con `request_id`.
- [ ] Determinar si es AWS, tienda principal o Culqi.
- [ ] Mitigar (rollback, replay, deshabilitar checkout).
- [ ] Comunicar estado.
- [ ] Registrar causa raíz.
- [ ] Agregar test o alarma para prevenirlo.
- [ ] Actualizar el runbook.

---

## 10. Contactos y recursos

| Recurso | Enlace |
|---|---|
| AWS Console | https://console.aws.amazon.com |
| CloudWatch Logs | `/aws/lambda/afrodita-<env>-*` |
| Tienda principal | `https://ec-shop.store` |
| Culqi | Panel de Culqi |
| Fathom | Panel de Fathom |
| GitHub Actions | Repositorio del proyecto |
| Documentación | `docs/` |

---

## 11. Despliegue y rotación de secretos (2026-12-01)

### 11.1 Pipeline

- Un push a `main` con cambios en `frontend/**` o `infra/**` dispara:
  - `Frontend`: lint, check, test y build.
  - `Infra`: build de artefactos y CDK deploy.
- Los cambios solo de documentación no despliegan.
- El job de infra usa GitHub Variables (`BUDGET_EMAIL`, `ADMIN_EMAIL`, `COGNITO_DOMAIN_PREFIX`, `CULQI_*`, `CHECKOUT_DRY_RUN`, `AWS_ROLE_ARN`, `AWS_REGION`) y el secreto `SESSION_SECRET`.
- El CDK falla de forma explícita si falta configuración de despliegue; no usa defaults inseguros.
- La rama `main` tiene required checks, pero un administrador puede saltarlos con push directo. Preferir PR y verificar los workflows.

### 11.2 Rotar `SESSION_SECRET`

```bash
openssl rand -hex 32 | gh secret set SESSION_SECRET
```

1. Ejecutar un deploy de infra (push a `main` o re-run del workflow).
2. Las sesiones admin existentes quedan invalidadas; es esperado.
3. Verificar login admin y que el storefront público siga en 200.

### 11.3 Dominio

- `https://afrodita-joyeria.com/` sigue en el stack anterior hasta el cutover.
- El preview v2 es `https://de8870zdv2cu4.cloudfront.net`.
- No cambiar DNS ni callbacks de Cognito sin una ventana de cutover y confirmación del usuario.
