# 05 — Desarrollo, CI/CD y despliegue

> Local, tests, workflows, variables y deploy. Última actualización: 2026-12-06.

## 1. Requisitos

- Node 22 y pnpm 10.
- Go 1.27 (backend e infra).
- AWS SSO opcional para el stack completo local (`aws sso login --profile chernandezl`).
- Docker solo si se construye la imagen del storefront.

## 2. Solo frontend (recomendado para UI)

```bash
cd frontend
pnpm install
cp .env.example .env
pnpm dev
```

`frontend/.env`:

```env
API_BASE_URL=https://deqifh3xn5.execute-api.us-east-1.amazonaws.com
PUBLIC_API_BASE_URL=https://deqifh3xn5.execute-api.us-east-1.amazonaws.com
PUBLIC_SITE_URL=http://localhost:5173
PUBLIC_CULQI_PUBLIC_KEY=pk_test_...
PUBLIC_CHECKOUT_DRY_RUN=true
SESSION_SECRET=<openssl rand -hex 32>
```

El storefront público funciona sin `SESSION_SECRET`; `/admin` sí lo necesita. El modo dry-run no
cobra ni reserva stock. Si cambias variables `PUBLIC_*`, reinicia `pnpm dev`.

## 3. Stack completo local (opcional)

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

Luego apunta `API_BASE_URL` y `PUBLIC_API_BASE_URL` a `http://localhost:8080` y ejecuta `pnpm dev`.
Sin `PAYMENT_QUEUE_URL`, la confirmación usa el fallback síncrono.

## 4. Calidad

```bash
cd frontend && pnpm check && pnpm lint && pnpm test && pnpm build

cd backend && go test ./... && go vet ./... && golangci-lint run

cd infra && go build ./...
```

`cdk synth` requiere `BUDGET_EMAIL`, `ADMIN_EMAIL`, `COGNITO_DOMAIN_PREFIX`, `SESSION_SECRET` y
`CERTIFICATE_ARN`. No uses valores reales en local si solo vas a sintetizar.

### 4.1 Load test (opcional)

No ejecutar contra pagos reales. Usar el entorno dry-run o una cuenta de prueba.

```js
// load-test.js — k6
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '1m', target: 20 },
    { duration: '3m', target: 50 },
    { duration: '1m', target: 0 }
  ],
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<1500']
  }
};

const BASE = __ENV.API_URL;

export default function () {
  check(http.get(`${BASE}/health`), { health: (r) => r.status === 200 });
  check(http.get(`${BASE}/v1/products?limit=24`), { products: (r) => r.status === 200 });
  sleep(1);
}
```

```bash
k6 run -e API_URL=https://deqifh3xn5.execute-api.us-east-1.amazonaws.com load-test.js
```

Criterios: `http_req_failed < 1 %`, p95 < 1,5 s, `api-throttles` en 0 y sin crecimiento sostenido de
la cola de checkout.

## 5. CI/CD

| Workflow | Cuándo | Qué hace |
|---|---|---|
| `backend.yml` | push/PR con cambios en `backend/**` | gofmt, vet, lint, tests y build |
| `frontend.yml` | push/PR con cambios en `frontend/**` | lint, check, test y build |
| `infra.yml` | push/PR con cambios en `infra/**`, `backend/**`, `frontend/**` | synth en PR; deploy a `dev` al mergear a `main` |
| `infra-diff.yml` | manual | `cdk diff` con el rol acotado |

- OIDC: GitHub asume `SCOPED_DEPLOY_ROLE_ARN` (fallback `AWS_ROLE_ARN`); sin access keys.
- El deploy construye backend + assets del frontend y ejecuta `cdk deploy web` y luego `cdk deploy --all`.
- `main` tiene required checks; preferir PR y evitar el push directo.
- Cambios solo de documentación no despliegan.

## 6. Variables y secretos

GitHub Variables:

- `SCOPED_DEPLOY_ROLE_ARN`, `AWS_ROLE_ARN` (break-glass), `AWS_REGION`.
- `BUDGET_EMAIL`, `ADMIN_EMAIL`, `COGNITO_DOMAIN_PREFIX`.
- `DOMAIN_NAME`, `CERTIFICATE_ARN`, `FATHOM_SITE_ID`.
- `CULQI_FAKE`, `CULQI_PUBLIC_KEY`, `CHECKOUT_DRY_RUN`.
- `WAF_ENABLED` (`false` por costo).

GitHub Secrets:

- `SESSION_SECRET`.

SSM (`/afrodita/dev/...`):

- `mainstore/token`, `mainstore/brand-id`.
- `culqi/secret-key`.
- `ecshop/webhook-secret`, `ecshop/complaints-token`.

Regla de oro: todo lo que empieza con `PUBLIC_` se expone al navegador. Nunca pongas secretos ahí.
No commitees `.env`, correos personales, IDs de cuenta ni claves.

## 7. Deploy y rollback

- Deploy normal: merge a `main` → workflow `Infra`.
- Deploy manual: `workflow_dispatch` del workflow `Infra`.
- Diff previo: `workflow_dispatch` de `Infra Diff`.
- Rollback de aplicación: revertir el commit y volver a mergear; el deploy es declarativo.
- Rollback de pago: `CHECKOUT_DRY_RUN=true` + `CULQI_FAKE=true` y desplegar.
- DNS: no cambiar sin ventana y confirmación.

## 8. Problemas comunes

| Problema | Solución |
|---|---|
| 429 al cargar assets | Cuota de Lambda; ya está en 1.000 y los assets van por S3 |
| Imágenes lentas | Vienen de `ec-shop.store`; revisar red/cache |
| Cambio de `.env` no reflejado | Reiniciar `pnpm dev` |
| Checkout redirige al carrito | El carrito está vacío en `localStorage` |
| Culqi no abre | En local, `PUBLIC_CULQI_PUBLIC_KEY` vacío usa modo fake |
| Admin no loguea en local | Cognito requiere callbacks; probar en `dev` |
| `SESSION_SECRET is not configured` | Generar con `openssl rand -hex 32` y reiniciar |

## 9. Reglas para agentes

1. Leer `PROGRESS.md`, `docs/README.md`, `docs/06-roadmap.md` y este documento.
2. Revisar `git status`, `git log --oneline -5` y la rama actual.
3. No cambiar DNS, pagos reales, WAF ni callbacks sin confirmación.
4. No ejecutar `cdk destroy`, deploys manuales ni acciones destructivas sin confirmación.
5. No escribir secretos, correos ni IDs de cuenta en el repo ni en el chat.
6. Verificar con los comandos de la sección 4 antes de cerrar.
7. Preferir PR; no reintroducir `.agents/`, `skills-lock.json` ni herramientas de agentes.
