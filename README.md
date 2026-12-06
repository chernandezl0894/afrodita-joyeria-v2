# Afrodita Joyería v2

<p>
  <a href="https://afrodita-joyeria.com/"><img alt="Tienda" src="https://img.shields.io/badge/tienda-afrodita--joyeria.com-1f2937?style=flat-square"></a>
  <a href="https://de8870zdv2cu4.cloudfront.net"><img alt="Preview AWS" src="https://img.shields.io/badge/preview-AWS_CloudFront-FF9900?style=flat-square"></a>
  <a href="https://svelte.dev"><img alt="SvelteKit" src="https://img.shields.io/badge/SvelteKit-FF3E00?logo=svelte&logoColor=white&style=flat-square"></a>
  <a href="https://www.typescriptlang.org/"><img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white&style=flat-square"></a>
  <a href="https://tailwindcss.com/"><img alt="Tailwind CSS" src="https://img.shields.io/badge/Tailwind_CSS-06B6D4?logo=tailwindcss&logoColor=white&style=flat-square"></a>
  <a href="https://vite.dev/"><img alt="Vite" src="https://img.shields.io/badge/Vite-646CFF?logo=vite&logoColor=white&style=flat-square"></a>
  <a href="https://go.dev/"><img alt="Go" src="https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white&style=flat-square"></a>
  <a href="https://aws.amazon.com/lambda/"><img alt="AWS Lambda" src="https://img.shields.io/badge/AWS_Lambda-FF9900?logo=awslambda&logoColor=white&style=flat-square"></a>
  <a href="https://aws.amazon.com/dynamodb/"><img alt="Amazon DynamoDB" src="https://img.shields.io/badge/DynamoDB-4053D6?logo=amazondynamodb&logoColor=white&style=flat-square"></a>
  <a href="https://aws.amazon.com/api-gateway/"><img alt="API Gateway" src="https://img.shields.io/badge/API_Gateway-FF4F8B?logo=amazonapigateway&logoColor=white&style=flat-square"></a>
  <a href="https://aws.amazon.com/cdk/"><img alt="AWS CDK" src="https://img.shields.io/badge/AWS_CDK-2D27FF?logo=amazonaws&logoColor=white&style=flat-square"></a>
  <a href="https://github.com/features/actions"><img alt="GitHub Actions" src="https://img.shields.io/badge/GitHub_Actions-2088FF?logo=githubactions&logoColor=white&style=flat-square"></a>
  <a href="https://pnpm.io/"><img alt="pnpm" src="https://img.shields.io/badge/pnpm-F69220?logo=pnpm&logoColor=white&style=flat-square"></a>
</p>

**Tienda:** [afrodita-joyeria.com](https://afrodita-joyeria.com/) · **Preview de la v2 en AWS:** [de8870zdv2cu4.cloudfront.net](https://de8870zdv2cu4.cloudfront.net)

Tienda de joyería fina en Perú. Este repositorio contiene el storefront propio, la API y la infraestructura serverless que reemplazan la tienda sobre VPS por una plataforma en AWS, manteniendo la sincronización con la tienda principal `ec-shop.store`.

> **Estado:** v2 en producción en `afrodita-joyeria.com`. Storefront, catálogo, carrito, checkout con Culqi live + 3DS y estados de carga, reseñas, admin de solo lectura con reintento de `sync_failed`, reembolsos sincronizados con EC Shop, Libro de Reclamaciones, Fathom con moneda `PEN`, Search Console, hardening operativo y SEO técnico con imágenes WebP responsive activos. Pendiente: correos propios con SES y activación de reseñas de producto.

---

## Por qué existe este proyecto (STAR)

### Situación

La tienda operaba sobre un VPS tradicional (Hostinger, ~€132/año) con un storefront Laravel y una tienda principal externa. Ese esquema implicaba una cuota fija, administración de servidor, parches de sistema operativo, backups, TLS y escalado manual. Además, el catálogo, el stock y los pedidos viven en `ec-shop.store`, así que cualquier storefront propio debía integrarse con esa fuente de verdad sin duplicar la operación.

### Tarea

Construir una tienda propia que:

- mantuviera sincronizados catálogo, variantes, stock y pedidos con `ec-shop.store`;
- ofreciera una experiencia de compra rápida, con checkout invitado y pagos con Culqi;
- redujera el costo fijo y la complejidad operativa de administrar un VPS;
- permitiera desplegar con confianza, observar errores y controlar el gasto;
- funcionara como un caso real de portafolio, con decisiones documentadas y calidad de producción.

### Acción

- **Frontend:** SvelteKit 3 + Svelte 5 con SSR en Lambda, servido por CloudFront. SEO con metadatos, canonical, JSON-LD, sitemap y `robots.txt`.
- **Backend:** servicios Go en Lambda sobre API Gateway HTTP API para catálogo, checkout, admin, sync y confirmación asíncrona de pagos.
- **Datos:** DynamoDB on-demand para catálogo, órdenes y estado de sincronización.
- **Pagos:** Culqi con tokenización en el frontend y cargo desde el backend; confirmación asíncrona con SQS + DLQ.
- **Admin:** Cognito User Pool con grupo `admin`, sesión segura en cookie y API protegida con JWT Authorizer.
- **Infraestructura:** AWS CDK en Go; secretos en SSM Parameter Store; presupuesto y alarmas; despliegue con GitHub Actions y OIDC, sin claves AWS estáticas.
- **Calidad:** tests de frontend y backend, ESLint, Prettier, `svelte-check`, `golangci-lint`, `go vet` y builds verificados en CI.

### Resultado

- v2 desplegada en AWS y actualizada automáticamente en cada merge a `main`.
- Sin servidores que administrar: Lambda, DynamoDB, API Gateway, CloudFront, Cognito y SQS son servicios gestionados.
- Despliegues reproducibles con CDK y CI/CD; el VPS deja de ser parte del camino crítico una vez completado el cutover de DNS.
- Costo variable por uso, con presupuesto y alarmas, en lugar de una cuota fija de VPS.
- Storefront con colecciones, ficha de producto, reseñas, carrito, checkout y confirmación; admin de solo lectura para inventario, órdenes y sync, con reintento manual de `sync_failed`.
- Catálogo, stock y pedidos integrados con `ec-shop.store`.
- Pagos reales con Culqi, 3DS y reembolsos sincronizados desde EC Shop.
- Fathom para analytics y eventos de ecommerce.

**Pendiente para cerrar el reemplazo:** correos propios con SES, reseñas de producto y validación de Rich Results tras el deploy.

### VPS tradicional vs. esta arquitectura

| Aspecto | VPS tradicional | Afrodita v2 |
| --- | --- | --- |
| Capacidad | máquina fija | escala automática por servicio |
| Despliegue | acceso al servidor o scripts | merge a `main` → CI/CD → CDK |
| Mantenimiento | SO, parches, backups, TLS | servicios gestionados |
| Costo | cuota fija anual | pago por uso + presupuesto con alertas |
| Secretos | archivos o variables del servidor | SSM Parameter Store + OIDC |
| Rollback | manual | infraestructura declarativa y despliegues versionados |

---

## Arquitectura

```text
Navegador
   │
   ├── CloudFront ──► SvelteKit SSR (Lambda)
   │                        │
   │                        └── API Gateway HTTP API
   │                               ├── Go: catálogo, checkout, admin
   │                               ├── DynamoDB: catalog / orders / sync
   │                               ├── Cognito: admin
   │                               ├── SQS + DLQ: confirmación de pago
   │                               └── Culqi: cobro
   │
   └── imágenes desde ec-shop.store (cacheadas en CloudFront)

GitHub Actions (OIDC) ──► AWS CDK ──► Lambda, API, DynamoDB, CloudFront, Cognito, SQS
```

- El **sync** corre cada 15 minutos y reconcilia el catálogo de la tienda principal con DynamoDB.
- El **checkout** reserva stock, tokeniza el pago con Culqi y confirma la orden mediante un worker idempotente.
- La **API admin** valida el JWT de Cognito y el grupo `admin`; el panel es de solo lectura.
- Las **imágenes** se sirven por CloudFront con cache agresivo.

## Operación y fiabilidad

- **DLQ de pagos:** `backend/cmd/replay-dlq` reenvía mensajes a la cola principal con `-dry-run` y `-limit`.
- **Reconciliación:** la Lambda de cleanup reintenta cada hora las órdenes `sync_failed` con el `culqiChargeId`.
- **Limpieza:** cancela órdenes `pending_payment`/`reserved` abandonadas cada hora.
- **Observabilidad:** alarmas de API, worker, sync, DLQ y antigüedad de cola; logs JSON con 14 días de retención; PITR en DynamoDB.
- **Borde:** rate limiting de 50 req/s, headers de seguridad en CloudFront e IAM de despliegue acotado.

Ver el [runbook de operaciones](docs/13-runbook-operaciones.md) y [DLQ/reconciliación](docs/25-dlq-reconciliacion.md).

## Stack

| Capa | Tecnología |
| --- | --- |
| Storefront | SvelteKit 3, Svelte 5, TypeScript, Tailwind CSS 4, Vite 8 |
| API | Go, `chi`, AWS SDK v2, Lambda `provided.al2023` ARM64 |
| Datos | DynamoDB on-demand |
| Autenticación | Cognito User Pool + JWT Authorizer |
| Mensajería | SQS + DLQ |
| Pagos | Culqi |
| Infraestructura | AWS CDK en Go |
| CI/CD | GitHub Actions + OIDC |
| Paquetes | pnpm |

---

## Estructura del monorepo

```text
afrodita-joyeria-v2/
├── frontend/    # SvelteKit: storefront, carrito, checkout, admin
├── backend/     # Go: API, sync, worker de confirmación
├── infra/       # AWS CDK en Go
├── docs/        # arquitectura, ADRs, contratos, costos, runbook
├── .github/     # workflows de calidad y despliegue
└── README.md
```

## Seguridad y datos sensibles

- `.env` está fuera de Git; solo se versiona `frontend/.env.example` con placeholders.
- Los secretos de `ec-shop.store`, Culqi y sesión viven en SSM Parameter Store o en variables del entorno de despliegue.
- GitHub Actions usa OIDC y roles de AWS; no hay access keys estáticas en el repositorio.
- La llave pública de Culqi puede vivir en el frontend; el secreto de cargo nunca sale del backend.
- Auditoría del árbol versionado: no se encontraron claves privadas, tokens reales ni credenciales de AWS.

---

## Documentación

- [Índice completo de documentación](docs/README.md)
- [Contexto, objetivos y alcance](docs/00-contexto-y-objetivos.md)
- [Arquitectura y flujos](docs/01-arquitectura.md)
- [Decisiones de arquitectura (ADRs)](docs/02-adr.md)
- [Contratos con la tienda principal](docs/03-contratos-tienda-principal.md)
- [Costos y narrativa STAR](docs/11-costos-y-star.md)
- [Estado actual de la UI](docs/18-ui-storefront.md)
- [Prompt para continuar en otra sesión](docs/16-prompt-continuacion.md)
- [Desarrollo local](docs/17-dev-local.md)
- [Runbook de operaciones](docs/13-runbook-operaciones.md)
- [Logs en vivo](docs/22-logs-en-vivo.md)
- [Hardening de producción](docs/24-hardening-produccion.md)
- [DLQ y reconciliación](docs/25-dlq-reconciliacion.md)
- [SEO, etiquetas e imágenes](docs/26-seo-y-performance.md)
- [Estado y pendientes](PROGRESS.md)

---

## Qué es y cómo se usa

**Afrodita Joyería v2** es una tienda online de joyería fina: catálogo por colecciones, piezas destacadas, ficha de producto con variantes, reseñas, carrito persistente, checkout invitado y confirmación de pedido. No hay cuentas de clientes; el acceso autenticado es solo para administración.

### Comprar

1. Entra a [afrodita-joyeria.com](https://afrodita-joyeria.com/) o al [preview de la v2](https://de8870zdv2cu4.cloudfront.net).
2. Explora una colección o abre una pieza para elegir color y talla.
3. Agrega al carrito y continúa al checkout.
4. Completa el contacto, la dirección y el pago; recibirás la confirmación del pedido.

### Administrar

El panel vive en `/admin` y requiere Cognito con el grupo `admin`. Permite revisar productos, variantes, stock, órdenes y el estado del sync; está pensado como panel de solo lectura.

### Desarrollo local

```bash
git clone https://github.com/chernandezl0894/afrodita-joyeria-v2.git
cd afrodita-joyeria-v2/frontend
cp .env.example .env
pnpm install
pnpm dev
```

El storefront queda en `http://localhost:5173`. Para ver catálogo y checkout necesitas la API local o apuntar `API_BASE_URL` y `PUBLIC_API_BASE_URL` al entorno de desarrollo; los pasos completos están en [docs/17-dev-local.md](docs/17-dev-local.md).

Para el panel admin, genera un `SESSION_SECRET` fuerte con `openssl rand -hex 32` y agrégalo a `.env`; el valor de ejemplo es rechazado.

Comprobaciones habituales:

```bash
pnpm check
pnpm test
pnpm build

cd ../backend && go test ./...
# El synth de infra requiere BUDGET_EMAIL, ADMIN_EMAIL, COGNITO_DOMAIN_PREFIX y SESSION_SECRET.
cd ../infra && npx aws-cdk synth
```

En producción `CHECKOUT_DRY_RUN=false` y se usan llaves live de Culqi. En local, con la llave pública vacía se usa el modo fake y no se realizan cobros.
