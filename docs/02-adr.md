# 02 — Decisiones de arquitectura (ADRs)

Cada decisión sigue el formato: **Contexto → Decisión → Consecuencias → Alternativas descartadas**.

---

## ADR-001 — Serverless en AWS en lugar de VPS

**Contexto:** La tienda actual corre en un VPS Hostinger KVM 1 (€131.88/año, contrato anual confirmado). Tiene base de datos y Redis en el mismo servidor, sin backups ni monitoreo contratados, y 0 tráfico inicial.

**Decisión:** Migrar a servicios serverless gestionados: Lambda, API Gateway HTTP API, DynamoDB, S3, CloudFront, SQS, EventBridge Scheduler, Cognito.

**Consecuencias:**

- Costo en reposo cercano a cero.
- Sin parches de sistema operativo ni capacidad provisionada.
- Escala automáticamente si algún día hay tráfico.
- Cold starts (mitigables con Go y cache de CloudFront).
- Mayor dependencia de AWS (vendor lock-in moderado).
- La seguridad y el monitoreo se diseñan desde el inicio, no se “agregan después”.

**Alternativas descartadas:**

- Mantener el VPS: costo fijo y mantenimiento.
- ECS/Fargate/App Runner: costo fijo mensual.
- Amplify Hosting: más caro y menos control.

---

## ADR-002 — DynamoDB on-demand en lugar de base de datos relacional

**Contexto:** Catálogo pequeño (cientos a pocos miles de productos), 0 tráfico, accesos por clave (producto, variante, SKU, orden), sin reportes analíticos complejos.

**Decisión:** DynamoDB on-demand con 3 tablas: `catalog`, `orders`, `sync`.

**Consecuencias:**

- Sin instancia mínima ni VPC.
- Lecturas/escrituras por clave muy rápidas y baratas.
- Requiere diseñar patrones de acceso antes de codificar.
- No hay `JOIN` ni búsqueda full-text; se resuelve con GSIs o filtrado en Lambda.
- Transacciones (`TransactWriteItems`) disponibles para órdenes + idempotencia.

**Alternativas descartadas:**

- Aurora Serverless v2: ACU mínimo ~$43/mes.
- RDS: instancia fija + VPC.
- Postgres en Neon/Supabase: buena opción, pero agrega un proveedor y no demuestra modelado NoSQL.
- SQLite en Lambda: no apto para escrituras concurrentes ni estado compartido.

---

## ADR-003 — Sync pull + saga de reserva para evitar sobreventa

**Contexto:** El stock cambia en la tienda principal (incluidas ventas por otros canales). Un cache de 15 min puede quedar desactualizado. La tienda principal ya descuenta stock de forma atómica al crear una orden y lo restaura al cancelarla.

**Decisión:**

1. Sync incremental cada 15 min + reconciliación diaria.
2. Antes de cobrar, consultar stock real por variante.
3. Crear la orden en la tienda principal como `unpaid` (reserva atómica).
4. Cobrar en Culqi.
5. Confirmar pago; si falla el cobro, cancelar para restaurar stock.

**Consecuencias:**

- No se sobrevende.
- Si el usuario abandona el pago, la orden queda `unpaid` y debe expirar/cancelarse (job de limpieza).
- Requiere 2 endpoints nuevos en la tienda principal (ver `03-contratos-tienda-principal.md`).
- La saga tiene compensación explícita (cancelar).

**Alternativas descartadas:**

- Cobrar primero y reembolsar si no hay stock: peor experiencia y más riesgo.
- Reservas con TTL en la tienda principal: más complejo; la orden `unpaid` ya reserva.
- Confiar solo en el cache: riesgo de sobreventa.

---

## ADR-004 — SSR con SvelteKit en lugar de sitio estático

**Contexto:** El SEO es prioritario. Los productos cambian una vez al día, pero los precios y el stock deben mostrarse frescos. El tráfico inicial es 0.

**Decisión:** SvelteKit con SSR en Lambda (Node 22 + Lambda Web Adapter) detrás de CloudFront, con cache corto de HTML.

**Consecuencias:**

- Metadatos y JSON-LD siempre actualizados.
- Mejor indexación y experiencia.
- Un componente más (Lambda Web) y cold starts.
- CloudFront absorbe la mayor parte del tráfico.

**Alternativas descartadas:**

- `adapter-static` + prerender: excelente costo, pero requiere rebuild ante cada cambio de catálogo y complica el stock en tiempo real.
- SPA pura: mal SEO.
- Next.js: el usuario prefiere SvelteKit.

---

## ADR-005 — Checkout invitado; Cognito solo para admin

**Contexto:** Tienda pequeña, sin necesidad de cuentas de cliente. El admin necesita autenticación.

**Decisión:**

- Compradores: checkout invitado, sin registro.
- Admin: Cognito User Pool con grupo `admin`, JWT Authorizer en API Gateway.
- Consulta de orden por token público (UUID/ULID aleatorio) y email.

**Consecuencias:**

- Menos fricción y menos código.
- Menos datos personales almacenados.
- Cognito gratis hasta 50k MAU.
- Si más adelante se quieren cuentas, se agrega sin rediseñar.

**Alternativas descartadas:**

- Cognito para clientes desde el inicio: complejidad innecesaria.
- Auth propia con contraseñas: riesgo de seguridad.
- Basic Auth para admin: válido para una persona, pero no demuestra RBAC ni JWT.

---

## ADR-006 — Fathom hosted para analytics

**Contexto:** Se quiere analytics simple, sin cookies ni banner, con bajo mantenimiento. La tienda está en etapa inicial y se decide no asumir el costo hasta el lanzamiento.

**Decisión:** Fathom Analytics hosted (`usefathom.com`), script + eventos personalizados, **se activa al lanzamiento**.

**Consecuencias:**

- Sin infraestructura propia.
- Sin banner de cookies (cookieless).
- Costo ~$15/mes, asumido al lanzar y **excluido de la comparación de infraestructura** (se pagaría con cualquier arquitectura).
- Menos control sobre los datos que con una solución self-hosted.
- Durante el desarrollo no se implementa; queda como paso de la Fase 8.

**Alternativas descartadas:**

- Umami self-hosted: casi gratis, pero más infraestructura y mantenimiento.
- PostHog: potente, pero más pesado y con free tier que puede cambiar.
- CloudWatch RUM: no orientado a negocio.
- Google Analytics: cookies y consentimiento.

---

## ADR-007 — CDK en Go + GitHub Actions con OIDC

**Contexto:** El backend es Go. Se quiere infraestructura reproducible, sin secretos estáticos y con calidad desde el inicio.

**Decisión:**

- AWS CDK v2 en Go para todos los stacks.
- GitHub Actions con OIDC para asumir un rol IAM.
- `golangci-lint`, `go test -race`, `svelte-check`, ESLint, Prettier, Vitest y Playwright en CI.

**Consecuencias:**

- Un solo lenguaje para backend e infraestructura.
- CDK en Go es más verboso que TypeScript y tiene menos ejemplos; se compensa con documentación.
- OIDC elimina claves de larga duración.
- El pipeline es parte del portafolio.

**Alternativas descartadas:**

- CDK en TypeScript: mejor ecosistema, pero dos lenguajes.
- Terraform: válido, pero el usuario quiere CDK/Go.
- SAM: excelente para Lambdas, pero menos control sobre CloudFront/Route 53.
- Despliegue manual: no reproducible.

---

## ADR-008 — SQS + DLQ para eventos de orden

**Contexto:** La confirmación de pago y la reconciliación con la tienda principal pueden fallar por red, timeout o errores 5xx. No se quiere perder la venta ni bloquear al usuario.

**Decisión:** Outbox local + SQS + DLQ, con reintentos y alarma.

**Consecuencias:**

- Desacopla el checkout de la disponibilidad de la tienda principal.
- Reintentos automáticos con backoff.
- Mensajes persistentes en DLQ para análisis y replay.
- Un componente más que monitorear.

**Alternativas descartadas:**

- Llamada síncrona con retry en el request: bloquea al usuario y puede perder eventos si el Lambda muere.
- Step Functions: overkill para un solo flujo.
- EventBridge: útil, pero SQS encaja mejor como cola de trabajo.

---

## ADR-009 — Imágenes vía CloudFront desde la tienda principal

**Contexto:** La tienda principal ya expone imágenes absolutas con tamaños generados (`MEDIA_PUBLIC_BASE_URL=https://ec-shop.store`). Copiarlas a S3 agrega un pipeline y costo de almacenamiento.

**Decisión:** CloudFront con un behavior `/storage/*` cuyo origen es `ec-shop.store`, cache largo.

**Consecuencias:**

- Sin duplicar imágenes.
- CDN y cache gratis/baratos.
- Dependencia de la disponibilidad del origen para imágenes.
- Si el origen bloquea hotlinking, habría que copiar a S3 (plan B documentado).

**Alternativas descartadas:**

- Copiar imágenes a S3 durante el sync: más costo y complejidad.
- Servir directamente desde el origen: sin CDN, más lento.

---

## ADR-010 — Monorepo

**Contexto:** Backend, frontend e infraestructura evolucionan juntos y comparten contratos. El proyecto es de una sola persona y busca demostrar end-to-end.

**Decisión:** Monorepo con `backend/`, `frontend/`, `infra/`, `docs/` y `.github/`.

**Consecuencias:**

- Un solo PR puede cambiar API, UI e infraestructura de forma coherente.
- CI con filtros por ruta.
- Mayor tamaño de repo.
- Se puede dividir en el futuro si crece el equipo.

**Alternativas descartadas:**

- Polyrepo: más fricción para un solo desarrollador.
- Monolito con carpetas mezcladas: menos claridad.
