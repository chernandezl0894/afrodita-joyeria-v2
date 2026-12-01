# Desarrollo local

> Actualizado: 2026-12-01. Para el mapa de la UI actual, ver [`docs/18-ui-storefront.md`](18-ui-storefront.md).

Puedes cambiar la UI y verla en local **sin desplegar**. Vite recarga el navegador automáticamente.

## 1. Requisitos

- Node 22
- pnpm 10
- Opcional: Go 1.27 y AWS SSO para levantar el API local

## 2. Solo frontend (recomendado para cambios de UI)

```bash
cd frontend
pnpm install
cp .env.example .env
```

Edita `frontend/.env` con el API de desarrollo:

```env
API_BASE_URL=https://deqifh3xn5.execute-api.us-east-1.amazonaws.com
PUBLIC_API_BASE_URL=https://deqifh3xn5.execute-api.us-east-1.amazonaws.com
PUBLIC_SITE_URL=http://localhost:5173
PUBLIC_CULQI_PUBLIC_KEY=pk_test_1oQKUKsFkuz7Ez9E
PUBLIC_CHECKOUT_DRY_RUN=true
# Para el panel admin: openssl rand -hex 32
SESSION_SECRET=<tu-secreto-local>
```

El valor de ejemplo `change-me-in-production` es rechazado por el código. El storefront público funciona sin `SESSION_SECRET`; el panel `/admin` lo necesita.

Arranca:

```bash
pnpm dev
```

Abre `http://localhost:5173`.

- La UI actual incluye hero 3×2, colecciones, 8 productos por categoría, marquee de reseñas, ficha con variantes, carrito y checkout accesible. Ver [`docs/18-ui-storefront.md`](18-ui-storefront.md).
- Cambia cualquier `.svelte`, `.ts` o `.css` y el navegador se actualiza.
- El catálogo, producto, carrito, checkout y reseñas usan el API de `dev`.
- El checkout está en **dry-run**: no cobra ni reserva stock.
- No necesitas desplegar para revisar diseño, textos, acordeones, video o responsive.
- No agregues `.agents/` ni herramientas de agentes al repo; quedaron fuera del proyecto.

Si cambias variables `PUBLIC_*`, reinicia `pnpm dev`.

## 3. Stack completo local (opcional)

Necesitas una sesión AWS SSO válida:

```bash
aws sso login --profile chernandezl
```

Levanta el API Go:

```bash
cd backend

APP_ENV=dev \
AWS_PROFILE=chernandezl \
CATALOG_TABLE=afrodita-dev-catalog \
ORDERS_TABLE=afrodita-dev-orders \
SYNC_TABLE=afrodita-dev-sync \
MAINSTORE_BASE_URL=https://ec-shop.store \
MAINSTORE_TOKEN_PARAM=/afrodita/dev/mainstore/token \
CULQI_FAKE=true \
CHECKOUT_DRY_RUN=true \
go run ./cmd/api
```

Luego en `frontend/.env`:

```env
API_BASE_URL=http://localhost:8080
PUBLIC_API_BASE_URL=http://localhost:8080
```

y ejecuta `pnpm dev`.

Notas:

- El API local lee el token de la tienda desde SSM.
- Sigue apuntando a `ec-shop.store`; el checkout está en dry-run.
- Sin `PAYMENT_QUEUE_URL`, la confirmación de pago usa el fallback síncrono.
- Las órdenes de prueba se guardan en DynamoDB `afrodita-dev-orders`.

## 4. Build y calidad

```bash
cd frontend
pnpm check
pnpm lint
pnpm test
pnpm build
```

Backend:

```bash
cd backend
go test ./...
go vet ./...
golangci-lint run
```

Infra:

```bash
cd infra
go build ./...

# El synth de infra requiere configuración de despliegue:
# BUDGET_EMAIL, ADMIN_EMAIL, COGNITO_DOMAIN_PREFIX y SESSION_SECRET.
make synth
```

## 5. Problemas comunes

| Problema | Solución |
|---|---|
| 429 al cargar assets | Esperar unos segundos; la cuenta tiene 10 ejecuciones concurrentes. En producción conviene subir la cuota o mover assets a S3. |
| Imágenes lentas | Las imágenes vienen de `ec-shop.store`; revisa la red. |
| Cambio de `.env` no reflejado | Reinicia `pnpm dev`. |
| El checkout redirige al carrito | El carrito está vacío en `localStorage`. Agrega un producto primero. |
| No abre Culqi | En local con `PUBLIC_CULQI_PUBLIC_KEY` vacío se usa el modo fake. |
| Admin no loguea en local | Cognito requiere callbacks configurados; es más fácil probar el admin en `dev`. |
| El admin lanza “SESSION_SECRET is not configured” | Genera un secreto con `openssl rand -hex 32` y ponlo en `frontend/.env`; reinicia `pnpm dev`. |

## 6. Qué no probar en local

- Envío real a SQS (necesita `PAYMENT_QUEUE_URL` y permisos AWS).
- Cobro real de Culqi.
- Correos transaccionales (aún no implementados).
- Webhooks de WhatsApp (servicio futuro).
