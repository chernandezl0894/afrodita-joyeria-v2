# 03 — Contratos con la tienda principal (`ec-shop.store`)

> **Estado 2026-12-01:** el inventario batch y la confirmación de pago ya están implementados y los usa el checkout; el token y `brand_id = 6` están configurados en SSM. Este documento se mantiene como contrato de referencia.
>
> Este documento describe lo que **ya existe** en la tienda principal, lo que **falta** y los **cambios mínimos** que Afrodita necesita. Se basa en la revisión del código de `~/crissis16/code/ec-shop.store`.

---

## 1. Base y autenticación

| Tema | Valor |
|---|---|
| Base URL | `https://ec-shop.store` |
| Prefijo | `/api/v1` |
| Auth | Sanctum Bearer token (server-to-server) |
| Abilities | `catalog-sync:read`, `inventory-sync:read`, `orders-sync:read` |
| Formato | JSON |
| Paginación | Cursor (`cursor`, `per_page` máx. 200) |
| Incremental | `updated_since` (ISO 8601 UTC) |
| Scoping | La integración está atada a un `brand_id` |

El token se crea en la tienda principal para un registro `StoreIntegration` con la marca de Afrodita y las abilities necesarias.

---

## 2. Endpoints existentes

### 2.1 Catálogo

| Método | Ruta | Ability |
|---|---|---|
| GET | `/api/v1/sync/brands` | `catalog-sync:read` |
| GET | `/api/v1/sync/categories` | `catalog-sync:read` |
| GET | `/api/v1/sync/subcategories` | `catalog-sync:read` |
| GET | `/api/v1/sync/products` | `catalog-sync:read` |
| GET | `/api/v1/sync/variants` | `catalog-sync:read` |
| GET | `/api/v1/sync/variant-images` | `catalog-sync:read` |
| GET | `/api/v1/sync/tags` | `catalog-sync:read` |

### 2.2 Inventario

| Método | Ruta | Ability |
|---|---|---|
| GET | `/api/v1/sync/inventory` | `inventory-sync:read` |

Respuesta por variante:

```json
{
  "variant_id": 123,
  "stock_on_hand": 5,
  "stock_reserved": 0,
  "stock_available": 5,
  "updated_at": "2026-11-25T10:00:00+00:00"
}
```

Notas verificadas en código:

- `stock_reserved` siempre es `0`; no hay reservas reales.
- `stock_available = stock_on_hand`.
- `updated_at` = máximo entre `stocks.updated_at` y `variants.updated_at`.
- No acepta filtro por `variant_ids` ni por `sku`.
- `per_page` máximo: 200.

### 2.3 Órdenes

| Método | Ruta | Ability |
|---|---|---|
| GET | `/api/v1/orders/{externalOrderId}` | `orders-sync:read` |
| POST | `/api/v1/orders` | `orders-sync:read` |
| POST | `/api/v1/orders/{externalOrderId}/cancel` | `orders-sync:read` |

#### Crear orden (`POST /api/v1/orders`)

Request:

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
    {
      "sku": "AFR-001-ORO",
      "quantity": 1,
      "price_per_unit": 24900
    }
  ]
}
```

Comportamiento verificado:

- **Idempotente** por `(store_integration_id, external_order_id)` con índice único.
- Si la orden ya existe, devuelve la existente.
- Valida que el SKU pertenezca a la marca de la integración.
- Bloquea las filas de stock (`lockForUpdate`) dentro de una transacción.
- Si no hay stock suficiente, responde error de validación.
- Descuenta stock creando un movimiento negativo en `stocks`.
- Calcula totales en el servidor a partir de `price_per_unit` enviado.
- **No revalida** que `price_per_unit` coincida con el precio actual.
- La respuesta (`OrderSyncResource`) no incluye `items[]` ni `stock_after`.

#### Cancelar orden (`POST /api/v1/orders/{externalOrderId}/cancel`)

```json
{
  "note": "Pago rechazado por Culqi",
  "mark_refunded": true
}
```

Comportamiento verificado:

- Restaura stock creando movimientos positivos.
- Marca la orden como `cancelled`.
- Es idempotente: si ya estaba cancelada, devuelve la orden.
- Opcionalmente marca `payment_status=refunded`.

### 2.4 Geografía y envíos

| Método | Ruta |
|---|---|
| GET | `/api/v1/sync/countries` |
| GET | `/api/v1/sync/departments` |
| GET | `/api/v1/sync/provinces` |
| GET | `/api/v1/sync/districts` |
| GET | `/api/v1/sync/addresses` |

`ProvinceSyncResource` incluye `shipping_price` (entero en céntimos). Los distritos incluyen `province_id`. Afrodita puede calcular el envío con la provincia del distrito, sin duplicar la lógica.

---

## 3. Contratos de datos relevantes

### 3.1 Producto

Campos que expone `ProductSyncResource`:

```json
{
  "id": 1000,
  "name": "Anillo Aurora",
  "slug": "anillo-aurora",
  "description": "Anillo de oro 18k...",
  "image": "https://ec-shop.store/storage/...",
  "image_sizes": {
    "original": "https://ec-shop.store/storage/...",
    "thumb": "https://ec-shop.store/storage/..."
  },
  "status": "published",
  "subcategory_id": 100,
  "brand_id": 1,
  "youtube_video_id": null,
  "created_at": "2026-11-20T10:00:00+00:00",
  "updated_at": "2026-11-24T18:00:00+00:00",
  "deleted_at": null,
  "tags": [{ "id": 1, "name": "Oro", "slug": "oro" }]
}
```

No incluye `seo_title` ni `seo_description` (la tabla `seo` existe, pero no se expone en el recurso).

### 3.2 Variante

```json
{
  "id": 2000,
  "product_id": 1000,
  "sku": "AFR-001-ORO",
  "code": "AFR001",
  "image": "https://ec-shop.store/storage/...",
  "image_sizes": { "original": "...", "thumb": "..." },
  "price": 24900,
  "sale_price": 19900,
  "color": "Dorado",
  "hex": "#D4AF37",
  "size": "Talla 7",
  "include_in_merchant": true,
  "gtin": null,
  "mpn": "AFR001",
  "google_product_category": "Apparel & Accessories > Jewelry",
  "sale_price_starts_at": null,
  "sale_price_ends_at": null,
  "created_at": "...",
  "updated_at": "...",
  "deleted_at": null
}
```

Los precios están en **céntimos** (enteros, PEN).

### 3.3 Inventario

Ver §2.2.

### 3.4 Provincia

```json
{
  "id": 150101,
  "department_id": 15,
  "name": "Lima",
  "ubigeo_code": "150101",
  "shipping_price": 1500,
  "is_active": true,
  "department": { "id": 15, "country_id": 1, "name": "Lima", "ubigeo_code": "15" },
  "country": { "id": 1, "name": "Perú", "iso_code_2": "PE", "iso_code_3": "PER" },
  "updated_at": "..."
}
```

---

## 4. Gaps frente a lo que Afrodita necesita

| Gap | Impacto | Prioridad |
|---|---|---|
| No hay consulta batch de stock por `variant_ids`/`sku` | No se puede validar stock real antes de cobrar | **Alta** |
| No hay endpoint para marcar una orden como pagada | No se puede hacer reserva → cobro → confirmación | **Alta** |
| La orden no devuelve `items[]` ni `stock_after` | No se puede actualizar el cache local sin otro GET | Media |
| No se exponen `seo_title`/`seo_description` del producto | Afrodita debe generar sus propios metas | Media |
| `price_per_unit` no se revalida contra el precio actual | Riesgo de cobrar precio viejo | Media |
| Carrera de idempotencia: dos requests simultáneos pueden violar el índice único | Error 500 poco probable | Baja |
| `stock_reserved` siempre 0 | No hay reservas nativas | Baja |

---

## 5. Cambios propuestos en la tienda principal

> **Estado 2026-12-01:** los dos endpoints de §5.1 están implementados y en uso por el checkout de Afrodita. Se mantiene el contrato como referencia; no modificar la tienda principal sin confirmación.

### 5.1 Obligatorios para el flujo recomendado (implementados y en uso)

#### A) Consulta batch de inventario

```
GET /api/v1/sync/inventory?variant_ids=1,2,3
```

Reglas:

- Sin cursor ni `updated_since`.
- Máximo 100 IDs por request.
- Solo variantes de la marca de la integración.
- Devuelve stock y precio actual para validar antes de cobrar.

Respuesta:

```json
{
  "data": [
    {
      "variant_id": 1,
      "sku": "AFR-001-ORO",
      "stock_on_hand": 5,
      "stock_available": 5,
      "price": 24900,
      "sale_price": 19900,
      "updated_at": "2026-11-25T10:00:00+00:00"
    }
  ],
  "meta": { "synced_at": "2026-11-25T10:00:01+00:00" }
}
```

#### B) Confirmar pago

```
POST /api/v1/orders/{externalOrderId}/payment
```

Request:

```json
{
  "payment_status": "paid",
  "payment_reference": "chr_test_123",
  "paid_at": "2026-11-25T10:05:00+00:00"
}
```

Reglas:

- Idempotente: si ya está `paid`, devuelve la orden.
- Solo permite `paid` o `refunded` (no reabrir una cancelada).
- Devuelve la orden actualizada.

### 5.2 Opcionales (mejoran el proyecto)

| Cambio | Beneficio |
|---|---|
| Incluir `items[]` con `variant_id`, `sku`, `quantity`, `stock_after` | Actualizar cache local sin llamada extra |
| Exponer `seo_title`/`seo_description` en `ProductSyncResource` | SEO sin duplicar contenido |
| Revalidar `price_per_unit` contra el precio actual | Evitar cobrar precios viejos |
| Capturar violación de índice único y devolver la orden existente | Idempotencia robusta ante concurrencia |
| Webhook `stock.updated` | Reducir latencia sin polling (no necesario con 15 min) |

---

## 6. Secuencia recomendada (reserva → cobro → confirmación)

```
Afrodita                         Tienda principal
   │                                   │
   │ GET /inventory?variant_ids=...    │
   │──────────────────────────────────▶│
   │◀──────────────────────────────────│ stock + precio
   │                                   │
   │ POST /orders (unpaid)             │
   │──────────────────────────────────▶│
   │◀──────────────────────────────────│ orden + stock reservado
   │                                   │
   │ Culqi charge                      │
   │──────────────▶ Culqi              │
   │◀────────────── charge_id          │
   │                                   │
   │ POST /orders/{id}/payment (paid)  │
   │──────────────────────────────────▶│
   │◀──────────────────────────────────│ orden pagada
   │                                   │
   │ (fallo de cobro)                  │
   │ POST /orders/{id}/cancel          │
   │──────────────────────────────────▶│ stock restaurado
```

### Estados locales de la orden

```
pending_payment → reserved → paid → synced
       │              │        │
       │              │        └─→ sync_failed (reintento)
       │              └─→ payment_failed → cancelled
       └─→ cancelled (abandono)
```

---

## 7. Manejo de errores y reintentos

| Situación | Acción |
|---|---|
| `429 Too Many Requests` | Respetar `Retry-After`; backoff exponencial con jitter |
| `5xx` o timeout | Reintentar en SQS (hasta 5 veces); luego DLQ |
| `422` stock insuficiente | Cancelar reserva, informar al usuario, no cobrar |
| `409` orden duplicada | Tratar como éxito idempotente; consultar la orden |
| Token inválido/`401` | Alarma; no reintentar en bucle |
| Tienda principal caída | Aceptar checkout solo si se puede reservar; si no, mostrar error y no cobrar |

**Regla de oro:** nunca cobrar si no se pudo reservar stock en la tienda principal.

---

## 8. Pruebas de contrato

En el backend Go se deben crear pruebas con `httptest` que simulen la tienda principal y validen:

- Parseo de los recursos de catálogo, variantes, inventario y provincias.
- Idempotencia: mismo `external_order_id` no duplica stock.
- Cancelación: restaura stock.
- Errores `422`, `429`, `500` y timeouts.
- Paginación por cursor y `updated_since`.

Los fixtures deben basarse en los JSON de este documento. Si la tienda principal cambia, se actualizan los fixtures y las pruebas fallan primero.

---

## 9. Mapeo de campos hacia DynamoDB

| Origen | DynamoDB |
|---|---|
| `product.id` | `PK=PRODUCT#<id>` |
| `product.slug` | `GSI2: SLUG#<slug>` |
| `variant.sku` | `GSI1: SKU#<sku>` |
| `inventory.stock_available` | `variant.stockAvailable` |
| `province.shipping_price` | JSON estático de ubigeo |
| `order.external_order_id` | `PK=ORDER#<ulid>` (mismo ULID) |
| `order.items[]` | `SK=ITEM#<variantId>` |

---

## 10. Checklist antes de codificar el cliente

- [x] Token creado con las 3 abilities.
- [x] `brand_id` de Afrodita confirmado (`brand_id = 6`).
- [ ] Endpoints A y B implementados y desplegados en la tienda principal.
- [ ] Fixtures de respuesta guardados en `backend/internal/mainstore/testdata/`.
- [ ] Rate limits y `Retry-After` documentados.
- [ ] Pruebas de contrato verdes.
