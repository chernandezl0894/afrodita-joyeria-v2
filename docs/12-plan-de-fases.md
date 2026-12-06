# 12 — Plan de implementación por fases

> Cada fase termina con **criterios de aceptación verificables** y una actualización de `PROGRESS.md`. No se avanza si los tests o el lint fallan.

---

## 0. Estado real (2026-12-06)

Este documento es el plan original y sigue siendo útil como referencia. El estado actual ya no es el de Fase 0:

- Fases 0–8: implementadas.
- Fase 7 (hardening): cerrada — PITR, logs, alarmas M-de-N, throttles, latencia, rate limit,
  headers, IAM acotado, DLQ, reconciliación, access logs y dashboards.
- Fase 8 (cutover): producción activa en `afrodita-joyeria.com`, Culqi live + 3DS, Fathom `PEN`,
  Search Console y assets en S3 + CloudFront.
- Pendiente: correos propios con SES, activación de reseñas de producto y WAF opcional.
- UI del storefront: completa; ver `docs/18-ui-storefront.md`.
- No re-ejecutar fases completadas; continuar desde `docs/16-prompt-continuacion.md` y `docs/15-pendientes-y-roadmap.md`.

---

## 1. Mapa general

| Fase | Nombre | Entregable | Tiempo estimado |
|---|---|---|---|
| 0 | Preparación | Repo, baseline, AWS, presupuesto, `PROGRESS.md` | 1–2 días |
| 1 | Calidad base | Backend y frontend con lint, format, tests y CI | 3–5 días |
| 2 | Infra base | CDK, DynamoDB, Cognito, API hello, deploy dev | 1 semana |
| 3 | Catálogo + sync | Sync real, modelo Dynamo, API de catálogo | 1–2 semanas |
| 4 | Storefront | Home, producto, carrito, SEO | 2 semanas |
| 5 | Checkout | Culqi, saga, SQS, confirmación, tests | 2 semanas |
| 6 | Admin | Cognito, dashboard, inventario, órdenes | 1 semana |
| 7 | Hardening | Alarmas, seguridad, rendimiento, costos | 3–5 días |
| 8 | Cutover + Fathom + STAR | DNS, redirects, Search Console, Fathom, portafolio | 3–5 días |

**Total:** ~8–12 semanas a tiempo parcial; ~4–6 semanas a tiempo completo.

---

## Fase 0 — Preparación

### Objetivo

Dejar el repositorio listo, medir la línea base y preparar AWS sin crear recursos costosos.

### Conceptos a explicar

- Monorepo y separación de responsabilidades.
- Baseline: por qué medir antes de migrar.
- Presupuesto y alarmas de costo.
- Gestión de secretos.

### Pasos

1. `git init` y primer commit con `README.md` y `docs/`.
2. Crear `.editorconfig`, `.gitignore`, `LICENSE` (opcional).
3. Crear `PROGRESS.md` con el checklist de fases.
4. Crear cuenta/perfil AWS SSO (`afrodita`).
5. Configurar AWS Budgets ($5/mes) con alertas.
6. Inventariar DNS actual (A, CNAME, MX, TXT).
7. Capturar baseline (Lighthouse, costos, deploy, uptime).
8. Guardar evidencias en `docs/evidencias/antes/`.
9. Crear repositorio en GitHub y proteger `main`.
10. Documentar el comando de inicio del agente (`PROMPT_INICIO.txt`).
11. Anotar pendientes: token y `brand_id` de la tienda principal (los agregará el usuario).

### Tests / verificación

```bash
git status
ls -la
aws sts get-caller-identity --profile afrodita
```

### Criterios de aceptación

- [ ] Repo con `README.md`, `docs/` y `PROGRESS.md`.
- [ ] `main` protegida.
- [ ] AWS SSO funciona.
- [ ] Presupuesto con alertas.
- [ ] Baseline capturado.
- [ ] DNS inventariado.
- [ ] Pendientes anotados (token y `brand_id`).

### Stop & verify

El agente muestra el árbol del repo, `git log` y el resultado de `aws sts get-caller-identity`. Espera confirmación.

---

## Fase 1 — Calidad base

### Objetivo

Tener esqueletos de backend y frontend que compilen, con linters, formatters, tests y CI desde el primer commit.

### Conceptos

- Test-first.
- Linters como red de seguridad.
- CI como contrato del repositorio.
- Pre-commit hooks.

### Backend

1. `go mod init`.
2. Crear `cmd/api/main.go` con `/health`.
3. Crear `internal/platform/config` y un test.
4. Configurar `gofmt`, `go vet`, `golangci-lint`.
5. `Makefile` con `fmt`, `lint`, `test`, `run`.
6. Primer test unitario (config o health).

### Frontend

1. `pnpm create svelte@latest` (SvelteKit + TypeScript).
2. Tailwind CSS v4.
3. ESLint + Prettier + `svelte-check`.
4. Vitest + Playwright.
5. Página `/` con “Afrodita Joyería”.
6. Primer test unitario (formato de precio).

### CI

1. `backend.yml`, `frontend.yml`, `infra.yml` (synth vacío).
2. Pre-commit con `lefthook`.
3. Protección de `main` con checks obligatorios.

### Tests / verificación

```bash
cd backend && go test ./... -race && go vet ./... && golangci-lint run
cd frontend && pnpm lint && pnpm check && pnpm test -- --run && pnpm build
```

### Criterios de aceptación

- [ ] `go test` verde.
- [ ] `golangci-lint` limpio.
- [ ] `pnpm build` exitoso.
- [ ] `svelte-check` sin errores.
- [ ] CI verde en el primer PR.
- [ ] Pre-commit funciona.

---

## Fase 2 — Infraestructura base

### Objetivo

Desplegar en `dev` una API “hello”, DynamoDB, Cognito y un frontend mínimo, con CI/CD OIDC.

### Conceptos

- CDK: stacks, síntesis, bootstrap.
- OIDC vs claves estáticas.
- Lambda ARM64 y empaquetado.
- CloudFront y Lambda Web Adapter.
- Secretos en SSM.

### Pasos

1. `infra/` con CDK Go y `cdk.json`.
2. Stack `Data` con las 3 tablas.
3. Stack `Auth` con Cognito y grupo `admin`.
4. Stack `Api` con Lambda hello y HTTP API.
5. Stack `Web` con S3 + CloudFront + Lambda SSR.
6. Stack `Cicd` con OIDC.
7. Stack `Budget` con AWS Budgets.
8. `cdk bootstrap` y deploy de `dev`.
9. Configurar variables de GitHub.
10. Probar deploy automático.

### Tests / verificación

```bash
cd infra && cdk synth && cdk diff Afrodita-Dev-Data
curl https://<api-id>.execute-api.us-east-1.amazonaws.com/health
curl https://<cloudfront-domain>/
```

### Criterios de aceptación

- [ ] `cdk synth` sin errores.
- [ ] Tablas creadas en `dev`.
- [ ] `/health` responde 200.
- [ ] Frontend visible en CloudFront.
- [ ] Deploy desde GitHub funciona con OIDC.
- [ ] Presupuesto activo.

---

## Fase 3 — Catálogo + sync

### Objetivo

Traer el catálogo real de Afrodita y exponerlo por API.

### Conceptos

- Pull incremental y cursores.
- Upsert condicional.
- Idempotencia.
- Reconciliación.
- Contratos y fixtures.

### Pasos

1. Implementar `mainstore` client con tests de contrato.
2. Implementar repositorios Dynamo (`catalog`, `sync`).
3. Implementar `sync` Lambda.
4. Crear Scheduler cada 15 min.
5. Implementar API de catálogo:
   - `GET /v1/products`
   - `GET /v1/products/{slug}`
   - `GET /v1/categories`
   - `GET /v1/brands`
6. Seed local y prueba de integración.
7. Ejecutar sync real en `dev`.
8. Alarma de sync stale.

### Tests

- Contrato con fixtures de `ec-shop.store`.
- Integración con DynamoDB Local.
- Unitarios de upsert y watermark.

### Criterios de aceptación

- [ ] Sync trae productos, variantes e inventario.
- [ ] API devuelve productos publicados.
- [ ] Detalle por slug con variantes.
- [ ] Sync repetido no duplica.
- [ ] Alarma si falla.

---

## Fase 4 — Storefront

### Objetivo

Tienda visible, navegable y indexable.

### Conceptos

- SSR y `load`.
- SEO técnico (metadatos, JSON-LD, sitemap).
- Carrito en cliente.
- Core Web Vitals.
- Analytics se pospone al lanzamiento (Fathom no se implementa en esta fase).

### Pasos

1. Layout, header, footer, estilos de marca.
2. Home con destacados.
3. Listado por categoría.
4. Detalle de producto con galería y variantes.
5. Carrito (drawer + página).
6. SEO: título, meta, canonical, OG, JSON-LD.
7. `sitemap.xml` y `robots.txt`.
8. Responsive y accesibilidad.
9. Lighthouse.

### Tests

- Vitest de carrito, precios y SEO.
- Playwright: home → producto → carrito.
- Smoke de rutas.

### Criterios de aceptación

- [ ] Producto renderizado en servidor con metadatos.
- [ ] JSON-LD válido.
- [ ] Sitemap con productos y categorías.
- [ ] Carrito persiste.
- [ ] Lighthouse ≥ 95 (objetivo).
- [ ] Analytics no implementado (se activa al lanzar).

---

## Fase 5 — Checkout

### Objetivo

Cobrar con Culqi y crear la orden en la tienda principal sin sobreventa.

### Conceptos

- Saga y compensación.
- Idempotencia.
- Tokenización.
- SQS, DLQ y reintentos.
- Estados de orden.

### Pasos

1. Implementar en `ec-shop.store` los endpoints **ya aprobados** (inventario batch y confirmar pago; ver `docs/03-contratos-tienda-principal.md` §5.1).
2. `POST /checkout/prepare`:
   - Valida carrito, stock real, envío y totales.
3. `POST /orders` en la tienda principal (`unpaid`).
4. Integrar Culqi JS y `POST /checkout/confirm`.
5. Confirmar pago en la tienda principal.
6. Implementar cancelación/compensación.
7. SQS + Lambda confirm + DLQ.
8. Página de gracias y consulta por token.
9. Job de limpieza de órdenes `unpaid` abandonadas.
10. Pruebas de contrato y E2E con Culqi mockeado.

### Tests

- Unitarios de saga (éxito, fallo de cobro, fallo de red).
- Contrato con la tienda principal.
- E2E de checkout.
- Simulación de DLQ.

### Criterios de aceptación

- [ ] No se cobra sin reserva.
- [ ] Un fallo de cobro cancela y restaura stock.
- [ ] Reintentos no duplican órdenes.
- [ ] DLQ y alarma funcionan.
- [ ] Thank-you muestra la orden.

---

## Fase 6 — Admin

### Objetivo

Panel de solo lectura con Cognito.

### Pasos

1. Login con Cognito (OIDC + PKCE).
2. Guard en `hooks.server.ts`.
3. Dashboard: sync, DLQ, órdenes recientes.
4. Inventario: búsqueda y stock.
5. Órdenes: listado, detalle, estado de push.
6. Sync runs: historial y errores.
7. Acción “reintentar” (si aplica).
8. Tests de autorización.

### Criterios de aceptación

- [ ] Sin sesión, `/admin` redirige a login.
- [ ] Solo grupo `admin` accede.
- [ ] Datos reales de DynamoDB.
- [ ] Reintento funciona y queda auditado.

---

## Fase 7 — Hardening

### Objetivo

Robustez, seguridad, rendimiento y control de costos.

### Pasos

1. Alarmas: 5xx, errores Lambda, DLQ, sync stale, presupuesto.
2. Dashboard de CloudWatch.
3. Rate limiting en checkout.
4. Headers de seguridad (CSP, HSTS).
5. Validación de webhook.
6. Prueba de carga ligera (k6/Artillery).
7. Revisión de costos.
8. Rotación de secretos documentada.
9. Backups/PITR verificados.

### Criterios de aceptación

- [ ] Alarmas probadas (simular fallo).
- [ ] DLQ replay documentado.
- [ ] Costo dentro del presupuesto.
- [ ] Sin vulnerabilidades críticas.
- [ ] Runbook completo.

---

## Fase 8 — Cutover, Fathom y portafolio

### Objetivo

Poner la nueva tienda en producción y cerrar el caso de estudio.

### Pasos

1. Bajar TTL del DNS.
2. Validar la tienda en el dominio de CloudFront.
3. Cambiar DNS a CloudFront.
4. Verificar rutas, SSL, sitemap y checkout.
5. Search Console: verificar dominio, enviar sitemap.
6. Configurar redirects si alguna URL cambió.
7. Mantener el VPS antiguo 2 semanas.
8. **Activar Fathom:** crear sitio, configurar `PUBLIC_FATHOM_SITE_ID`, verificar pageviews y eventos.
9. Completar `docs/11-costos-y-star.md` con números reales.
10. Grabar demo/GIF.
11. Actualizar README con badges y enlaces.

### Criterios de aceptación

- [ ] `https://afrodita-joyeria.com` sirve la nueva tienda.
- [ ] Checkout real (o sandbox) funciona.
- [ ] Sitemap indexado.
- [ ] Rollback probado.
- [ ] Fathom activo y registrando pageviews/eventos.
- [ ] STAR completo.
- [ ] Portafolio publicado.

---

## 2. Riesgos y mitigaciones

| Riesgo | Mitigación |
|---|---|
| Cold starts de SSR | CloudFront cache + Lambda con memoria adecuada |
| Sobrevender por stock viejo | Consulta batch + reserva atómica |
| Tienda principal caída | No cobrar sin reserva; SQS/DLQ; reintentos |
| Doble cobro | Idempotencia + verificación por orden |
| Pérdida de correo al cambiar DNS | Inventariar y copiar MX/TXT antes |
| Costos inesperados | Budgets + alarmas + revisión mensual |
| Complejidad de CDK Go | Documentación y ejemplos; considerar TS si bloquea |
| Falta de tiempo | Fases pequeñas; entregables demoables |
| Cambios de contrato | Tests de contrato y fixtures versionados |

---

## 3. Regla de avance

No se pasa a la siguiente fase si:

- Hay tests rojos.
- El lint o format fallan.
- `cdk synth` falla.
- No está actualizado `PROGRESS.md`.
- No se actualizó el ADR correspondiente si cambió una decisión.
- Hay secretos en el repo.
- El deploy de `dev` no es reproducible.
