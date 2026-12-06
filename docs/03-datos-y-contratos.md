# 03 — Datos y contratos

> Fuente de verdad del modelo DynamoDB, estados de orden y contratos con `ec-shop.store`.
> Última actualización: 2026-12-06.

## 1. DynamoDB

Tres tablas on-demand con claves `pk`/`sk`. Dinero en **céntimos** y fechas ISO 8601 UTC.

### 1.1 `catalog`

| PK | SK | Contenido |
|---|---|---|
| `PRODUCT#<id>` | `META` | producto |
| `PRODUCT#<id>` | `VARIANT#<variantId>` | variante + stock cacheado |
| `PRODUCT#<id>` | `IMAGE#<imageId>` | imagen |
| `SLUG#<slug>` | `META` | puntero `{productId}` |
| `VARIANT#<id>` | `META` | variante por ID `{productId}` |
| `BRAND#<id>` / `CATEGORY#<id>` / `SUBCATEGORY#<id>` / `TAG#<id>` | `META` | metadatos |
| `PRODUCTS#<status>` / `CATEGORY#<id>` / `BRAND#<id>` | `PRODUCT#<createdAt>#<id>` | listados |

Se usa el patrón de **items puntero** para evitar GSIs. Si el catálogo crece, se puede migrar a GSIs
sin cambiar los contratos de la API.

### 1.2 `orders`

| PK | SK | Contenido |
|---|---|---|
| `ORDER#<id>` | `META` | orden completa |
| `PUBLIC_TOKEN#<token>` | `META` | puntero `{orderId}` |

Campos principales: `status`, `paymentStatus`, `currency`, totales, `customer`, `shipping`, `items`,
`mainStoreOrderId`, `culqiChargeId`, `refundId`, `refundedAt`, `createdAt`, `updatedAt`, `ttl`.

La creación usa `TransactWriteItems` para escribir la orden y el puntero del token de forma atómica.

### 1.3 `sync`

| PK | SK | Contenido |
|---|---|---|
| `SYNC#<resource>` | `STATE` | watermark y último error |
| `SYNCRUN#<ulid>` | `META` | historial de ejecuciones (TTL 30 días) |

### 1.4 TTL

- `pending_payment`: 7 días.
- `payment_failed`: 30 días.
- `sync_failed`: sin TTL (revisión manual).
- `SYNCRUN`: 30 días.

### 1.5 Estados de orden

| Estado | Significado |
|---|---|
| `pending_payment` | orden local creada, sin cargo |
| `reserved` | stock reservado, esperando 3DS |
| `paid` | Culqi cobró, pendiente de sincronizar |
| `synced` | pago confirmado en EC Shop |
| `payment_failed` | cargo o 3DS fallido |
| `sync_failed` | cobro OK, fallo al confirmar en EC Shop |
| `cancelled` | cancelada |
| `refunded` | reembolsada desde EC Shop |

## 2. Contratos con `ec-shop.store`

### 2.1 Base

| Tema | Valor |
|---|---|
| Base URL | `https://ec-shop.store` |
| Prefijo | `/api/v1` |
| Auth | Sanctum Bearer token server-to-server |
| Abilities | `catalog-sync:read`, `inventory-sync:read`, `orders-sync:read` |
| Paginación | cursor, `per_page` máx. 200 |
| Incremental | `updated_since` ISO 8601 UTC |
| Scoping | `brand_id = 6` (Afrodita) |

### 2.2 Endpoints

| Método | Ruta | Uso |
|---|---|---|
| GET | `/api/v1/sync/brands` | marcas |
| GET | `/api/v1/sync/categories` | categorías |
| GET | `/api/v1/sync/subcategories` | subcategorías |
| GET | `/api/v1/sync/products` | productos |
| GET | `/api/v1/sync/variants` | variantes |
| GET | `/api/v1/sync/variant-images` | imágenes |
| GET | `/api/v1/sync/tags` | tags |
| GET | `/api/v1/sync/inventory` | stock |
| GET | `/api/v1/sync/countries` / `departments` / `provinces` / `districts` | geografía |
| GET | `/api/v1/orders/{externalOrderId}` | consultar orden |
| POST | `/api/v1/orders` | crear orden (reserva stock) |
| POST | `/api/v1/orders/{externalOrderId}/cancel` | cancelar/restaurar stock |
| POST | `/api/v1/webhooks/ecshop` (Afrodita) | reembolso |

### 2.3 Crear orden

```json
{
  "external_order_id": "01J8Z3K4M5N6P7Q8R9S0T1U2V3",
  "currency": "PEN",
  "shipping_cost": 1500,
  "discount_amount": 0,
  "order_status": "pending",
  "payment_status": "unpaid",
  "customer": {
    "email": "cliente@example.com",
    "contact": "987654321",
    "first_name": "Ana",
    "last_name": "Pérez",
    "phone": "987654321",
    "doc_type": "dni",
    "doc_number": "12345678",
    "observation": "Entregar por la tarde"
  },
  "items": [
    { "sku": "AFR-001-ORO", "quantity": 1, "price_per_unit": 24900 }
  ]
}
```

- Idempotente por `(store_integration_id, external_order_id)`.
- Bloquea stock y descuenta en una transacción; falla si no hay stock.
- Calcula totales en el servidor; **no revalida** `price_per_unit`.
- El `shipping_type` se normaliza: `delivery` → `scheduled`.

### 2.4 Cancelar

```json
{ "note": "Pago rechazado", "mark_refunded": true }
```

Restaura stock, marca `cancelled` y, si aplica, `payment_status=refunded`. Es idempotente.

### 2.5 Reembolso (EC Shop → Afrodita)

```http
POST /v1/webhooks/ecshop
X-Afrodita-Timestamp: 1760000000
X-Afrodita-Signature: <hex hmac sha256>
```

Firma: `HMAC-SHA256(secret, timestamp + "." + raw_body)`, ventana de 5 min. Payload:
`external_order_id`, `order_number`, `culqi_charge_id`, `payment_status`, `refund_id`,
`refund_amount`, `occurred_at`. Afrodita solo marca `refunded`; no llama a la API de reembolsos de
Culqi.

## 3. Backend Go

```text
backend/
├── cmd/{api,sync,worker,cleanup,replay-dlq}
└── internal/
    ├── admin/            # dashboard, inventario, órdenes, sync
    ├── catalog/          # productos, categorías, marcas, sitemap
    ├── checkout/         # prepare, confirm, cancel, worker
    ├── cleanup/          # órdenes abandonadas + retry sync_failed
    ├── dynamo/           # repositorios
    ├── integrations/     # ecshop (webhook/reembolsos/complaints)
    ├── mainstore/        # cliente HTTP de EC Shop
    ├── orders/           # modelo y estados
    ├── payments/         # Culqi
    ├── reviews/          # reseñas de tienda y producto
    ├── shipping/         # departamentos/provincias/distritos
    └── platform/         # config, router, lambdahttp
```

API endpoints públicos: `/health`, `/v1/products`, `/v1/products/{slug}`, `/v1/sitemap/products`,
`/v1/categories`, `/v1/brands`, `/v1/shipping/addresses`, `/v1/reviews`,
`/v1/checkout/{prepare,confirm,cancel}`, `/v1/orders/{token}`, `/v1/webhooks/ecshop`,
`/v1/complaints`.

Admin (JWT + grupo `admin`): `/v1/admin/dashboard`, `/inventory`, `/orders` (filtro `status`),
`/orders/{id}/retry-sync`, `/sync`.

Estándares: `slog` JSON, errores envueltos con contexto, dependencias por interfaces, tests con
fakes y `go vet`/`golangci-lint` en CI.
