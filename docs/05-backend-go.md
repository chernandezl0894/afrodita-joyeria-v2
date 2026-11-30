# 05 — Backend en Go

## 1. Estructura

```
backend/
├── cmd/
│   ├── api/main.go          # Lambda HTTP (API Gateway)
│   ├── sync/main.go         # Lambda programado
│   ├── confirm/main.go      # Lambda consumidor SQS
│   └── seed/main.go         # seed local (DynamoDB Local)
├── internal/
│   ├── catalog/             # productos, variantes, categorías, marcas
│   ├── inventory/           # stock, validación, reconciliación
│   ├── orders/              # creación, estados, idempotencia
│   ├── payments/            # Culqi (charge, refund, webhook)
│   ├── mainstore/           # cliente de la tienda principal
│   ├── dynamo/              # repositorios
│   └── platform/            # config, logging, middleware, errores
├── testdata/                # fixtures de contrato
├── go.mod
├── go.sum
├── .golangci.yml
└── Makefile
```

Regla de dependencias:

```
handler → service → repository (interfaz)
                 ↘ mainstore / payments (interfaces)
```

Nada de lógica de negocio en handlers. Nada de AWS SDK en servicios: se inyectan interfaces.

---

## 2. Estándares de código

- `gofmt` y `goimports` obligatorios.
- `go vet` y `golangci-lint` sin advertencias.
- Errores envueltos con `%w` y mensajes en inglés.
- `context.Context` como primer parámetro en funciones de I/O.
- Logs con `log/slog` en JSON; nunca `fmt.Println`.
- Nombres descriptivos: `isVariantAvailable`, no `ok`.
- Sin variables globales mutables.
- Sin `panic` en rutas de negocio; solo en arranque.
- Dinero en `int64` (céntimos). Nunca `float64`.
- Fechas en `time.Time` UTC; formato ISO 8601 al serializar.

### 2.1 `.golangci.yml` (base)

```yaml
run:
  timeout: 5m
linters:
  enable:
    - errcheck
    - govet
    - staticcheck
    - revive
    - ineffassign
    - unused
    - misspell
    - goimports
    - gosec
    - bodyclose
    - contextcheck
    - errorlint
issues:
  exclude-use-default: false
```

---

## 3. Configuración

```go
type Config struct {
    Env              string
    CatalogTable     string
    OrdersTable      string
    SyncTable        string
    MainStoreBaseURL string
    MainStoreToken   string
    CulqiBaseURL     string
    CulqiSecretKey   string
    ConfirmQueueURL  string
    SiteURL          string
    Currency         string
}
```

- En local: `.env` cargado con `github.com/joho/godotenv` **solo si** `APP_ENV=local`.
- En Lambda: variables de entorno; los secretos se leen de SSM al arrancar y se cachean.
- Validar configuración al inicio; fallar rápido si falta algo.

```go
func Load(ctx context.Context) (Config, error) {
    cfg := Config{
        Env:          mustEnv("APP_ENV"),
        CatalogTable: mustEnv("DYNAMODB_TABLE_CATALOG"),
        // ...
    }
    if cfg.CulqiSecretKey == "" {
        return Config{}, errors.New("missing Culqi secret")
    }
    return cfg, nil
}
```

---

## 4. Capa HTTP

- Router `chi`.
- Middleware: request ID, logger, recoverer, CORS, timeout.
- Respuestas JSON con envelope consistente:

```json
{ "data": ..., "meta": ... }
```

```json
{ "error": { "code": "stock_insufficient", "message": "No hay stock suficiente", "details": {} } }
```

- Códigos: `400` validación, `401` auth, `403` permisos, `404` no encontrado, `409` conflicto, `422` regla de negocio, `429` rate limit, `500` inesperado.

### 4.1 `cmd/api/main.go`

```go
package main

import (
    "context"
    "log/slog"
    "net/http"
    "os"

    "github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
    "github.com/aws/aws-lambda-go/lambda"
    "github.com/go-chi/chi/v5"
)

func main() {
    r := chi.NewRouter()
    r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        _, _ = w.Write([]byte(`{"status":"ok"}`))
    })

    if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
        lambda.Start(httpadapter.New(r).ProxyWithContext)
        return
    }

    slog.Info("local server", "addr", ":8080")
    if err := http.ListenAndServe(":8080", r); err != nil {
        slog.Error("server stopped", "error", err)
    }
}
```

### 4.2 Handler de ejemplo

```go
type ProductHandler struct {
    catalog catalog.Service
}

func (h *ProductHandler) Show(w http.ResponseWriter, r *http.Request) {
    slug := chi.URLParam(r, "slug")
    product, err := h.catalog.GetBySlug(r.Context(), slug)
    if errors.Is(err, catalog.ErrNotFound) {
        respondError(w, http.StatusNotFound, "product_not_found", "Producto no encontrado")
        return
    }
    if err != nil {
        respondError(w, http.StatusInternalServerError, "internal_error", "Error interno")
        return
    }
    respondJSON(w, http.StatusOK, map[string]any{"data": product})
}
```

---

## 5. Módulos de dominio

### 5.1 `catalog`

- `GetBySlug(ctx, slug) (Product, error)`
- `ListPublished(ctx, filter) (Page[Product], error)`
- `ListByCategory(ctx, categoryID, filter) (Page[Product], error)`
- `UpsertProduct(ctx, product) error`
- `UpsertVariant(ctx, variant) error`
- `DeleteProduct(ctx, id, deletedAt) error`

### 5.2 `inventory`

- `GetAvailability(ctx, variantIDs) ([]Availability, error)` → llama a la tienda principal y/o cache.
- `ApplyStockSnapshot(ctx, variantID, stock) error`
- `Reconcile(ctx) error`

### 5.3 `orders`

- `Prepare(ctx, input) (Preparation, error)`
- `Reserve(ctx, input) (Order, error)`
- `ConfirmPayment(ctx, orderID) error`
- `Cancel(ctx, orderID, reason) error`
- `GetByPublicToken(ctx, token) (Order, error)`
- `MarkSynced(ctx, orderID, remote) error`

### 5.4 `payments`

- `Charge(ctx, request) (ChargeResult, error)`
- `Refund(ctx, chargeID, amount) error`
- `VerifyWebhook(r *http.Request) error`

### 5.5 `mainstore`

- `FetchResource(ctx, resource, updatedSince, cursor) (Page, error)`
- `GetInventoryBatch(ctx, variantIDs) ([]Inventory, error)`
- `CreateOrder(ctx, payload) (RemoteOrder, error)`
- `ConfirmPayment(ctx, externalOrderID, reference) (RemoteOrder, error)`
- `CancelOrder(ctx, externalOrderID, note, refund) (RemoteOrder, error)`

Todas las llamadas con timeout, `Retry-After`, backoff y `trace_id`.

---

## 6. Repositorios DynamoDB

Interfaces en el dominio, implementación en `internal/dynamo`.

```go
type CatalogRepository interface {
    GetProduct(ctx context.Context, id int64) (catalog.Product, error)
    GetProductBySlug(ctx context.Context, slug string) (catalog.Product, error)
    ListProductsByStatus(ctx context.Context, status string, limit int32, cursor map[string]types.AttributeValue) ([]catalog.Product, map[string]types.AttributeValue, error)
    UpsertProduct(ctx context.Context, p catalog.Product) error
    UpsertVariant(ctx context.Context, v catalog.Variant) error
    UpdateStock(ctx context.Context, productID, variantID int64, stock int) error
}
```

### 6.1 Actualización condicional

```go
func (r *VariantRepository) UpdateStock(ctx context.Context, productID, variantID int64, onHand int) error {
    now := time.Now().UTC().Format(time.RFC3339)
    _, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
        TableName: aws.String(r.table),
        Key: map[string]types.AttributeValue{
            "PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("PRODUCT#%d", productID)},
            "SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("VARIANT#%d", variantID)},
        },
        ConditionExpression: aws.String("attribute_exists(PK)"),
        UpdateExpression:    aws.String("SET stockOnHand = :h, stockAvailable = :a, stockUpdatedAt = :t, version = version + :one"),
        ExpressionAttributeValues: map[string]types.AttributeValue{
            ":h":   &types.AttributeValueMemberN{Value: strconv.Itoa(onHand)},
            ":a":   &types.AttributeValueMemberN{Value: strconv.Itoa(onHand)},
            ":t":   &types.AttributeValueMemberS{Value: now},
            ":one": &types.AttributeValueMemberN{Value: "1"},
        },
    })
    return err
}
```

### 6.2 Transacción de orden

Usar `TransactWriteItems` con condición `attribute_not_exists(PK)` en la orden y en la idempotencia. Si falla por condición, consultar la orden existente y devolverla.

---

## 7. Cliente de la tienda principal

```go
type Client struct {
    baseURL string
    token   string
    http    *http.Client
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
    // 1. Construir request con context.
    // 2. Header Authorization: Bearer <token>.
    // 3. Timeout de 10s.
    // 4. Si 429: leer Retry-After y devolver ErrRateLimited.
    // 5. Si 5xx: devolver ErrUnavailable.
    // 6. Decodificar JSON.
}
```

Reglas:

- No reintentar dentro del request HTTP del usuario; encolar en SQS.
- Propagar `X-Request-ID` para trazabilidad.
- Los errores de negocio (`422`) no se reintentan.
- Los errores de infraestructura (`5xx`, timeout) sí.

---

## 8. Culqi

- La tarjeta se tokeniza en el frontend con la **public key**.
- El backend recibe `source_id` (token) y cobra con la **secret key**.
- Nunca loggear el token completo ni datos de tarjeta.
- Idempotencia: usar el ULID de la orden como referencia; antes de reintentar, verificar el estado local.
- Webhook: validar firma/secreto según la documentación vigente de Culqi.

```go
type ChargeRequest struct {
    Amount      int64             `json:"amount"`
    Currency    string            `json:"currency"`
    Email       string            `json:"email"`
    SourceID    string            `json:"source_id"`
    Description string            `json:"description"`
    Metadata    map[string]string `json:"metadata,omitempty"`
}

type ChargeResult struct {
    ID          string `json:"id"`
    Outcome     string `json:"outcome"`
    Reference   string `json:"reference_code"`
}
```

Endpoint: `POST https://api.culqi.com/v2/charges` con `Authorization: Bearer <secret>`.

---

## 9. SQS y confirmación

### 9.1 Productor

Después de un cobro exitoso, publicar un mensaje:

```json
{
  "type": "order.paid",
  "orderId": "01J8Z...",
  "externalOrderId": "01J8Z...",
  "attempt": 1,
  "traceId": "..."
}
```

### 9.2 Consumidor

```go
func handler(ctx context.Context, event events.SQSEvent) (events.SQSEventResponse, error) {
    var failures []events.SQSBatchItemFailure
    for _, record := range event.Records {
        if err := svc.Handle(ctx, record.Body); err != nil {
            failures = append(failures, events.SQSBatchItemFailure{ItemIdentifier: record.MessageId})
        }
    }
    return events.SQSEventResponse{BatchItemFailures: failures}, nil
}
```

- Activar `ReportBatchItemFailures`.
- `maxReceiveCount = 5`; luego DLQ.
- Alarma si DLQ > 0.

---

## 10. Sync

Pseudocódigo:

```text
for each resource in [brands, categories, subcategories, products, variants, images, tags, inventory, provinces, districts]:
    state = repo.GetState(resource)
    loop:
        page = mainstore.Fetch(resource, updatedSince=state.watermark, cursor=state.cursor)
        repo.BatchUpsert(page.items)
        state.cursor = page.nextCursor
        if !page.hasMore: break
    state.watermark = page.syncedAt
    repo.SaveState(state)
    repo.SaveRun(...)
```

- Concurrencia reservada 1 en la Lambda de sync.
- Reconciliación diaria: sync completo (sin `updated_since`) para detectar borrados.
- Si una página falla, no avanzar el watermark; reintentar en la siguiente ejecución.
- Guardar `lastError` y exponerlo en el admin.

---

## 11. Tests

### 11.1 Unitarios

- Servicios con repositorios fake.
- Casos de éxito, validación, errores de negocio y errores de infraestructura.
- Tabla de casos (`t.Run`).

### 11.2 Integración

- DynamoDB Local con Docker.
- `t.Setenv` para configuración.
- Crear tablas con el mismo CDK/script que producción.
- Limpiar entre tests.

### 11.3 Contrato

- `httptest.Server` que simula `ec-shop.store`.
- Fixtures en `testdata/`.
- Verificar idempotencia, cancelación, stock, 429 y 5xx.

### 11.4 Ejemplo

```go
func TestReserve_WhenStockIsInsufficient_ReturnsError(t *testing.T) {
    repo := &fakeCatalogRepo{variant: catalog.Variant{StockAvailable: 0}}
    svc := orders.NewService(repo, &fakeMainStore{}, &fakeQueue{})

    _, err := svc.Reserve(context.Background(), orders.ReserveInput{
        VariantID: 1, Quantity: 1,
    })

    if !errors.Is(err, orders.ErrStockInsufficient) {
        t.Fatalf("expected ErrStockInsufficient, got %v", err)
    }
}
```

### 11.5 Comandos

```bash
cd backend
gofmt -w .
go vet ./...
golangci-lint run
go test ./... -race -cover
go test ./internal/orders/... -run TestReserve -v
```

---

## 12. Definición de terminado (backend)

- [ ] Linter y formatter sin cambios pendientes.
- [ ] Tests unitarios e integración verdes.
- [ ] Cobertura ≥ 80% en `internal/` (excepto `platform`).
- [ ] Manejo de errores consistente.
- [ ] Logs estructurados con `request_id` y `trace_id`.
- [ ] Sin secretos en código.
- [ ] Contratos de la tienda principal cubiertos por tests.
- [ ] Documentación de endpoints actualizada.
