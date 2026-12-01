# Progreso del proyecto

> Seguimiento del trabajo. Actualizar al terminar cada hito/fase. El agente debe leer este archivo al inicio de cada sesión.

## Estado actual

- **Hito:** F — Checkout (modo prueba hasta asociar dominio)
- **Último paso completado:** Contenido de producto generado en `ec-shop.store` y sincronizado; reseñas globales de tienda en home y ficha, separadas de las reseñas de producto; botón de video de YouTube; cache inmutable de assets. Checkout con confirmación de pago asíncrona en SQS + DLQ, worker idempotente y alarmas de cola/DLQ.
- **Próximo paso:** Asociar el dominio, pasar a modo real, activar reseñas de producto con review requests y subir la concurrencia de Lambda/mover assets a S3.
- **Bloqueos:** ninguno. Se mantiene `CHECKOUT_DRY_RUN=true` hasta el cutover del dominio.

---

## Hito F — Checkout (UI lista; pago real pendiente)

- [x] `ec-shop.store`: inventario batch + confirmación de pago (probado y desplegado por el usuario)
- [x] Cliente `mainstore`: inventario batch, crear orden, confirmar pago, cancelar, provincia/envío
- [x] Órdenes locales en DynamoDB (`orders`) con token público
- [x] `POST /v1/checkout/prepare`
- [x] `POST /v1/checkout/confirm` (reserva → cobro → confirmación, con compensación)
- [x] `GET /v1/orders/{token}`
- [x] `GET /v1/shipping/addresses` (árbol de departamentos/provincias/distritos con caché)
- [x] CORS en API Gateway para el checkout del navegador
- [x] Culqi en modo **fake** para desarrollo
- [x] Corregido precio actual (`price`) vs tachado (`sale_price`) en el storefront
- [x] Tests unitarios del checkout y del carrito
- [x] `prepare` + consulta de orden verificados en AWS
- [x] Frontend: carrito persistente, selección de variantes, checkout y thank-you
- [x] Flujo carrito → checkout verificado en navegador headless
- [x] Ficha de producto: reseñas, acordeones de talla/material/cuidados/envío y layout de agotado
- [x] Integración de Culqi JS
- [x] Modo dry-run automático con Culqi fake (no reserva stock ni crea pedidos reales)
- [x] UI alineada al frame _Shop de Practical UI (radios 8px, botones y cards consistentes)
- [x] Logo y favicon del proyecto antiguo
- [x] Sombras eliminadas del storefront
- [x] `CHECKOUT_DRY_RUN=true` activo hasta el cutover del dominio
- [x] Sync de `short_description`, material, cuidados, talla/ajuste y envío desde la main store
- [x] Sync de reseñas de tienda y de producto (endpoint + servicio con caché)
- [x] Reseñas globales en home y ficha; reseñas de producto separadas
- [x] Botón de video de YouTube en la ficha
- [x] Cache inmutable de assets en CloudFront (1 año)
- [ ] Activar reseñas de producto reales con `reviews:send-product-review-requests`
- [ ] Subir cuota de concurrencia de Lambda o mover assets a S3
- [ ] Culqi real + secreto en SSM
- [x] SQS + DLQ + worker de confirmación de pago asíncrono
- [x] Alarmas de DLQ y antigüedad de cola con SNS
- [ ] Limpieza de órdenes `pending_payment` abandonadas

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
- [x] Repositorios DynamoDB `catalog` y `sync`
- [x] Lambda `sync` + EventBridge cada 15 min
- [x] API: `/v1/products`, `/v1/products/{slug}`, `/v1/categories`, `/v1/brands`, `/v1/sitemap/products`
- [x] Sync real: 81 productos, 242 variantes, 484 imágenes, inventario

## Hito D — Storefront SSR + SEO (completado)

- [x] SvelteKit `adapter-node` con SSR en Lambda container + CloudFront
- [x] Home, categoría y producto desde la API
- [x] SEO: metadatos, canonical, OG, JSON-LD (`Product`, `BreadcrumbList`, `Organization`)
- [x] `sitemap.xml` y `robots.txt`
- [ ] Lighthouse ≥ 95 (pendiente de medir)

## Hito E — Admin de solo lectura (completado)

- [x] Cognito User Pool, grupo `admin` y Hosted UI
- [x] Usuario admin creado vía CDK (invitación por email)
- [x] Login OIDC + PKCE desde SvelteKit
- [x] Sesión firmada en cookie httpOnly y guard en `hooks.server.ts`
- [x] API admin con JWT Authorizer + validación de grupo en Go
- [x] Dashboard (productos, variantes, órdenes, sync)
- [x] Inventario (stock por variante, búsqueda)
- [x] Órdenes (vacío hasta checkout)
- [x] Sync (estados y ejecuciones recientes)
- [ ] Cambiar `SESSION_SECRET` de dev por un secreto fuerte en producción
- [ ] Reintento/forzar sync (acción de escritura, opcional)

---

## Fase 0 — Preparación

- [x] Repo, `.editorconfig`, `.gitignore`, `PROGRESS.md`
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
- [x] `go mod init`, `cmd/api` con `/health`
- [x] Configuración + test
- [x] `gofmt`, `go vet`, `golangci-lint`
- [x] `Makefile`

### Frontend
- [x] SvelteKit 3 + TypeScript + Tailwind v4
- [x] ESLint + Prettier + `svelte-check`
- [x] Vitest
- [ ] Playwright
- [ ] Pre-commit con `lefthook`

### CI
- [x] `backend.yml`, `frontend.yml`, `infra.yml`
- [x] Checks obligatorios en `main`

## Fase 2 — Infraestructura base

- [x] Stack `Data` (DynamoDB)
- [x] Stack `Auth` (Cognito)
- [x] Stack `Api` (catálogo + admin JWT)
- [x] Stack `Web` (SSR Lambda + CloudFront)
- [x] Stack `Sync` (Lambda + EventBridge)
- [x] Stack `Cicd` (OIDC)
- [x] Stack `Budget` (con alertas)

## Fase 3 — Catálogo + sync

- [x] Cliente `mainstore` + tests de contrato
- [x] Repositorios Dynamo `catalog` y `sync`
- [x] Lambda `sync`, scheduler cada 15 min
- [x] Endpoints de catálogo y sync real en `dev`
- [ ] Alarma de sync stale

## Fase 4 — Storefront

- [x] Layout, home, categoría, producto
- [ ] Carrito
- [x] SEO, JSON-LD, sitemap, robots
- [x] Responsive básico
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

## Fase 6 — Admin

- [x] Login Cognito (OIDC + PKCE)
- [x] Guard en `hooks.server.ts`
- [x] Dashboard
- [x] Inventario
- [x] Órdenes
- [x] Sync runs
- [ ] Reintento / acción de escritura
- [x] Tests de autorización (grupo `admin` y JWT)

## Fase 7 — Hardening

- [ ] Alarmas (5xx, Lambda, DLQ, sync, budget)
- [ ] Dashboard CloudWatch
- [ ] Rate limiting checkout
- [ ] Headers de seguridad
- [ ] Validación webhook
- [ ] Prueba de carga
- [ ] Revisión de costos
- [ ] Rotación de secretos (`SESSION_SECRET`)
- [ ] PITR verificado

## Fase 8 — Cutover + STAR

- [ ] TTL DNS bajo
- [ ] Validación en CloudFront
- [ ] DNS a CloudFront
- [ ] `ADMIN_BASE_URL` y callback al dominio final
- [ ] Search Console + sitemap
- [ ] Redirects
- [ ] VPS antiguo 2 semanas
- [ ] Fathom activo
- [ ] `docs/11-costos-y-star.md` con números reales
- [ ] Demo/GIF
- [ ] README con badges
- [ ] Release `v1.0.0`
