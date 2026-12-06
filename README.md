# Afrodita Joyería v2

**Tienda:** [afrodita-joyeria.com](https://afrodita-joyeria.com/) · **Preview:** [de8870zdv2cu4.cloudfront.net](https://de8870zdv2cu4.cloudfront.net)

Tienda de joyería fina en Perú. Este repositorio contiene el storefront, la API y la infraestructura
serverless que reemplazan la tienda sobre VPS, manteniendo la sincronización con `ec-shop.store`.

> **Estado:** producción activa. Catálogo, storefront SSR, carrito, checkout con Culqi live + 3DS,
> reembolsos EC Shop, admin, Libro de Reclamaciones, Fathom `PEN`, Search Console, hardening y
> observabilidad. Pendiente: correos propios con SES y reseñas de producto.

## Stack

| Capa | Tecnología |
|---|---|
| Storefront | SvelteKit 3, Svelte 5, TypeScript, Tailwind 4, Vite |
| API | Go, `chi`, AWS SDK v2, Lambda `provided.al2023` ARM64 |
| Datos | DynamoDB on-demand (`catalog`, `orders`, `sync`) |
| Auth | Cognito User Pool + JWT Authorizer |
| Mensajería | SQS + DLQ |
| Pagos | Culqi (Custom Checkout + 3DS) |
| Infraestructura | AWS CDK en Go |
| CI/CD | GitHub Actions + OIDC |
| Analytics | Fathom (cookieless, `PEN`) |

## Arquitectura

```text
Navegador
  ├── CloudFront ──► S3 (/_app/*, favicons, logo, OG)
  │        └──────► Lambda Web (SvelteKit SSR)
  │                       └──► API Gateway ──► Lambda API (Go)
  │                                             ├── DynamoDB
  │                                             ├── SSM (secretos)
  │                                             ├── Culqi
  │                                             └── EC Shop
  └── imágenes desde ec-shop.store (cacheadas en CloudFront)

EventBridge (15 min) ──► Lambda Sync ──► EC Shop
API ──► SQS ──► Lambda Worker ──► EC Shop
                    └── fallo ──► DLQ + alarma
```

- El **sync** corre cada 15 min y reconcilia catálogo/stock.
- El **checkout** reserva stock, cobra con Culqi y confirma con un worker idempotente.
- El **admin** valida JWT + grupo `admin`; es de solo lectura salvo el reintento de `sync_failed`.
- Los **assets** se sirven desde S3 + CloudFront; las imágenes desde `ec-shop.store`.

## Por qué existe (STAR)

- **Situación:** tienda Laravel en un VPS (Hostinger, ~€132/año) con mantenimiento manual, backups y
  escalado a cargo del equipo. Catálogo, stock y pedidos viven en `ec-shop.store`.
- **Tarea:** storefront propio, checkout invitado con Culqi, sync con la tienda principal, costo
  variable y operación observable, sin duplicar la fuente de verdad.
- **Acción:** SvelteKit SSR en Lambda + CloudFront; API Go en API Gateway; DynamoDB; SQS/DLQ;
  Cognito para admin; CDK en Go; CI/CD con OIDC; alarmas, access logs y presupuesto.
- **Resultado:** producción activa, deploy automático al mergear a `main`, ~90 % menos costo de
  infraestructura, pagos reales con 3DS y reembolsos sincronizados.

## Inicio rápido

```bash
# Frontend
cd frontend
pnpm install
cp .env.example .env
pnpm dev            # http://localhost:5173

# Calidad
pnpm check && pnpm lint && pnpm test && pnpm build

# Backend
cd ../backend && go test ./... && go vet ./...

# Infra (requiere configuración de despliegue)
cd ../infra && go build ./... && make synth
```

El detalle de variables, stack completo local y deploy está en
[`docs/05-desarrollo.md`](docs/05-desarrollo.md).

## Operación

- Runbook: [`docs/01-runbook.md`](docs/01-runbook.md).
- Alarmas: `api-5xx`, `api-throttles`, `api-latency`, `web-errors`, `web-5xx`, DLQ, cola, sync y
  budget.
- Logs JSON con 14 días de retención; access logs del API; dashboards de API/checkout/web.
- PITR en DynamoDB y TTL para órdenes transitorias.
- DLQ con replay (`backend/cmd/replay-dlq`) y reintento de `sync_failed` automático + manual.

## Seguridad

- `.env` fuera de Git; solo `.env.example` con placeholders.
- Secretos en SSM o GitHub Secrets; `SESSION_SECRET` sin fallback en código.
- OIDC con rol acotado; el rol admin queda como break-glass.
- CORS restringido, headers de seguridad y rate limit 50 req/s.
- Nunca se registran datos de tarjeta, CVV ni tokens completos.

## Documentación

| Documento | Contenido |
|---|---|
| [`docs/README.md`](docs/README.md) | Índice priorizado |
| [`docs/01-runbook.md`](docs/01-runbook.md) | Operación e incidentes |
| [`docs/06-roadmap.md`](docs/06-roadmap.md) | Pendientes por prioridad |
| [`docs/02-arquitectura.md`](docs/02-arquitectura.md) | Arquitectura, flujos y ADRs |
| [`docs/03-datos-y-contratos.md`](docs/03-datos-y-contratos.md) | DynamoDB y EC Shop |
| [`docs/04-frontend.md`](docs/04-frontend.md) | UI, SEO y Fathom |
| [`docs/05-desarrollo.md`](docs/05-desarrollo.md) | Local, tests, CI/CD y deploy |
| [`docs/07-correos-ses.md`](docs/07-correos-ses.md) | Correos con SES |
| [`PROGRESS.md`](PROGRESS.md) | Estado y siguiente paso |

## URLs

| Recurso | Valor |
|---|---|
| Tienda | `https://afrodita-joyeria.com` |
| Preview | `https://de8870zdv2cu4.cloudfront.net` |
| API | `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com` |
| Admin | `/admin` |
| Tienda fuente | `https://ec-shop.store` |
| Brand Afrodita | `brand_id = 6` |
