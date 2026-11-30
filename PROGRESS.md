# Progreso del proyecto

> Plantilla de seguimiento. Actualizar al terminar cada paso. El agente debe leer este archivo al inicio de cada sesión.

## Estado actual

- **Fase:** 0 — Preparación
- **Último paso completado:** —
- **Próximo paso:** Inicializar repositorio, baseline y AWS
- **Bloqueos:** ninguno

---

## Fase 0 — Preparación

- [ ] `git init` y primer commit con `README.md` y `docs/`
- [ ] `.editorconfig` y `.gitignore`
- [ ] `PROGRESS.md` creado
- [ ] Perfil AWS SSO (`afrodita`) configurado
- [ ] AWS Budgets ($5/mes) con alertas
- [ ] Inventario DNS actual (A, CNAME, MX, TXT)
- [ ] Baseline: Lighthouse, costos, deploy, uptime
- [ ] Evidencias en `docs/evidencias/antes/`
- [ ] Repositorio en GitHub y `main` protegida
- [ ] Prompt de inicio del agente probado
- [ ] Token y `brand_id` de la tienda principal (pendientes; el usuario los agregará)

## Fase 1 — Calidad base

### Backend
- [ ] `go mod init`
- [ ] `cmd/api` con `/health`
- [ ] Configuración + test
- [ ] `gofmt`, `go vet`, `golangci-lint`
- [ ] `Makefile`
- [ ] Primer test unitario

### Frontend
- [ ] SvelteKit + TypeScript
- [ ] Tailwind CSS v4
- [ ] ESLint + Prettier + `svelte-check`
- [ ] Vitest + Playwright
- [ ] Home mínima
- [ ] Primer test unitario

### CI
- [ ] `backend.yml`
- [ ] `frontend.yml`
- [ ] `infra.yml`
- [ ] Pre-commit con `lefthook`
- [ ] Checks obligatorios en `main`

## Fase 2 — Infraestructura base

- [ ] CDK Go inicializado
- [ ] Stack `Data` (DynamoDB)
- [ ] Stack `Auth` (Cognito)
- [ ] Stack `Api` (hello)
- [ ] Stack `Web` (S3 + CloudFront + SSR)
- [ ] Stack `Cicd` (OIDC)
- [ ] Stack `Budget`
- [ ] `cdk bootstrap`
- [ ] Deploy a `dev`
- [ ] GitHub Actions con OIDC
- [ ] `/health` y frontend accesibles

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
