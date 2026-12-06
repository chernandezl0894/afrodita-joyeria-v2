# 28 — Observabilidad y load test

> Actualizado: 2026-12-06. Cubre dashboards, access logs, alarmas y el load test del checkout.

## 1. Dashboards

| Dashboard | Qué muestra |
|---|---|
| `afrodita-dev-api` | 5xx/4xx, latencia p50/p99, errores y throttles de la Lambda API |
| `afrodita-dev-checkout` | profundidad de cola/DLQ, antigüedad del mensaje más viejo, errores/invocaciones del worker |
| `afrodita-dev-web` | errores/invocaciones del SSR y tasas 4xx/5xx de CloudFront |

## 2. Access logs del API

- Log group: `/aws/apigateway/afrodita-dev-api-access`.
- Retención: 14 días.
- Campos: `requestId`, `ip`, `requestTime`, `httpMethod`, `routeKey`, `path`, `status`,
  `integrationStatus`, `integrationLatency`, `responseLatency`, `userAgent`, `errorMessage`.

Ejemplo para ver los 5xx con su ruta:

```bash
aws logs filter-log-events \
  --log-group-name /aws/apigateway/afrodita-dev-api-access \
  --filter-pattern '{ $.status = 5* }' \
  --max-items 50
```

## 3. Alarmas activas

- `api-5xx`: ≥ 10 en 2 de 3 ventanas de 5 min.
- `api-throttles`: ≥ 1 throttle en 5 min.
- `api-latency`: p99 ≥ 8 s en 2 de 3 ventanas.
- `api-errors`, `web-errors`, `checkout-worker-errors`, `sync-errors`: ≥ 1 error en 5 min.
- `web-5xx`: CloudFront 5xx ≥ 1 % en 2 de 3 ventanas.
- `checkout-dlq` ≥ 1, `checkout-queue-age` > 5 min, `sync-stale` > 30 min.

## 4. Error tracking externo (pendiente)

Los logs ya son JSON con `request_id`, `order_id` y `error`. Para Sentry/Bugsnag:

1. Crear el proyecto y obtener el DSN.
2. Añadir `SENTRY_DSN` como GitHub Variable/Secret.
3. Inicializar el SDK en `backend/cmd/api` y `backend/cmd/worker`.
4. Enviar solo errores 5xx/panics, no datos personales ni payloads de pago.

Mientras no exista Sentry, usar CloudWatch Logs Insights:

```sql
fields @timestamp, level, msg, request_id, order_id, error
| filter level = "ERROR"
| sort @timestamp desc
| limit 50
```

## 5. Load test (k6)

Objetivo: validar que el checkout y el worker aguantan un pico razonable sin 5xx ni throttles.
**No ejecutar contra producción con pagos reales.** Usar el entorno dry-run o una cuenta de prueba.

Script base (`load-test.js`):

```js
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
  const health = http.get(`${BASE}/health`);
  check(health, { 'health 200': (r) => r.status === 200 });

  const products = http.get(`${BASE}/v1/products?limit=24`);
  check(products, { 'products 200': (r) => r.status === 200 });

  sleep(1);
}
```

Ejecución:

```bash
k6 run -e API_URL=https://deqifh3xn5.execute-api.us-east-1.amazonaws.com load-test.js
```

Criterios:

- `http_req_failed < 1 %`.
- p95 < 1,5 s para catálogo.
- `api-throttles` en 0 durante la prueba.
- Sin crecimiento sostenido de la cola de checkout.

## 6. Revisión post-deploy

1. Abrir los 3 dashboards y confirmar métricas.
2. Revisar `api-5xx`, `api-throttles` y `web-5xx` en las primeras 24 h.
3. Validar Rich Results de un producto en Search Console.
4. Revisar que `/_app/*` responde desde S3 (cabecera `x-cache` de CloudFront y origen S3).
