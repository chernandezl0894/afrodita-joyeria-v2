# 22 — Logs en vivo de Afrodita

> Actualizado: 2026-12-04. Comandos para seguir la operación desde CloudWatch.

## 1. Log groups

| Componente | Log group |
|---|---|
| API Go | `/aws/lambda/afrodita-dev-api` |
| Worker de pagos | `/aws/lambda/afrodita-dev-checkout-worker` |
| Sync de catálogo | `/aws/lambda/afrodita-dev-sync` |
| Storefront SSR | `/aws/lambda/afrodita-dev-web` |

Los logs del API son JSON estructurado:

```json
{"time":"...","level":"INFO","msg":"checkout.payment.enqueued","order_id":"..."}
```

Campos útiles: `level`, `msg`, `order_id`, `error`, `refund_id`, `culqi_charge_id`.

## 2. Seguir un log en vivo

```bash
aws logs tail /aws/lambda/afrodita-dev-api \
  --follow \
  --since 5m \
  --region us-east-1
```

Worker:

```bash
aws logs tail /aws/lambda/afrodita-dev-checkout-worker \
  --follow \
  --since 5m \
  --region us-east-1
```

Sync:

```bash
aws logs tail /aws/lambda/afrodita-dev-sync \
  --follow \
  --since 30m \
  --region us-east-1
```

Web:

```bash
aws logs tail /aws/lambda/afrodita-dev-web \
  --follow \
  --since 5m \
  --region us-east-1
```

Si el perfil por defecto no tiene permisos:

```bash
aws logs tail /aws/lambda/afrodita-dev-api \
  --follow \
  --since 5m \
  --region us-east-1 \
  --profile chernandezl
```

## 3. Ver varios logs a la vez

Usa `tmux` con una ventana por Lambda:

```bash
tmux new -s afrodita
```

Dentro de tmux:

```bash
aws logs tail /aws/lambda/afrodita-dev-api --follow --since 5m --region us-east-1
```

Luego `Ctrl+b c` para crear otra ventana y repetir con el worker, sync o web.

## 4. Filtrar errores

El campo `level` permite filtrar:

```bash
aws logs tail /aws/lambda/afrodita-dev-api \
  --follow \
  --since 15m \
  --filter-pattern '{ $.level = "ERROR" }' \
  --region us-east-1
```

O filtrar por mensaje:

```bash
aws logs tail /aws/lambda/afrodita-dev-api \
  --follow \
  --since 15m \
  --filter-pattern '{ $.msg = "checkout.payment.failed" }' \
  --region us-east-1
```

También puedes usar `grep` local:

```bash
aws logs tail /aws/lambda/afrodita-dev-api --follow --since 15m --region us-east-1 \
  | grep -iE 'error|failed|checkout|culqi|ecshop'
```

## 5. Eventos importantes

| Mensaje | Significado |
|---|---|
| `checkout.payment.3ds_required` | Culqi pidió 3DS; se mantiene la orden `reserved` |
| `checkout.payment.enqueued` | Pago cobrado y enviado al worker SQS |
| `checkout.payment.failed` | Cargo rechazado o error de Culqi |
| `checkout.payment.sync_failed` | Cobro OK, fallo al confirmar en EC Shop |
| `ecshop.refund.applied` | Webhook de reembolso aplicado en Afrodita |
| `resolve ecshop webhook secret` | No pudo leer el secreto de SSM |

## 6. CloudWatch Logs Insights

En la consola: **CloudWatch → Logs Insights**, selecciona el log group y usa:

```sql
fields @timestamp, level, msg, order_id, error
| filter level = "ERROR"
| sort @timestamp desc
| limit 50
```

Checkout y reembolsos:

```sql
fields @timestamp, msg, order_id, refund_id, culqi_charge_id
| filter msg like /checkout|ecshop|culqi/
| sort @timestamp desc
| limit 100
```

Worker:

```sql
fields @timestamp, msg, order_id, error
| filter msg like /payment|confirmation|sync/
| sort @timestamp desc
| limit 100
```

## 7. Seguir el JSON con jq

`aws logs tail --format json` devuelve objetos con el mensaje del log. Para ver solo errores:

```bash
aws logs tail /aws/lambda/afrodita-dev-api \
  --follow \
  --since 15m \
  --format json \
  --region us-east-1 \
  | jq -r 'select(.message | contains("\"level\":\"ERROR\"")) | .message'
```

## 8. Limitaciones actuales

- API Gateway no tiene access logs habilitados.
- CloudFront no tiene logs en vivo; solo métricas.
- Las Lambdas no tienen retención de logs configurada explícitamente.
- Para tráfico HTTP conviene habilitar access logs de API Gateway y CloudFront más adelante.

## 9. Comandos rápidos

```bash
# API en vivo
aws logs tail /aws/lambda/afrodita-dev-api --follow --since 5m --region us-east-1

# Worker en vivo
aws logs tail /aws/lambda/afrodita-dev-checkout-worker --follow --since 5m --region us-east-1

# Solo errores del API
aws logs tail /aws/lambda/afrodita-dev-api --follow --since 15m \
  --filter-pattern '{ $.level = "ERROR" }' --region us-east-1

# Reembolsos EC Shop
aws logs tail /aws/lambda/afrodita-dev-api --follow --since 15m \
  --filter-pattern '{ $.msg = "ecshop.refund.applied" }' --region us-east-1
```
