# 01 — Runbook de operaciones

> Abre este documento durante un incidente. Comandos AWS con el perfil SSO local
> `--profile chernandezl`; en CI se usa el rol acotado por OIDC.

## 1. Acceso rápido

| Recurso | Valor |
|---|---|
| Tienda | `https://afrodita-joyeria.com` |
| API | `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com` |
| Admin | `https://afrodita-joyeria.com/admin` |
| Tienda fuente | `https://ec-shop.store` |
| Región AWS | `us-east-1` |
| Log groups | `/aws/lambda/afrodita-dev-{api,checkout-worker,sync,web}` |
| Access logs API | `/aws/apigateway/afrodita-dev-api-access` (14 días) |
| Dashboards | `afrodita-dev-api`, `afrodita-dev-checkout`, `afrodita-dev-web` |

## 2. Alarmas y primera acción

| Alarma | Umbral | Primera acción |
|---|---|---|
| `api-5xx` | ≥ 10 en 2 de 3 ventanas de 5 min | Revisar access logs y logs del API; descartar throttling |
| `api-throttles` | ≥ 1 throttle en 5 min | Revisar cuota de concurrencia y `ConcurrentExecutions` |
| `api-latency` | p99 ≥ 8 s en 2 de 3 ventanas | Revisar DynamoDB, tienda principal o Culqi |
| `api-errors` | ≥ 1 error en 5 min | Ver `request_id` y stack trace |
| `web-errors` | ≥ 1 error en 5 min | Revisar Lambda Web (SSR) |
| `web-5xx` | CloudFront 5xx ≥ 1 % en 2 de 3 ventanas | Revisar distribución, origen y WAF |
| `checkout-dlq` | ≥ 1 mensaje | Inspeccionar; corregir causa; replay |
| `checkout-queue-age` | > 5 min | Revisar worker y tienda principal |
| `checkout-worker-errors` | ≥ 1 error en 5 min | Ver `order_id` y stack trace |
| `sync-errors` | ≥ 1 error en 5 min | Ver logs de la Lambda sync |
| `sync-stale` | > 30 min sin éxito | Revisar token, red o rate limit |
| `cleanup-errors` | ≥ 1 error en 15 min | Revisar Lambda cleanup |
| `Budget` | 50/80/100 % de $5 | Revisar Cost Explorer |

Todas notifican al topic SNS `CheckoutAlerts` (correo de alertas).

## 3. Logs

```bash
aws logs tail /aws/lambda/afrodita-dev-api --follow --since 5m \
  --region us-east-1 --profile chernandezl

aws logs tail /aws/lambda/afrodita-dev-checkout-worker --follow --since 5m \
  --region us-east-1 --profile chernandezl

aws logs tail /aws/lambda/afrodita-dev-sync --follow --since 30m \
  --region us-east-1 --profile chernandezl

aws logs tail /aws/lambda/afrodita-dev-web --follow --since 5m \
  --region us-east-1 --profile chernandezl
```

Los logs del API son JSON con `level`, `msg`, `request_id`, `order_id` y `error`.

Solo errores:

```bash
aws logs tail /aws/lambda/afrodita-dev-api --follow --since 15m \
  --filter-pattern '{ $.level = "ERROR" }' \
  --region us-east-1 --profile chernandezl
```

Logs Insights:

```sql
fields @timestamp, level, msg, request_id, order_id, error
| filter level = "ERROR"
| sort @timestamp desc
| limit 50
```

Access logs (ruta, IP, status, latencia):

```bash
aws logs filter-log-events \
  --log-group-name /aws/apigateway/afrodita-dev-api-access \
  --filter-pattern '{ $.status = 5* }' \
  --max-items 50 \
  --region us-east-1 --profile chernandezl
```

Eventos útiles: `checkout.payment.3ds_required`, `checkout.payment.enqueued`,
`checkout.payment.failed`, `checkout.payment.sync_failed`, `checkout.manual_sync_retry`,
`ecshop.refund.applied`, `cleanup.sync_reconciled`.

## 4. DLQ de pagos: inspección y replay

Cola principal: `afrodita-dev-checkout-payment`; DLQ: `afrodita-dev-checkout-payment-dlq`.

```bash
aws sqs receive-message \
  --queue-url https://sqs.us-east-1.amazonaws.com/883886327411/afrodita-dev-checkout-payment-dlq \
  --max-number-of-messages 10 --attribute-names All --message-attribute-names All \
  --region us-east-1 --profile chernandezl
```

Replay (primero en seco):

```bash
cd backend
PAYMENT_QUEUE_URL="https://sqs.us-east-1.amazonaws.com/883886327411/afrodita-dev-checkout-payment" \
PAYMENT_DLQ_URL="https://sqs.us-east-1.amazonaws.com/883886327411/afrodita-dev-checkout-payment-dlq" \
  go run ./cmd/replay-dlq -dry-run
```

Para mover mensajes, quita `-dry-run` y usa `-limit 10`. Reglas: revisar el `lastError` y el
`orderId`, no reenviar órdenes ya `synced`, hacerlo en lotes pequeños y documentar el incidente.

## 5. `sync_failed`

Una orden queda `sync_failed` cuando el pago se cobró pero `ec-shop.store` rechazó la confirmación.

- Automático: la Lambda `afrodita-dev-cleanup` reintenta cada hora las órdenes con más de 5 min.
- Manual: `/admin/ordenes?status=sync_failed` → **Reintentar sync**.
- Endpoint: `POST /v1/admin/orders/{id}/retry-sync` (JWT + grupo `admin`).
- Logs: `checkout.manual_sync_retry`, `cleanup.sync_reconciled`, `cleanup.sync_retry_failed`.

Verificar una orden:

```bash
curl -s "https://deqifh3xn5.execute-api.us-east-1.amazonaws.com/v1/orders/<token>" \
  | jq '.data | {status,paymentStatus,culqiChargeId}'
```

## 6. Sync atascado

Síntomas: `sync-stale`, el watermark no avanza o el admin muestra error.

1. Revisar logs de `afrodita-dev-sync`.
2. Verificar token y `brand_id` en SSM (`/afrodita/dev/mainstore/token`,
   `/afrodita/dev/mainstore/brand-id`).
3. Probar el endpoint:

```bash
curl -s -H "Authorization: Bearer $TOKEN" \
  "https://ec-shop.store/api/v1/sync/inventory?per_page=1" | jq
```

4. Si es `429`, respetar `Retry-After`; si es `5xx`, reintentar y contactar a la tienda principal.
5. Invocar la Lambda manualmente:

```bash
aws lambda invoke --function-name afrodita-dev-sync /tmp/sync.json \
  --region us-east-1 --profile chernandezl
cat /tmp/sync.json
```

6. Si hay un lock huérfano, esperar el TTL (10 min) o eliminarlo con cuidado.

## 7. Tienda principal caída

1. El checkout no debe cobrar si no puede reservar stock.
2. Mostrar un mensaje claro al usuario.
3. Monitorear la cola SQS y la DLQ.
4. Al volver, reintentar confirmaciones pendientes y reconciliar órdenes `paid`.
5. Comparar las órdenes locales `paid` con el estado remoto.

## 8. Culqi

Estado actual: live + 3DS, `CHECKOUT_DRY_RUN=false`, llave secreta en
`/afrodita/dev/culqi/secret-key` y llave pública en GitHub Variables.

| Síntoma | Acción |
|---|---|
| Cobros rechazados masivos | Revisar estado de Culqi, llaves y logs |
| 3DS no completa | La orden queda `reserved`; cancelar libera stock |
| Doble cobro | Revisar idempotencia; reembolsar el duplicado |
| Reembolso | Se origina en EC Shop; Afrodita solo sincroniza el estado |

Nunca registrar números de tarjeta, CVV ni tokens completos.

Rollback a modo prueba:

```bash
gh variable set CHECKOUT_DRY_RUN --body "true" -R chernandezl0894/afrodita-joyeria-v2
gh variable set CULQI_FAKE --body "true" -R chernandezl0894/afrodita-joyeria-v2
```

## 9. Reembolsos EC Shop → Afrodita

```text
EC Shop → Culqi → EC Shop actualiza orden/stock → POST /v1/webhooks/ecshop → Afrodita refunded
```

- Firma: `HMAC-SHA256(secret, timestamp + "." + raw_body)`, ventana de 5 min.
- Secreto: `/afrodita/dev/ecshop/webhook-secret`.
- Respuestas: `200` aplicado, `400` payload inválido, `401` firma inválida, `404` orden no
  encontrada, `503` webhook sin secreto.
- Log: `ecshop.refund.applied`.
- No llamar a la API de reembolsos de Culqi desde Afrodita: el dueño del reembolso es EC Shop.

## 10. Rotación de secretos

1. Generar el nuevo valor (Culqi, token de tienda, webhook o `SESSION_SECRET`).
2. Guardarlo en SSM con `--overwrite` o en GitHub Secrets.
3. Desplegar para forzar nuevas invocaciones en frío.
4. Verificar login admin, checkout y webhook.
5. Revocar el valor anterior en el proveedor.

`SESSION_SECRET`:

```bash
openssl rand -hex 32 | gh secret set SESSION_SECRET
```

Luego ejecutar un deploy de infra. Las sesiones admin existentes quedan invalidadas.

## 11. Restauración de DynamoDB

PITR activo en `catalog`, `orders` y `sync`.

```bash
aws dynamodb restore-table-to-point-in-time \
  --source-table-name afrodita-dev-orders \
  --target-table-name afrodita-dev-orders-restored \
  --restore-date-time 2026-12-01T10:00:00Z \
  --region us-east-1 --profile chernandezl
```

Validar los datos, apuntar la variable de entorno de la Lambda a la tabla restaurada y documentar
el incidente. Para retención mayor a PITR, exportar a S3.

## 12. Checklist de incidente

- [ ] Identificar alarma e impacto.
- [ ] Revisar logs con `request_id`.
- [ ] Determinar si es AWS, tienda principal o Culqi.
- [ ] Mitigar (rollback, replay, deshabilitar checkout).
- [ ] Comunicar estado.
- [ ] Registrar causa raíz.
- [ ] Agregar test o alarma para prevenirlo.
- [ ] Actualizar este runbook.
