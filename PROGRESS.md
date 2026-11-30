# Progreso del proyecto

> Seguimiento del trabajo. Actualizar al terminar cada hito/fase. El agente debe leer este archivo al inicio de cada sesión.

## Estado actual

- **Hito:** D — Storefront SSR + SEO (completado)
- **Último paso completado:** Web SvelteKit con SSR en Lambda (container) + CloudFront, páginas de home/categoría/producto, JSON-LD, sitemap y robots. Catálogo real sincronizado desde `ec-shop.store`.
- **Próximo paso:** Hito E — Admin de solo lectura (Fase 6) o Checkout (Fase 5, requiere endpoints nuevos en `ec-shop.store`).
- **Bloqueos:** ninguno.

---

## Hito A — Fundaciones + CI/CD (completado)

- [x] Repo GitHub `chernandezl0894/afrodita-joyeria-v2` (público)
- [x] Backend Go, frontend SvelteKit 3, infra CDK Go
- [x] CI/CD OIDC con deploy automático a `dev` en cada merge a `main`
- [x] `main` protegida (`backend-quality`, `frontend-quality`, `infra-synth`)

## Hito B — Web mínima + alertas (completado)

- [x] Stack `Web` inicial y CloudFront
- [x] Budget $5/mes con alertas SNS (50 %, 80 %, 100 %)

## Hito C — Sync + catálogo (completado)

- [x] Cliente `mainstore` con cursor, `updated_since`, auth y errores
- [x] Repositorio DynamoDB `catalog` (lectura + escritura idempotente)
- [x] Repositorio `sync` (watermark, cursor, historial de runs)
- [x] Lambda `sync` + EventBridge cada 15 min
- [x] API: `GET /v1/products`, `/v1/products/{slug}`, `/v1/categories`, `/v1/brands`, `/v1/sitemap/products`
- [x] Sync real: 81 productos, 242 variantes, 484 imágenes, inventario
- [ ] Alarma de sync stale (Fase 7)

## Hito D — Storefront SSR + SEO (completado)

- [x] SvelteKit `adapter-node` con SSR
- [x] Web en Lambda container (Lambda Web Adapter) + Function URL + CloudFront
- [x] Home con categorías y destacados desde la API
- [x] Listado por categoría (`/categoria/[slug]`)
- [x] Detalle de producto (`/producto/[slug]`) con galería, precio, stock y WhatsApp
- [x] SEO: title, description, canonical, Open Graph, Twitter
- [x] JSON-LD: `Organization`, `Product` (precio/stock) y `BreadcrumbList`
- [x] `sitemap.xml` (87 URLs) y `robots.txt`
- [x] Página 404 y layout responsive
- [ ] Lighthouse ≥ 95 (pendiente de medir)
- [ ] Dominio propio (cutover final)

---

## Fase 0 — Preparación

- [x] `git init` y primer commit con `README.md` y `docs/`
- [x] `.editorconfig` y `.gitignore`
- [x] `PROGRESS.md` creado
- [x] Perfil AWS SSO (`chernandezl`) configurado
- [x] AWS Budgets ($5/mes) con alertas por email
- [ ] Inventario DNS actual (A, CNAME, MX, TXT)
- [ ] Baseline: Lighthouse, costos, deploy, uptime
- [ ] Evidencias en `docs/evidencias/antes/`
- [x] Repositorio en GitHub (público)
- [x] Protección de `main` con checks obligatorios
- [x] Token y `brand_id` de la tienda principal en SSM

## Fase 1 — Calidad base

### Backend
- [x] `go mod init`
- [x] `cmd/api` con `/health`
- [x] Configuración + test
- [x] `gofmt`, `go vet`, `golangci-lint`
- [x] `Makefile`
- [x] Primer test unitario

### Frontend
- [x] SvelteKit 3 + TypeScript
- [x] Tailwind CSS v4
- [x] ESLint + Prettier + `svelte-check`
- [ ] Playwright
- [x] Vitest
- [x] Home mínima
- [x] Primer test unitario

### CI
- [x] `backend.yml`
- [x] `frontend.yml`
- [x] `infra.yml`
- [ ] Pre-commit con `lefthook`
- [x] Checks obligatorios en `main`

## Fase 2 — Infraestructura base

- [x] CDK Go inicializado
- [x] Stack `Data` (DynamoDB)
- [ ] Stack `Auth` (Cognito) — necesario para el admin
- [x] Stack `Api` (catálogo)
- [x] Stack `Web` (SSR Lambda + CloudFront)
- [x] Stack `Cicd` (OIDC)
- [x] Stack `Budget` (con alertas)
- [x] `cdk bootstrap`
- [x] Deploy a `dev`
- [x] GitHub Actions con OIDC
- [x] `/health` accesible
- [x] Frontend accesible en CloudFront

## Fase 3 — Catálogo + sync

- [x] Cliente `mainstore` + tests de contrato
- [x] Repositorios Dynamo `catalog` y `sync`
- [x] Lambda `sync`
- [x] Scheduler cada 15 min
- [x] `GET /v1/products`
- [x] `GET /v1/products/{slug}`
- [x] `GET /v1/categories`
- [x] `GET /v1/brands`
- [ ] Seed local (opcional; se usó sync real)
- [x] Sync real en `dev`
- [ ] Alarma de sync stale

## Fase 4 — Storefront

- [x] Layout, header, footer
- [x] Home con productos desde la API
- [x] Listado por categoría
- [x] Detalle de producto
- [ ] Carrito
- [x] SEO (metadatos, canonical, OG)
- [x] JSON-LD
- [x] `sitemap.xml` y `robots.txt`
- [x] Responsive y accesibilidad básica
- [ ] Lighthouse ≥ 95

## Fase 5 — Checkout

- [ ] Endpoints aprobados en `ec-shop.store` (pendientes de implementar)
- [ ] `POST /checkout/prepare`
- [ ] Reserva `unpaid` en tienda principal
- [ ] Culqi JS + `POST /checkout/confirm`
- [ ] Confirmación de pago
- [ ] Cancelación/compensación
- [ ] SQS + Lambda confirm + DLQ
- [ ] Thank-you
- [ ] Limpieza de `unpaid`
- [ ] Tests de saga y E2E

## Fase 6 — Admin

- [ ] Login Cognito (OIDC + PKCE)
- [ ] Guard en `hooks.server.ts`
- [ ] Dashboard
- [ ] Inventario
- [ ] Órdenes
- [ ] Sync runs
- [ ] Reintento
- [ ] Tests de autorización

## Fase 7 — Hardening

- [ ] Alarmas (5xx, Lambda, DLQ, sync, budget)
- [ ] Dashboard CloudWatch
- [ ] Rate limiting checkout
- [ ] Headers de seguridad
- [ ] Validación webhook
- [ ] Prueba de carga
- [ ] Revisión de costos
- [ ] Rotación de secretos
- [ ] PITR verificado

## Fase 8 — Cutover + STAR

- [ ] TTL DNS bajo
- [ ] Validación en CloudFront
- [ ] DNS a CloudFront
- [ ] Search Console + sitemap
- [ ] Redirects
- [ ] VPS antiguo 2 semanas
- [ ] Fathom activo (sitio, Site ID, pageviews, eventos)
- [ ] `docs/11-costos-y-star.md` con números reales
- [ ] Demo/GIF
- [ ] README con badges
- [ ] Release `v1.0.0`
