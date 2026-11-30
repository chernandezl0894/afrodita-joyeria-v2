# 04 — Modelo de datos en DynamoDB

> **Nota de implementación (Hito C):** las tablas se crearon con claves `pk`/`sk`. Para evitar GSIs en esta etapa se usa el **patrón de items puntero** en la tabla base:
> - Producto: `pk=PRODUCT#<id>`, `sk=META` (variantes en `sk=VARIANT#<id>`, imágenes en `sk=IMAGE#<id>`).
> - Slug: `pk=SLUG#<slug>`, `sk=META` con `productId`.
> - Listados: `pk=PRODUCTS#<status>`, `pk=CATEGORY#<id>`, `pk=SUBCATEGORY#<id>`, `pk=BRAND#<id>` con `sk=PRODUCT#<createdAt>#<id>`.
> - Marcas/categorías/subcategorías: entidad en `pk=BRAND#<id>` y listado en `pk=BRANDS` / `pk=CATEGORIES`.
> - Variante por ID: `pk=VARIANT#<id>`, `sk=META` con `productId` (para aplicar inventario).
> - Sync: `pk=SYNC#<resource>`, `sk=STATE` y `pk=SYNCRUN#<ulid>`, `sk=META` (TTL 30 días).
>
> Los GSIs de este documento quedan como alternativa si el catálogo crece.

## 1. Principios

1. **Modelar por patrón de acceso**, no por entidad.
2. **Una tabla por dominio** para claridad: `catalog`, `orders`, `sync`.
3. **On-demand** (PAY_PER_REQUEST): sin capacidad provisionada.
4. **Idempotencia** con claves explícitas y escrituras condicionales.
5. **Nada de scans** en rutas de usuario; solo en admin o reconciliación.
6. **Fechas ISO 8601 UTC** y **dinero en céntimos** (enteros).

---

## 2. Tabla `catalog`

### 2.1 Claves

| PK | SK | Contenido |
|---|---|---|
| `PRODUCT#<id>` | `META` | Producto |
| `PRODUCT#<id>` | `VARIANT#<variantId>` | Variante + stock cacheado |
| `PRODUCT#<id>` | `IMAGE#<imageId>` | Imagen |
| `BRAND#<id>` | `META` | Marca |
| `CATEGORY#<id>` | `META` | Categoría |
| `SUBCATEGORY#<id>` | `META` | Subcategoría |
| `TAG#<id>` | `META` | Tag |
| `SLUG#<slug>` | `META` | Puntero al producto (`productId`) |

### 2.2 GSI1 (listados y búsquedas)

| `gsi1pk` | `gsi1sk` | Uso |
|---|---|---|
| `STATUS#<status>` | `PRODUCT#<createdAt>#<id>` | Listar por estado, ordenado por creación |
| `CATEGORY#<id>` | `PRODUCT#<createdAt>#<id>` | Listar por categoría |
| `SUBCATEGORY#<id>` | `PRODUCT#<createdAt>#<id>` | Listar por subcategoría |
| `BRAND#<id>` | `PRODUCT#<createdAt>#<id>` | Listar por marca |
| `SKU#<sku>` | `VARIANT#<variantId>` | Buscar variante por SKU |

### 2.3 GSI2 (lookups puntuales)

| `gsi2pk` | `gsi2sk` | Uso |
|---|---|---|
| `SLUG#<slug>` | `PRODUCT#<id>` | Detalle por slug |
| `VARIANT#<variantId>` | `PRODUCT#<id>` | Resolver variante por ID |

> Alternativa: usar el item puntero `SLUG#<slug>` en la tabla base y evitar GSI2 para slugs. Se documenta GSI2 para simplificar consultas; el equipo puede elegir una u otra. **Decisión final en Fase 2.**

### 2.4 Item de producto

```json
{
  "PK": "PRODUCT#1000",
  "SK": "META",
  "entity": "PRODUCT",
  "id": 1000,
  "name": "Anillo Aurora",
  "slug": "anillo-aurora",
  "description": "Anillo de oro 18k...",
  "status": "published",
  "brandId": 1,
  "categoryId": 10,
  "subcategoryId": 100,
  "seoTitle": "Anillo Aurora de oro 18k | Afrodita",
  "seoDescription": "Anillo Aurora en oro 18k...",
  "image": "https://ec-shop.store/storage/...",
  "imageSizes": { "original": "...", "thumb": "..." },
  "youtubeVideoId": null,
  "tags": [{ "id": 1, "name": "Oro", "slug": "oro" }],
  "createdAt": "2026-11-20T10:00:00Z",
  "updatedAt": "2026-11-24T18:00:00Z",
  "deletedAt": null,
  "version": 3,
  "gsi1pk": "STATUS#published",
  "gsi1sk": "PRODUCT#2026-11-20T10:00:00Z#1000",
  "gsi2pk": "SLUG#anillo-aurora",
  "gsi2sk": "PRODUCT#1000"
}
```

### 2.5 Item de variante

```json
{
  "PK": "PRODUCT#1000",
  "SK": "VARIANT#2000",
  "entity": "VARIANT",
  "id": 2000,
  "productId": 1000,
  "sku": "AFR-001-ORO",
  "code": "AFR001",
  "price": 24900,
  "salePrice": 19900,
  "color": "Dorado",
  "hex": "#D4AF37",
  "size": "Talla 7",
  "image": "https://ec-shop.store/storage/...",
  "imageSizes": { "original": "...", "thumb": "..." },
  "includeInMerchant": true,
  "gtin": null,
  "mpn": "AFR001",
  "googleProductCategory": "Apparel & Accessories > Jewelry",
  "salePriceStartsAt": null,
  "salePriceEndsAt": null,
  "stockOnHand": 5,
  "stockAvailable": 5,
  "stockUpdatedAt": "2026-11-25T10:00:00Z",
  "createdAt": "2026-11-20T10:00:00Z",
  "updatedAt": "2026-11-25T10:00:00Z",
  "deletedAt": null,
  "version": 7,
  "gsi1pk": "SKU#AFR-001-ORO",
  "gsi1sk": "VARIANT#2000",
  "gsi2pk": "VARIANT#2000",
  "gsi2sk": "PRODUCT#1000"
}
```

### 2.6 Patrones de acceso

| # | Patrón | Operación |
|---|---|---|
| 1 | Listar productos publicados | Query GSI1 `gsi1pk=STATUS#published`, orden descendente |
| 2 | Listar por categoría | Query GSI1 `gsi1pk=CATEGORY#<id>` |
| 3 | Listar por subcategoría | Query GSI1 `gsi1pk=SUBCATEGORY#<id>` |
| 4 | Listar por marca | Query GSI1 `gsi1pk=BRAND#<id>` |
| 5 | Detalle por slug | GetItem `SLUG#<slug>` o Query GSI2 `SLUG#<slug>` |
| 6 | Detalle por ID | Query `PK=PRODUCT#<id>` |
| 7 | Variante por SKU | Query GSI1 `gsi1pk=SKU#<sku>` |
| 8 | Variante por ID | Query GSI2 `gsi2pk=VARIANT#<id>` |
| 9 | Actualizar stock | UpdateItem en la variante (resolver `productId` por GSI2) |
| 10 | Listar marcas/categorías/tags | Query por prefijo de PK |
| 11 | Admin: inventario | Query por producto o Scan filtrado (catálogo pequeño) |

---

## 3. Tabla `orders`

### 3.1 Claves

| PK | SK | Contenido |
|---|---|---|
| `ORDER#<ulid>` | `META` | Orden |
| `ORDER#<ulid>` | `ITEM#<variantId>` | Ítem de la orden |
| `IDEMPOTENCY#<key>` | `META` | Registro de idempotencia (TTL 30 días) |
| `PUBLIC_TOKEN#<token>` | `META` | Puntero a la orden para la página de gracias |

### 3.2 GSIs

| GSI | `gsi1pk` / `gsi1sk` | Uso |
|---|---|---|
| GSI1 | `STATUS#<status>` / `PLACED#<placedAt>#<ulid>` | Admin por estado |
| GSI2 | `EMAIL#<email>` / `PLACED#<placedAt>#<ulid>` | Búsqueda por email |

### 3.3 Item de orden

```json
{
  "PK": "ORDER#01J8Z3K4M5N6P7Q8R9S0T1U2V3",
  "SK": "META",
  "entity": "ORDER",
  "id": "01J8Z3K4M5N6P7Q8R9S0T1U2V3",
  "status": "paid",
  "paymentStatus": "paid",
  "currency": "PEN",
  "subtotal": 24900,
  "shippingTotal": 1500,
  "discountTotal": 0,
  "grandTotal": 26400,
  "customer": {
    "name": "Ana Pérez",
    "email": "cliente@example.com",
    "phone": "987654321",
    "docType": "dni",
    "docNumber": "12345678"
  },
  "shipping": {
    "countryId": 1,
    "departmentId": 15,
    "provinceId": 1501,
    "districtId": 150101,
    "addressLine": "Av. Siempre Viva 123",
    "reference": "Frente al parque",
    "method": "delivery"
  },
  "culqiChargeId": "chr_test_123",
  "culqiOutcome": "venta_exitosa",
  "mainStoreOrderId": 98765,
  "mainStoreOrderNumber": "uuid-...",
  "mainStoreSyncedAt": "2026-11-25T10:06:00Z",
  "publicToken": "9f3c...",
  "placedAt": "2026-11-25T10:05:00Z",
  "updatedAt": "2026-11-25T10:06:00Z",
  "version": 4,
  "gsi1pk": "STATUS#paid",
  "gsi1sk": "PLACED#2026-11-25T10:05:00Z#01J8Z3K4M5N6P7Q8R9S0T1U2V3",
  "gsi2pk": "EMAIL#cliente@example.com",
  "gsi2sk": "PLACED#2026-11-25T10:05:00Z#01J8Z3K4M5N6P7Q8R9S0T1U2V3"
}
```

### 3.4 Item de ítem

```json
{
  "PK": "ORDER#01J8Z3K4M5N6P7Q8R9S0T1U2V3",
  "SK": "ITEM#2000",
  "entity": "ORDER_ITEM",
  "variantId": 2000,
  "productId": 1000,
  "sku": "AFR-001-ORO",
  "name": "Anillo Aurora",
  "quantity": 1,
  "unitPrice": 24900,
  "lineTotal": 24900
}
```

### 3.5 Idempotencia

```json
{
  "PK": "IDEMPOTENCY#checkout:9f3c...",
  "SK": "META",
  "orderId": "01J8Z3K4M5N6P7Q8R9S0T1U2V3",
  "createdAt": "2026-11-25T10:05:00Z",
  "ttl": 1735689600
}
```

Regla: `PutItem` con `ConditionExpression: attribute_not_exists(PK)`. Si falla, se devuelve la orden existente.

### 3.6 Máquina de estados

```
pending_payment
   │
   ├─ reserva OK ──▶ reserved
   │                   │
   │                   ├─ cobro OK ──▶ paid ──▶ synced
   │                   │                  │
   │                   │                  └─▶ sync_failed (reintento)
   │                   │
   │                   └─ cobro falla ──▶ payment_failed ──▶ cancelled
   │
   └─ abandono ──▶ cancelled (job de limpieza)
```

Estados permitidos y transiciones se validan en el servicio, no solo en DynamoDB. Se usa `version` para concurrencia optimista.

---

## 4. Tabla `sync`

### 4.1 Claves

| PK | SK | Contenido |
|---|---|---|
| `SYNC#<resource>` | `STATE` | Cursor, watermark, último éxito, error |
| `SYNCRUN#<ulid>` | `META` | Historial de ejecuciones (TTL 30 días) |
| `SYNC#lock` | `LOCK` | Lock opcional (TTL 10 min) |

### 4.2 Estado

```json
{
  "PK": "SYNC#inventory",
  "SK": "STATE",
  "resource": "inventory",
  "cursor": null,
  "watermark": "2026-11-25T09:45:00Z",
  "lastRunAt": "2026-11-25T10:00:00Z",
  "lastSuccessAt": "2026-11-25T10:00:12Z",
  "lastError": null,
  "status": "success",
  "itemsProcessed": 42
}
```

### 4.3 Registro de ejecución

```json
{
  "PK": "SYNCRUN#01J8Z...",
  "SK": "META",
  "resource": "inventory",
  "startedAt": "2026-11-25T10:00:00Z",
  "finishedAt": "2026-11-25T10:00:12Z",
  "status": "success",
  "pages": 1,
  "items": 42,
  "error": null,
  "ttl": 1735689600
}
```

---

## 5. Escrituras condicionales y concurrencia

### 5.1 Upsert de catálogo

Para evitar que una respuesta vieja sobrescriba una nueva:

```text
UpdateItem
  Key: { PK: "PRODUCT#1000", SK: "META" }
  ConditionExpression: attribute_not_exists(updatedAt) OR updatedAt <= :incoming
  UpdateExpression: SET ...
```

En Go, `expression.ConditionBuilder` o `attribute_not_exists`. Si la condición falla, se ignora el registro (ya hay uno más nuevo).

### 5.2 Actualización de stock

```text
UpdateItem
  Key: { PK: "PRODUCT#1000", SK: "VARIANT#2000" }
  ConditionExpression: attribute_exists(PK)
  UpdateExpression: SET stockOnHand = :h, stockAvailable = :a, stockUpdatedAt = :t, version = version + :one
```

### 5.3 Transacción de orden

`TransactWriteItems` con:

1. `Put` de la orden (condición: no existe).
2. `Put` de los ítems.
3. `Put` del registro de idempotencia (condición: no existe).
4. `Put` del outbox (o `Put` en la tabla de órdenes con `PK=OUTBOX#...`).

Máximo 100 ítems por transacción; una orden normal tiene pocos.

---

## 6. TTL

| Item | TTL | Motivo |
|---|---|---|
| `IDEMPOTENCY#` | 30 días | Evitar crecimiento infinito |
| `SYNCRUN#` | 30 días | Historial reciente para admin |
| `PUBLIC_TOKEN#` | 90 días | Consulta de orden |
| `SYNC#lock` | 10 min | Evitar locks huérfanos |

DynamoDB elimina los items vencidos en segundo plano; no se garantiza exactitud al segundo.

---

## 7. Capacidad, backups y costo

| Tema | Decisión |
|---|---|
| Modo | On-demand |
| PITR | Activado en prod; desactivado en dev |
| Backups | PITR 35 días en prod |
| Cifrado | AWS managed (default) |
| Streams | Desactivados al inicio; evaluar si se necesita proyección |
| Eliminación | `Retain` en prod; `Destroy` en dev |

Costo estimado con 0 tráfico: < $1/mes por tabla (almacenamiento y pocas operaciones).

---

## 8. Datos de prueba y seed

- `backend/cmd/seed` inserta un catálogo mínimo (2 categorías, 5 productos, 10 variantes) en DynamoDB Local.
- Los fixtures deben ser deterministas y no depender de la tienda principal.
- En `dev`, se puede correr el sync real para traer el catálogo de Afrodita.
- Nunca ejecutar seed contra `prod`.

---

## 9. Checklist de modelado

- [ ] Todos los patrones de acceso están listados con su operación.
- [ ] No hay scans en rutas públicas.
- [ ] Las escrituras de sync son condicionales por `updatedAt`.
- [ ] La orden se crea en una transacción con idempotencia.
- [ ] Los estados están validados en el servicio.
- [ ] TTL definido para idempotencia, sync runs y tokens.
- [ ] PITR y `Retain` configurados en prod.
- [ ] Pruebas de integración contra DynamoDB Local.
