# 01 — Arquitectura

> **Estado 2026-12-01:** preview v2 en `https://de8870zdv2cu4.cloudfront.net`; dominio comercial pendiente de cutover. Checkout en dry-run. La UI actual está documentada en `docs/18-ui-storefront.md`.

## 1. Principios

1. **La tienda principal es la fuente de verdad.** Afrodita lee catálogo/inventario y le envía ventas; nunca escribe stock directamente.
2. **Frugal por diseño.** Sin VPC, sin NAT, sin bases de datos con instancia mínima, sin servidores en reposo.
3. **Simple primero.** 1 API Lambda, 1 sync Lambda, 1 confirm Lambda, 3 tablas DynamoDB, 1 cola SQS. Se agrega complejidad solo si un problema real lo exige.
4. **Tests-first e IaC.** Todo cambio tiene test y todo recurso se define en CDK.
5. **Seguridad por defecto.** Secretos en SSM, JWT para admin, validación de webhooks, mínimo privilegio.
6. **SEO como requisito funcional.** SSR, metadatos, JSON-LD, sitemap y rendimiento.

---

## 2. Diagrama

```
                         ┌────────────────────────────┐
   Navegador ───────────▶│         CloudFront         │
                         │  (frontend + imágenes)     │
                         └───────┬──────────┬─────────┘
                                 │          │
                    ┌────────────┘          └───────────────┐
                    ▼                                       ▼
          Lambda Web (SvelteKit SSR)              API Gateway HTTP API
                    │                                       │
                    └───────────────┬───────────────────────┘
                                    ▼
                          Lambda API (Go, chi)
                           │       │        │
                    DynamoDB     SSM      Culqi API
                           ▲
   EventBridge Scheduler ──┴──▶ Lambda Sync ──▶ Tienda principal
                                    │
   Lambda Confirm ◀── SQS ◀─────────┘
        │                    │
        │                    └──▶ DLQ + alarma
        └──▶ Tienda principal

   Admin ──▶ Cognito (JWT) ──▶ API Gateway ──▶ Lambda API
   Navegador ──▶ Fathom (al lanzar; script, sin infraestructura propia)
```

---

## 3. Componentes

| Componente | Servicio | Responsabilidad |
|---|---|---|
| **CDN** | CloudFront | Cachear HTML, assets e imágenes; TLS; headers de seguridad |
| **SSR** | Lambda Web (Node 22 + Lambda Web Adapter) | Renderizar SvelteKit en servidor |
| **API** | API Gateway HTTP API + Lambda Go | Catálogo, checkout, admin, webhooks |
| **Sync** | Lambda Go + EventBridge Scheduler | Pull incremental de catálogo/inventario |
| **Confirm** | Lambda Go + SQS | Confirmar pago/cancelar en la tienda principal |
| **Catálogo** | DynamoDB `catalog` | Productos, variantes, imágenes, marcas, categorías, tags |
| **Órdenes** | DynamoDB `orders` | Órdenes, ítems, idempotencia, estado |
| **Sync state** | DynamoDB `sync` | Cursores, watermark, historial de ejecuciones |
| **Cola** | SQS + DLQ | Eventos de orden y reintentos |
| **Auth** | Cognito User Pool | Login de admin, grupo `admin` |
| **Secretos** | SSM Parameter Store | Claves de Culqi y token de la tienda principal |
| **Observabilidad** | CloudWatch Logs/Alarms | Logs JSON, métricas, alarmas, dashboard |
| **Analytics** | Fathom hosted (al lanzar) | Pageviews y eventos de negocio; costo aparte |
| **DNS/TLS** | Route 53 (opcional) + ACM | Dominio y certificados; DNS puede quedarse en Namecheap |
| **Pagos** | Culqi | Tokenización y cargos |
| **Imágenes** | CloudFront → `ec-shop.store/storage/*` | Cachear imágenes del origen |

---

## 4. Flujos principales

### 4.1 Lectura de catálogo

```
Browser → CloudFront → Lambda SSR (SvelteKit)
                         └─→ API Gateway → Lambda API → DynamoDB
```

- CloudFront cachea HTML 30–60 s y assets de forma agresiva.
- La API responde JSON; el SSR arma metadatos y HTML.
- Las imágenes se sirven desde CloudFront con origen `ec-shop.store`.

### 4.2 Sincronización (pull)

```
EventBridge Scheduler (cada 15 min)
  → Lambda Sync
    → GET /api/v1/sync/{resource}?updated_since=...
    → BatchWriteItem en DynamoDB
    → Guardar watermark y registro de ejecución
```

- Concurrencia reservada 1 para evitar solapamientos.
- Reconciliación completa diaria para detectar borrados.
- Alarma si el último sync exitoso tiene más de 30 min.

### 4.3 Checkout (saga recomendada)

```
1. POST /checkout/prepare
   → GET /sync/inventory?variant_ids=...   (stock y precio reales)
   → valida carrito, envío y totales

2. POST /orders (tienda principal, payment_status=unpaid)
   → reserva atómica de stock

3. Culqi charge (idempotency key = ULID de la orden)

4a. Éxito:
    → POST /orders/{id}/payment (paid)
    → DynamoDB: orden paid + outbox
    → SQS: reconciliar stock local

4b. Fallo:
    → POST /orders/{id}/cancel (restaura stock)
    → DynamoDB: payment_failed
```

### 4.4 Confirmación asíncrona y reintentos

```
API/Checkout → SQS → Lambda Confirm → Tienda principal
                         │
                         ├─ éxito → DynamoDB updated
                         └─ fallo → reintento con backoff → DLQ → alarma
```

- Reintentos con backoff exponencial (SQS visibility timeout).
- DLQ para fallos persistentes.
- Job de reconciliación compara órdenes `paid` locales con el estado remoto.

### 4.5 Admin

```
Admin → Cognito login → JWT → API Gateway JWT Authorizer → Lambda API
```

- Solo lectura: dashboard, inventario, órdenes, sync runs.
- Acciones: reintentar push, cancelar orden, forzar sync.
- Sin edición de catálogo.

### 4.6 Analytics

```
Browser → Fathom script (al lanzar)
```

- Se activa al lanzamiento; no se implementa durante el desarrollo.
- Sin cookies, sin banner.
- Eventos: `view_item`, `add_to_cart`, `begin_checkout`, `purchase`.
- `purchase` también puede dispararse desde la página de gracias.

---

## 5. Entornos

| Entorno | Propósito | Despliegue | Datos | Retención de logs |
|---|---|---|---|---|
| **dev** | Desarrollo, E2E, demos | Automático desde `main` | Sintéticos + sync real de solo lectura | 7 días |
| **prod** | Producción | Manual con aprobación | Reales | 14 días |

- No se crea un entorno `staging` para ahorrar costo; `dev` cumple ese rol.
- Los recursos de `dev` pueden destruirse y recrearse.
- `prod` tiene `RemovalPolicy.RETAIN` y PITR en DynamoDB.

---

## 6. Requisitos no funcionales

| Categoría | Requisito |
|---|---|
| **Disponibilidad** | 99.9% apoyada en servicios gestionados |
| **Latencia API** | p95 < 500 ms |
| **TTFB SSR** | < 800 ms (cacheado por CloudFront) |
| **Core Web Vitals** | LCP < 2.5 s, CLS < 0.1, INP < 200 ms |
| **Sync** | Incremental ≤ 15 min; reconciliación diaria |
| **Durabilidad** | DynamoDB PITR 35 días en prod |
| **RTO/RPO** | RTO < 1 h; RPO < 5 min |
| **Seguridad** | TLS, JWT admin, secretos en SSM, mínimo privilegio |
| **Observabilidad** | Logs JSON, alarmas, dashboard, DLQ |
| **Costo** | ≤ $3/mes AWS con 0 tráfico; presupuesto con alarma |
| **Mantenibilidad** | Cobertura ≥ 80% en dominio; lint y format en CI |

---

## 7. Estructura del monorepo

```
afrodita-joyeria-v2/
├── backend/
│   ├── cmd/api/          # Lambda API
│   ├── cmd/sync/         # Lambda sync
│   ├── cmd/confirm/      # Lambda consumidor SQS
│   ├── cmd/seed/         # datos de prueba locales
│   ├── internal/
│   │   ├── catalog/
│   │   ├── inventory/
│   │   ├── orders/
│   │   ├── payments/
│   │   ├── mainstore/
│   │   ├── dynamo/
│   │   └── platform/
│   └── go.mod
├── frontend/
│   ├── src/routes/
│   ├── src/lib/
│   ├── static/
│   └── package.json
├── infra/
│   ├── cmd/app/
│   └── internal/stacks/
├── docs/
└── .github/workflows/
```

---

## 8. Alternativas descartadas

| Alternativa | Por qué no |
|---|---|
| **ECS/Fargate/App Runner** | Costo fijo mensual aunque no haya tráfico |
| **Aurora Serverless v2** | ACU mínimo ~$43/mes; sobredimensionado para 0 tráfico |
| **RDS** | Instancia fija + VPC + backups; viola el principio frugal |
| **OpenSearch** | >$300/mes; el catálogo es pequeño |
| **ElastiCache** | Costo fijo; DynamoDB on-demand ya es rápido |
| **NAT Gateway** | ~$32/mes; los Lambdas no necesitan VPC |
| **Step Functions** | Overkill para una sola saga; SQS + estado en DynamoDB basta |
| **Microservicios** | Complejidad operativa sin beneficio a esta escala |
| **Amplify SSR** | Más caro y menos control que S3/CloudFront + Lambda |
| **Cognito para clientes** | Checkout invitado; no se necesita |
| **WAF** | $5+/mes; se puede agregar después si hay abuso |

---

## 9. Límites de seguridad

| Superficie | Acceso |
|---|---|
| Catálogo/producto | Público, solo lectura |
| Checkout | Público, con rate limit y validación server-side |
| Webhook Culqi | Público, con validación de firma/secreto |
| Admin | JWT Cognito, grupo `admin` |
| Sync/Confirm | Sin endpoint público; invocados por Scheduler/SQS |
| Secretos | SSM SecureString; nunca en frontend ni en el repo |
| DynamoDB/S3 | Solo IAM de las Lambdas; sin acceso público |

---

## 10. Guardrails de costo

- **AWS Budgets** con alertas al 50%, 80% y 100% de $5/mes.
- Sin NAT, RDS, OpenSearch, WAF ni instancias.
- Logs con retención corta (7 días en dev, 14 en prod).
- CloudFront cachea agresivamente para reducir invocaciones.
- DynamoDB on-demand; sin capacidad provisionada.
- Alarmas de anomalías de gasto (opcional).
- Revisión mensual de Cost Explorer en `docs/11-costos-y-star.md`.
- Fathom se activa solo al lanzamiento; no se incluye en el costo de infraestructura.
