# 21 — Reembolsos EC Shop → Afrodita

> Actualizado: 2026-12-04. EC Shop es el dueño del reembolso y del cobro original. Afrodita solo sincroniza el estado local.
>
> **Estado:** endpoint desplegado y probado (`200`), orden `01M8Z5F4W73Q5HTAW445FG0PGH` pasó a `refunded`. El stock de la orden legacy se restauró manualmente porque se creó antes de `stock_discounted_at`.

## 1. Decisión

No se debe llamar a la API de reembolsos de Culqi desde Afrodita mientras EC Shop siga siendo el sistema que gestiona el reembolso. Duplicar la llamada puede provocar doble reembolso o estados inconsistentes.

Flujo correcto:

```text
EC Shop admin o webhook de Culqi
  → Culqi procesa el reembolso
  → EC Shop actualiza la orden y restaura stock
  → EC Shop llama a Afrodita
  → Afrodita marca la orden local como refunded
```

## 2. Endpoint en Afrodita

```http
POST /v1/webhooks/ecshop
```

Headers:

```http
X-Afrodita-Timestamp: 1760000000
X-Afrodita-Signature: <hex hmac sha256>
Content-Type: application/json
```

Firma:

```text
HMAC-SHA256(secret, timestamp + "." + raw_body)
```

La firma se compara en tiempo constante y el timestamp debe estar dentro de 5 minutos.

Payload:

```json
{
  "external_order_id": "01J...",
  "order_number": "uuid-de-ecshop",
  "culqi_charge_id": "chr_live_...",
  "payment_status": "refunded",
  "refund_id": "refund_...",
  "refund_amount": 9900,
  "occurred_at": "2026-12-04T00:00:00Z"
}
```

Respuestas:

| Código | Significado |
|---|---|
| `200` | Aplicado o ya estaba refunded |
| `400` | Payload inválido |
| `401` | Firma inválida |
| `404` | Orden local no encontrada |
| `503` | Webhook sin secreto configurado |

## 3. Secreto compartido

Afrodita lo lee de SSM:

```text
/afrodita/dev/ecshop/webhook-secret
```

EC Shop usa las variables:

```dotenv
AFRODITA_WEBHOOK_URL="https://deqifh3xn5.execute-api.us-east-1.amazonaws.com/v1/webhooks/ecshop"
AFRODITA_WEBHOOK_SECRET="<mismo secreto de SSM>"
AFRODITA_STOREFRONT_URL="https://afrodita-joyeria.com"
```

Para obtener el secreto desde SSM:

```bash
aws ssm get-parameter \
  --name /afrodita/dev/ecshop/webhook-secret \
  --with-decryption \
  --region us-east-1 \
  --profile chernandezl \
  --query Parameter.Value \
  --output text
```

No guardar el secreto en Git.

## 4. Cambios en Afrodita

- Nuevo estado local `refunded`.
- Campos `refundId` y `refundedAt`.
- Repositorio `GetByID` para buscar la orden por `ORDER#<external_order_id>`.
- Servicio `backend/internal/integrations/ecshop` con verificación HMAC.
- Endpoint `POST /v1/webhooks/ecshop`.
- Página de gracias muestra “Tu pedido fue reembolsado”.
- IAM del API Lambda con acceso a `/afrodita/dev/ecshop/webhook-secret`.

## 5. Cambios en EC Shop

- Job `NotifyAfroditaOrderStatusJob` con reintentos y HMAC.
- Se dispara cuando:
  - el admin marca una orden como `refunded`;
  - el webhook de Culqi procesa `refund.creation.succeeded`;
  - se cancela una orden de integración con `mark_refunded=true`.
- El job no corre para órdenes sin `external_order_id`.
- Se evita duplicar la notificación si la orden ya estaba refunded.
- La creación de orden de integración ahora guarda los datos de envío y `stock_discounted_at`.
- La cancelación/reembolso restaura stock y marca `stock_discounted_at = null`.
- La confirmación de pago de una orden de integración ahora envía el correo de compra usando `ApprovedPurchaseNotificationEmailAction`.
- El correo usa el nombre del vendedor/integración (`Afrodita Joyería`) y los datos de envío.

## 6. Correos

El correo de compra se envía desde EC Shop, que ya tiene la infraestructura SMTP y las plantillas:

- Cliente: `ApprovedOrder`.
- Admin: `OrderPlaced`.
- Se envía solo cuando la orden pasa a `paid`.
- Es idempotente por `customer_purchase_email_sent_at` y `admin_purchase_email_sent_at`.
- Para órdenes de Afrodita, el asunto y encabezado usan el nombre de la integración.
- El botón principal apunta a `AFRODITA_STOREFRONT_URL`.

## 7. Verificación

1. Reembolsar una orden de prueba desde EC Shop.
2. Confirmar que el job `NotifyAfroditaOrderStatusJob` se ejecutó.
3. Consultar la orden local:

```bash
curl -s "https://deqifh3xn5.execute-api.us-east-1.amazonaws.com/v1/orders/<token>" | jq '{status,paymentStatus,refundId,refundedAt}'
```

Esperado:

```json
{
  "status": "refunded",
  "paymentStatus": "refunded",
  "refundId": "refund_...",
  "refundedAt": "..."
}
```

4. Revisar que el stock de EC Shop se haya restaurado una sola vez.
5. Revisar la página de gracias: debe mostrar “Tu pedido fue reembolsado”.

## 8. Troubleshooting

| Síntoma | Causa probable |
|---|---|
| Afrodita no cambia a `refunded` | `AFRODITA_WEBHOOK_URL` o secreto mal configurado en EC Shop |
| `401 invalid_signature` | Secreto distinto o body alterado |
| `404 order_not_found` | `external_order_id` no coincide con la orden local |
| Correo no llega | Cola de EC Shop detenida o SMTP con error |
| Stock restaurado dos veces | `stock_discounted_at` ya era null y se volvió a cancelar |

## 9. Pendientes

- Replay manual de webhooks fallidos.
- Alerta si el job de EC Shop agota reintentos.
- Reconciliación periódica de órdenes refunded.
- Webhook de Culqi directo a Afrodita solo si se decide mover la operación de reembolsos a Afrodita.
