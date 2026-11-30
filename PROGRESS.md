# Progreso del proyecto

> Seguimiento del trabajo. Actualizar al terminar cada hito/fase. El agente debe leer este archivo al inicio de cada sesión.

## Estado actual

- **Hito:** C — Sync + catálogo (completado)
- **Último paso completado:** Sync incremental del catálogo real (brands, categorías, subcategorías, 81 productos, 242 variantes, 484 imágenes e inventario) a DynamoDB, API de lectura y Lambda programada cada 15 min en AWS.
- **Próximo paso:** Hito D — Storefront consumiendo la API (home, categoría, detalle, SEO).
- **Bloqueos:** ninguno.

---

## Hito A — Fundaciones + CI/CD (completado)

- [x] Repo GitHub `chernandezl0894/afrodita-joyeria-v2` (público)
- [x] Backend Go con `/health`, config, tests y `golangci-lint` v2
- [x] Frontend SvelteKit 3 + TS + Tailwind v4 + ESLint + Prettier + Vitest
- [x] Infra CDK Go: `Cicd` (OIDC), `Budget`, `Data`, `Api`
- [x] CI/CD OIDC con deploy automático a `dev` en cada merge a `main`
- [x] `main` protegida (`backend-quality`, `frontend-quality`, `infra-synth`)

## Hito B — Web mínima + alertas (completado)

- [x] Build estático SvelteKit (`adapter-static`) como shell inicial
- [x] Stack `Web`: S3 privado + CloudFront (OAC) + invalidación automática
- [x] Web en `https://de8870zdv2cu4.cloudfront.net`
- [x] Budget $5/mes con alertas SNS (50 %, 80 %, 100 %)

## Hito C — Sync + catálogo (completado)

- [x] Cliente `mainstore` con paginación por cursor, `updated_since`, auth y errores
- [x] Repositorio DynamoDB `catalog` (lectura + escritura idempotente)
- [x] Repositorio `sync` (watermark, cursor, historial de runs)
- [x] Lambda `sync` + EventBridge cada 15 min
- [x] Permisos IAM: DynamoDB RW + SSM `GetParameter` de `/afrodita/dev/mainstore/*`
- [x] API: `GET /v1/products`, `/v1/products/{slug}`, `/v1/categories`, `/v1/brands`
- [x] Sync real en `dev`: 81 productos, 242 variantes, 484 imágenes, inventario
- [x] Invocación manual en AWS verificada (todos los recursos `success`)
- [ ] Alarma de sync stale (Fase 7)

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
- [ ] Stack `Auth` (Cognito) — no requerido para web + sync
- [x] Stack `Api` (health + catálogo)
- [x] Stack `Web` (S3 + CloudFront)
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

- [ ] Layout, header, footer
- [ ] Home con productos desde la API
- [ ] Listado por categoría
- [ ] Detalle de producto
- [ ] Carrito
- [ ] SEO (metadatos, canonical, OG)
- [ ] JSON-LD
- [ ] `sitemap.xml` y `robots.txt`
- [ ] Responsive y accesibilidad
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
