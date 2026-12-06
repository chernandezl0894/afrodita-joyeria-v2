# 25 — DLQ y reconciliación de pagos

> Actualizado: 2026-12-06. Replay manual de la DLQ de pagos, reintento automático y reintento manual de órdenes `sync_failed` desde el admin.

## 1. DLQ de pagos

La cola principal confirma pagos en EC Shop. Si el worker falla repetidamente, el mensaje termina en:

```text
afrodita-dev-checkout-payment-dlq
```

La cola principal y la DLQ existen en SQS. Las alarmas `checkout-dlq` y `checkout-queue-age` ya notifican al SNS de checkout.

## 2. Replay manual

Comando:

```bash
cd backend
PAYMENT_QUEUE_URL="https://sqs.us-east-1.amazonaws.com/883886327411/afrodita-dev-checkout-payment" \
PAYMENT_DLQ_URL="https://sqs.us-east-1.amazonaws.com/883886327411/afrodita-dev-checkout-payment-dlq" \
go run ./cmd/replay-dlq -dry-run
```

`-dry-run` lista los mensajes sin moverlos. Para replay real:

```bash
cd backend
PAYMENT_QUEUE_URL="https://sqs.us-east-1.amazonaws.com/883886327411/afrodita-dev-checkout-payment" \
PAYMENT_DLQ_URL="https://sqs.us-east-1.amazonaws.com/883886327411/afrodita-dev-checkout-payment-dlq" \
go run ./cmd/replay-dlq -limit 10
```

El comando:

1. Recibe mensajes de la DLQ.
2. Los reenvía a la cola principal.
3. Borra el mensaje original de la DLQ.
4. Loguea cada mensaje y el total.

Validar antes de ejecutar en producción:

- Revisar el body del mensaje.
- Confirmar que la causa del fallo ya se corrigió.
- Ejecutar primero con `-dry-run`.
- Revisar la alarma y los logs del worker después del replay.

## 3. Reconciliación de `sync_failed`

Una orden queda `sync_failed` cuando el pago fue cobrado pero EC Shop rechazó la confirmación.

La Lambda `afrodita-dev-cleanup` corre cada hora y, además de limpiar órdenes abandonadas:

1. Busca órdenes `sync_failed` con más de 5 minutos desde su última actualización.
2. Reintenta `ConfirmPayment` en EC Shop con el `culqiChargeId`.
3. Si funciona, marca la orden como `synced`.
4. Si falla, la deja para el siguiente ciclo y registra el error.

Reintento manual: entra a `/admin/ordenes?status=sync_failed` y usa **Reintentar sync** en la orden.
El endpoint es `POST /v1/admin/orders/{id}/retry-sync` (JWT + grupo `admin`) y no requiere esperar
al ciclo horario.

Logs:

```text
checkout.manual_sync_retry
cleanup.sync_reconciled
cleanup.sync_retry_failed
cleanup.sync_failed_missing_charge
```

## 4. Verificación

```bash
aws logs tail /aws/lambda/afrodita-dev-cleanup --since 2h --region us-east-1
```

Buscar:

```text
cleanup.sync_reconciled
```

Consultar una orden:

```bash
curl -s "https://deqifh3xn5.execute-api.us-east-1.amazonaws.com/v1/orders/<token>" \
  | jq '.data | {status,paymentStatus,culqiChargeId}'
```

## 5. Límites

- El replay es manual y con límite. No se hace automático para evitar loops.
- Las órdenes `sync_failed` se reintentan cada hora; si el problema es permanente, seguirán fallando y habrá que corregir la causa.
- Para una orden con más de 7 días, evaluar si el reintento sigue teniendo sentido o si requiere revisión manual.
