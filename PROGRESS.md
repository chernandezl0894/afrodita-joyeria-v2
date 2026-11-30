# Progreso del proyecto

> Seguimiento del trabajo. Actualizar al terminar cada hito/fase. El agente debe leer este archivo al inicio de cada sesión.

## Estado actual

- **Hito:** B — Web mínima + alertas (completado)
- **Último paso completado:** Web estática SvelteKit desplegada en S3 + CloudFront con invalidación automática; budget con alertas SNS al correo; repo público y `main` protegida con checks.
- **Próximo paso:** Hito C — Sync + catálogo (cliente `mainstore`, Lambda `sync`, DynamoDB y API de lectura).
- **Bloqueos:** ninguno. Token y `brand_id` ya están en SSM (`/afrodita/dev/mainstore/*`).

---

## Hito A — Fundaciones + CI/CD (completado)

- [x] `git init` + repo GitHub `chernandezl0894/afrodita-joyeria-v2`
- [x] `.editorconfig`, `.gitignore`, `Makefile` raíz
- [x] Backend Go con `/health`, config, tests y `golangci-lint` v2
- [x] Frontend SvelteKit 3 + TS + Tailwind v4 + ESLint + Prettier + Vitest
- [x] Infra CDK Go: `Cicd` (OIDC), `Budget`, `Data` (DynamoDB), `Api` (Lambda ARM64 + HTTP API)
- [x] `cdk bootstrap` y deploy de `dev`
- [x] GitHub Actions: `backend-quality`, `frontend-quality`, `infra-synth`, `infra-deploy`
- [x] OIDC sin secretos estáticos (soporta `sub` con IDs inmutables de GitHub)
- [x] Deploy automático a `dev` en cada merge a `main`
- [x] `/health` desplegado y respondiendo 200

## Hito B — Web mínima + alertas (completado)

- [x] Build estático SvelteKit (`adapter-static`) como shell inicial
- [x] Stack `Web`: bucket S3 privado + CloudFront (OAC) + invalidación automática
- [x] Web accesible en `https://de8870zdv2cu4.cloudfront.net`
- [x] Budget $5/mes con alertas SNS (50 %, 80 %, 100 %) al correo
- [x] Repo público y `main` protegida (`backend-quality`, `frontend-quality`, `infra-synth`)
- [ ] Confirmar la suscripción SNS desde el correo (acción del usuario)
- [ ] Dominio propio (`afrodita-joyeria.com`) + ACM: pendiente para Hito D/Cutover

> Nota: en Hito B la web es estática. El SSR con SEO (producto/categoría) llega en Hito D; ahí se evalúa `adapter-node` en Lambda o prerender por catálogo.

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
- [x] Prompt de inicio del agente probado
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
- [x] Stack `Api` (health)
- [x] Stack `Web` (S3 + CloudFront)
- [x] Stack `Cicd` (OIDC)
- [x] Stack `Budget` (con alertas)
- [x] `cdk bootstrap`
- [x] Deploy a `dev`
- [x] GitHub Actions con OIDC
- [x] `/health` accesible
- [x] Frontend accesible en CloudFront

## Fase 3 — Catálogo + sync

- [ ] Cliente `mainstore` + tests de contrato
- [ ] Repositorios Dynamo `catalog` y `sync`
- [ ] Lambda `sync`
- [ ] Scheduler cada 15 min
- [ ] `GET /v1/products`
- [ ] `GET /v1/products/{slug}`
- [ ] `GET /v1/categories`
- [ ] `GET /v1/brands`
- [ ] Seed local
- [ ] Sync real en `dev`
- [ ] Alarma de sync stale

## Fase 4 — Storefront

- [ ] Layout, header, footer
- [ ] Home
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
