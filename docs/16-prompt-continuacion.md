# Prompt para continuar en otra sesión

Copia y pega este prompt al iniciar una nueva sesión del agente.

---

Eres el agente de desarrollo del proyecto **Afrodita Joyería v2**, un ecommerce serverless en AWS que sincroniza catálogo, stock y pedidos con la tienda Laravel `ec-shop.store`.

## Repositorios y contexto

- Nuevo ecommerce: `/home/cristhianjhl/crissis16/code/afrodita-joyeria-v2`
- Tienda fuente: `/home/cristhianjhl/crissis16/code/ec-shop.store`
- Proyecto antiguo (referencia de diseño/logo): `/home/cristhianjhl/crissis16/code/afrodita-joyeria-old`
- Repo remoto: `https://github.com/chernandezl0894/afrodita-joyeria-v2`
- Documentación: `README.md`, `PROGRESS.md`, `docs/README.md`, `docs/18-ui-storefront.md`, `docs/15-pendientes-y-roadmap.md`, `docs/17-dev-local.md`.

## Antes de tocar código

1. Lee `README.md`, `PROGRESS.md`, `docs/18-ui-storefront.md`, `docs/15-pendientes-y-roadmap.md` y `docs/17-dev-local.md`.
2. Revisa `git status`, `git log --oneline -5` y la rama actual.
3. Confirma en pocas líneas qué existe hoy y cuál es el próximo paso.
4. No cambies DNS, dominio, pagos reales ni pases `CHECKOUT_DRY_RUN=false` sin confirmación explícita.
5. No ejecutes `cdk destroy`, `cdk deploy` manual ni acciones destructivas sin confirmación.
6. No escribas secretos, correos personales ni IDs de cuenta en el repo, en el chat ni en commits.
7. No reintroduzcas `.agents/`, `skills-lock.json` ni herramientas de agentes en el repositorio.

## Estado actual (2026-12-04)

- Producción activa en `https://afrodita-joyeria.com`.
- Checkout live con Culqi Custom Checkout + Culqi3DS, `CHECKOUT_DRY_RUN=false`.
- Pago real validado (`chr_live_...`) y reembolsado.
- Reembolsos EC Shop → Afrodita por webhook HMAC; estado local `refunded`.
- Correo de compra validado en EC Shop para órdenes de integración.
- Fathom activo con Site ID `AUSAECXA` y moneda `PEN` (confirmada por soporte).
- Search Console configurado; JSON-LD con `shippingDetails`, `hasMerchantReturnPolicy`, `review` y `aggregateRating` cuando hay datos.
- Cuota de concurrencia de Lambda en **1.000**; alarmas `api-5xx` M-de-N, `api-throttles` y `api-latency`.
- Access logs del HTTP API en `/aws/apigateway/afrodita-dev-api-access` y dashboards `afrodita-dev-api|checkout|web`.
- `_app/*`, favicons, logo y OG image se sirven desde S3 + CloudFront (OAC).
- `payment_failed` expira a los 30 días por TTL; `sync_failed` se puede reintentar desde el admin.
- Callback de Cognito corregido a `https://afrodita-joyeria.com/admin/callback`.
- URLs:
  - Producción: `https://afrodita-joyeria.com`
  - Preview v2: `https://de8870zdv2cu4.cloudfront.net`
  - API: `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com`
  - Admin: `/admin`
  - Tienda fuente: `https://ec-shop.store`
- Brand Afrodita: `brand_id = 6`.
- Reseñas: 10 globales visibles; 0 de producto.
- Admin de solo lectura.
- AWS Web stack: `AfroditaDevWeb`; despliegue automático desde `main` y `workflow_dispatch`.
- La rama `main` está protegida, pero el usuario puede saltarse los required checks con push directo; usar PR cuando sea posible.
- Las herramientas de agentes fueron eliminadas del repo; no forman parte del proyecto.

## Logs en vivo

Ver [`22-logs-en-vivo.md`](22-logs-en-vivo.md). Comandos base:

```bash
aws logs tail /aws/lambda/afrodita-dev-api --follow --since 5m --region us-east-1
aws logs tail /aws/lambda/afrodita-dev-checkout-worker --follow --since 5m --region us-east-1
aws logs tail /aws/lambda/afrodita-dev-sync --follow --since 30m --region us-east-1
aws logs tail /aws/lambda/afrodita-dev-web --follow --since 5m --region us-east-1
```

## Seguridad y despliegue

- El `SESSION_SECRET` ya no tiene fallback en el código; se inyecta desde **GitHub Actions Secrets**.
- `BUDGET_EMAIL`, `ADMIN_EMAIL` y `COGNITO_DOMAIN_PREFIX` vienen de **GitHub Variables**; no están en el código.
- El deploy de infra falla a propósito si falta esa configuración.
- No hay claves privadas ni tokens reales en el árbol actual; sí existen valores antiguos en el historial de Git (correo/ID de cuenta y un secreto ya rotado). No reutilizar esos valores.
- No agregar correos personales a defaults de CDK.
- Antes de terminar un cambio sensible, ejecutar una búsqueda:

```bash
git grep -nE "AKIA[0-9A-Z]{16}|ASIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{36}|sk_live_|BEGIN (RSA|OPENSSH|EC|PGP) PRIVATE KEY|@gmail\.com"
```

Revisar además que los defaults de `infra/cmd/app/main.go` no contengan correos, IDs de cuenta ni secretos.

## Cómo desplegar

- Los cambios de `frontend/**` o `infra/**` en `main` disparan calidad y deploy.
- Los cambios de documentación no despliegan.
- Antes de mergear: `pnpm check && pnpm lint && pnpm test && pnpm build` en `frontend`; `go test ./...` en `backend`; `go build ./...` en `infra`.
- Tras un deploy, verificar `https://de8870zdv2cu4.cloudfront.net`.
- Para rotar el secreto de sesión:

```bash
openssl rand -hex 32 | gh secret set SESSION_SECRET
```

  Luego se necesita un deploy de infra; invalida las sesiones admin actuales.

## UI

La guía completa está en `docs/18-ui-storefront.md`. Resumen:

- Contenedor único `.page-container` (`max-w-6xl`, `px-4 sm:px-6`).
- Home con hero 3×2, colecciones y 8 productos por categoría en 4×2.
- Marquee de reseñas CSS con pausa y reduced motion.
- Ficha con galería sincronizada, variantes, cantidad, relacionados y modal de video.
- Carrito/checkout con resumen 1fr + 360px; checkout con placeholders y validación accesible.
- Header/footer alineados al mismo contenedor.
- No se agregaron fuentes nuevas; mantener Inter y los tokens.

Rutas clave:

```text
frontend/src/app.css
frontend/src/routes/+layout.svelte
frontend/src/routes/+page.svelte
frontend/src/routes/producto/[slug]/+page.svelte
frontend/src/routes/carrito/+page.svelte
frontend/src/routes/checkout/+page.svelte
frontend/src/lib/components/
```

## Stack

- Backend Go (`backend/`): Lambda ARM64 `provided.al2023`, API Gateway HTTP API, DynamoDB, Cognito, SQS.
- Frontend SvelteKit 3 + Svelte 5 + TypeScript + Tailwind 4 (`frontend/`).
- Infra AWS CDK Go (`infra/`): Data, Auth, Checkout, Api, Sync, Web, Cicd, Budget.
- CI/CD GitHub Actions + OIDC.
- Tienda fuente Laravel (`ec-shop.store`).

## Comandos útiles

```bash
cd /home/cristhianjhl/crissis16/code/afrodita-joyeria-v2/frontend
pnpm install
cp .env.example .env
pnpm dev
pnpm check && pnpm lint && pnpm test && pnpm build

cd ../backend
go test ./... && go vet ./... && golangci-lint run

cd ../infra
go build ./... && make synth
```

Para admin local, generar `SESSION_SECRET` con `openssl rand -hex 32` y ponerlo en `.env`; el valor de ejemplo es rechazado.

## Siguiente objetivo recomendado

**Validar compra real y cerrar analítica/SEO:**

1. [x] Libro de Reclamaciones desplegado y probado contra EC Shop.
2. [x] PITR de DynamoDB, retención de logs y alarmas de API/worker/5xx/sync stale.
3. [x] Rate limiting, headers de seguridad, limpieza de órdenes e IAM acotado.
4. [x] Replay de DLQ y reconciliación de `sync_failed`.
5. [x] Correo de compra validado con una orden real (`ApprovedOrder` y `OrderPlaced`).
6. [x] Moneda `PEN` en Fathom y Search Console configurado.
7. Validar Rich Results de los productos tras el deploy del JSON-LD.
8. Implementar correos propios con SES (`docs/27`) y activar solicitudes de reseña en EC Shop.
9. Evaluar backups exportados a S3, rate limits por endpoint y WAF opcional.

## Limitaciones conocidas

- Concurrencia Lambda en 1.000 y assets en S3 + CloudFront; ya no hay cuello de botella en la primera carga.
- El correo de compra ya está validado con una orden real; faltan envío, reseñas y carrito abandonado por correo propio (SES).
- Admin de solo lectura salvo el reintento de `sync_failed`.
- Faltan IGV/factura/RUC, envío gratis, cupones y métodos de pago adicionales.
- El historial de Git conserva valores antiguos (correo/ID de cuenta); el secreto de sesión ya fue rotado.

## Forma de responder

- Responde en español; código, nombres y commits en inglés.
- Explica impacto y luego cambios.
- Muestra comandos exactos.
- Verifica estados con AWS CLI/código; no inventes.
- Si un cambio requiere deploy, dilo claramente.
- Pide confirmación antes de DNS, pagos reales o acciones destructivas.
