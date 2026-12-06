# 02 — Arquitectura

> Estado: producción activa en `afrodita-joyeria.com`. Última actualización: 2026-12-06.

## 1. Principios

1. **La tienda principal es la fuente de verdad.** Afrodita lee catálogo/stock y le envía ventas;
   nunca escribe stock directamente.
2. **Frugal por diseño.** Sin VPC, sin NAT, sin servidores en reposo. Presupuesto con alertas.
3. **Simple primero.** Una API Lambda, sync Lambda, worker de pagos, tres tablas DynamoDB y una cola.
4. **IaC y tests.** Todo recurso se define en CDK y todo cambio sensible tiene test.
5. **Seguridad por defecto.** Secretos en SSM, JWT para admin, webhooks firmados, mínimo privilegio.
6. **SEO como requisito.** SSR, metadatos, JSON-LD, sitemap y rendimiento.

## 2. Diagrama

```text
Navegador
  ├── CloudFront ──► S3 (/_app/*, favicons, logo, OG)
  │        └──────► Lambda Web (SvelteKit SSR)
  │                       └──► API Gateway HTTP API ──► Lambda API (Go)
  │                                                      ├── DynamoDB: catalog / orders / sync
  │                                                      ├── SSM: secretos
  │                                                      ├── Culqi: cobro
  │                                                      └── EC Shop: reserva/confirmación
  └── imágenes desde ec-shop.store (cacheadas en CloudFront)

EventBridge (15 min) ──► Lambda Sync ──► EC Shop
API ──► SQS ──► Lambda Worker ──► EC Shop
                    └── fallo ──► DLQ + alarma
Admin ──► Cognito (JWT) ──► API Gateway ──► Lambda API
```

## 3. Componentes

| Componente | Servicio | Responsabilidad |
|---|---|---|
| CDN | CloudFront | HTML, assets, imágenes, TLS y headers |
| Storefront | Lambda Web (Node 22 + Lambda Web Adapter) | SSR de SvelteKit |
| API | API Gateway HTTP API + Lambda Go | catálogo, checkout, admin, webhooks |
| Sync | Lambda Go + EventBridge | pull incremental de catálogo/stock |
| Worker | Lambda Go + SQS | confirmar pago/cancelar en EC Shop |
| Datos | DynamoDB on-demand | `catalog`, `orders`, `sync` |
| Cola | SQS + DLQ | eventos de pago y reintentos |
| Auth | Cognito User Pool | login admin y grupo `admin` |
| Secretos | SSM Parameter Store | Culqi, token de tienda, webhook |
| Observabilidad | CloudWatch | logs JSON, alarmas, dashboards, access logs |
| Analytics | Fathom hosted | pageviews y eventos de ecommerce |
| Pagos | Culqi | tokenización, cargo y 3DS |
| DNS/TLS | Namecheap + ACM | dominio y certificado |

## 4. Flujos

### 4.1 Lectura de catálogo

```text
Browser → CloudFront → Lambda SSR → API Gateway → Lambda API → DynamoDB
```

CloudFront cachea HTML 60 s y assets de forma agresiva. Las imágenes salen de `ec-shop.store` y se
cachean en CloudFront.

### 4.2 Sync (pull)

```text
EventBridge (15 min) → Lambda Sync → GET /api/v1/sync/*?updated_since=...
  → BatchWriteItem en DynamoDB → guardar watermark y run
```

Concurrencia reservada 1 para evitar solapamientos. Reconciliación completa diaria para detectar
borrados. Alarma `sync-stale` si no hay éxito en 30 min.

### 4.3 Checkout (saga)

```text
1. POST /v1/checkout/prepare
   → inventario real + validación de stock/envío/totales
2. POST /api/v1/orders (EC Shop, unpaid)
   → reserva atómica de stock
3. Culqi charge (idempotencia por orden)
4a. Éxito → orden paid → SQS → worker → EC Shop paid → orden synced
4b. Fallo → cancelar reserva → orden payment_failed
4c. 3DS → orden reserved → reintento con authentication_3DS
```

### 4.4 Confirmación asíncrona

```text
API → SQS → Lambda Worker → EC Shop
                 ├── éxito → orden synced
                 └── fallo → reintento (máx. 5) → DLQ + alarma
```

La Lambda de cleanup reintenta `sync_failed` cada hora; el admin permite reintento manual.

### 4.5 Admin

```text
Admin → Cognito (OIDC + PKCE) → JWT → API Gateway JWT Authorizer → Lambda API
```

Lectura de dashboard, inventario, órdenes y sync; escritura limitada a reintentar `sync_failed`.

## 5. Decisiones (ADRs resumidos)

| ADR | Decisión | Motivo |
|---|---|---|
| 001 | Serverless AWS en lugar de VPS | sin mantenimiento, escala automática, costo por uso |
| 002 | DynamoDB on-demand | sin capacidad provisionada, modelo por acceso |
| 003 | Sync pull + saga de reserva | evitar sobreventa sin escribir stock directo |
| 004 | SSR con SvelteKit | SEO y experiencia, no sitio estático |
| 005 | Checkout invitado; Cognito solo admin | menos fricción y superficie de ataque |
| 006 | Fathom hosted | analytics cookieless sin infraestructura propia |
| 007 | CDK en Go + GitHub Actions OIDC | IaC tipada y sin claves estáticas |
| 008 | SQS + DLQ para pagos | desacoplar el cobro de la confirmación |
| 009 | Imágenes vía CloudFront desde EC Shop | no duplicar almacenamiento |
| 010 | Monorepo | frontend, backend e infra versionados juntos |

## 6. Seguridad

- Secretos en SSM; `SESSION_SECRET` en GitHub Actions Secrets, sin fallback en código.
- Admin con Cognito, JWT Authorizer y grupo `admin`; sesión httpOnly firmada.
- Webhook de reembolsos con HMAC-SHA256, timestamp y comparación en tiempo constante.
- CORS restringido a los dominios reales.
- Headers en CloudFront: HSTS, `nosniff`, `DENY` y `strict-origin-when-cross-origin`.
- Rate limit del HTTP API: 50 req/s, burst 100.
- IAM: rol de deploy acotado; rol admin solo break-glass.
- WAF opt-in (`WAF_ENABLED=true`) por costo fijo; access logs y alarmas cubren el día a día.

## 7. Costos

| Concepto | Estimado |
|---|---|
| AWS sin tráfico | $0.50–2.50/mes |
| Fathom | ~$15/mes (aparte, común a cualquier arquitectura) |
| VPS anterior (Hostinger) | ~€19/mes con backups/monitoreo |

Presupuesto AWS con alertas al 50/80/100 % de $5/mes. El ahorro de infraestructura es ~90 %; Fathom
consume la mayor parte del ahorro si se suma. Ver `README.md` para la narrativa STAR.

## 8. URLs

| Recurso | Valor |
|---|---|
| Tienda | `https://afrodita-joyeria.com` |
| Preview | `https://de8870zdv2cu4.cloudfront.net` |
| API | `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com` |
| Admin | `/admin` |
| Tienda fuente | `https://ec-shop.store` |
| Brand Afrodita | `brand_id = 6` |
| Stack Web | `AfroditaDevWeb` |
