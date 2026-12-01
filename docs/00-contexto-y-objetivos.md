# 00 — Contexto y objetivos

> **Estado 2026-12-01:** la v2 está desplegada en AWS y la UI del storefront está completa. El dominio comercial sigue en el stack anterior hasta el cutover. Ver `PROGRESS.md`, `README.md` y `docs/18-ui-storefront.md`.

## 1. Situación actual

Afrodita Joyería es una marca pequeña que vende joyería en Perú. Hoy tiene dos sistemas:

| Sistema | Rol | Tecnología | Estado |
|---|---|---|---|
| **Tienda principal** (`ec-shop.store`) | Fuente de verdad del catálogo, stock y órdenes | Laravel + Inertia + Vue | En producción, se mantiene |
| **Tienda Afrodita** (`afrodita-joyeria.com`) | Storefront de la marca + admin de solo lectura | Laravel 12 + Livewire 4 + Flux | Se reemplaza por completo |

La tienda Afrodita **no es dueña del catálogo ni del stock**. Sincroniza datos desde la tienda principal y le envía las ventas para que esta descuente inventario.

### Infraestructura actual

- VPS **Hostinger KVM 1**: 1 vCPU, 4 GB RAM, 50 GB SSD, 4 TB de ancho de banda.
- Costo: **€131.88/año** (contrato anual confirmado ≈ €10.99/mes).
- Base de datos y Redis en el mismo VPS.
- Sin backups ni monitoreo contratados (se asumirán en el cálculo de costos).
- Dominio `afrodita-joyeria.com` registrado en **Namecheap**.
- Certificado y DNS gestionados fuera de AWS.

### Situación del negocio

- Marca en etapa inicial: **0 visitantes y 0 órdenes** al momento de la migración.
- Los datos de producto cambian aproximadamente **una vez al día**.
- El **SEO es prioritario**: la tienda debe posicionar productos en Google.
- Checkout como **invitado**; no se necesitan cuentas de cliente.
- El admin será de **solo lectura**, con acciones puntuales de reintento.
- No hay órdenes históricas que migrar.

---

## 2. Problema u oportunidad

La app actual funciona, pero:

1. **Costo fijo y mantenimiento:** un VPS siempre encendido, con parches, backups y monitoreo manual.
2. **Acoplamiento:** la tienda y su base de datos viven en el mismo servidor; un fallo afecta todo.
3. **Escalabilidad:** un pico de tráfico requiere redimensionar el VPS a mano.
4. **Portafolio:** no demuestra prácticas modernas de nube, IaC, CI/CD ni observabilidad.

La nueva versión busca:

- **Costo casi cero en reposo** (serverless real).
- **Cero servidores que administrar**.
- **SEO de primer nivel** con SSR y datos estructurados.
- **Sincronización confiable** y sin sobreventa.
- **Un caso de estudio STAR** con métricas reales.

---

## 3. Objetivos

### 3.1 Objetivos de negocio

| Objetivo | Criterio de éxito |
|---|---|
| Vender online sin fricción | Checkout invitado en menos de 3 pasos, con Culqi |
| No sobrevender | Validación de stock en tiempo real antes de cobrar |
| Mantener stock actualizado | Sync incremental ≤ 15 min + reconciliación diaria |
| Posicionar productos | SSR, metadatos únicos, JSON-LD, sitemap, Core Web Vitals |
| Operar barato | AWS ≤ $3/mes con 0 tráfico; Fathom aparte al lanzar |
| Administrar simple | Admin de lectura + estado de sync + reintentos |

### 3.2 Objetivos técnicos

- Backend en **Go** con arquitectura limpia (`handler → service → repository`).
- Frontend en **SvelteKit** con SSR y TypeScript estricto.
- **DynamoDB** on-demand, sin instancias.
- **API Gateway HTTP API** + Lambda ARM64.
- **SQS + DLQ** para eventos de orden.
- **Cognito** solo para admin.
- **Fathom** para analytics (se activa al lanzar).
- **CDK en Go** para toda la infraestructura.
- **GitHub Actions con OIDC**, sin claves estáticas.
- Tests-first, linters, formatters y quality gates desde el día uno.

### 3.3 Objetivos de portafolio (STAR)

- Documentar **Situación, Tarea, Acción y Resultado** con números.
- Incluir ADRs con alternativas descartadas.
- Medir costo antes/después, latencia, sync lag, deploy time y calidad.
- Publicar demo, diagrama, README y badges de CI/cobertura.

---

## 4. No objetivos (fuera de alcance)

Para evitar sobreingeniería:

- Cuentas de cliente, favoritos, historial de compras.
- Multi-moneda, multi-idioma, multi-almacén.
- ERP, facturación electrónica, contabilidad.
- App móvil.
- Integración con marketplaces (Falabella, etc.).
- Editor completo de catálogo en el admin (la tienda principal manda).
- Recomendador con IA, búsqueda semántica, chat.
- Multi-tenant o SaaS.

Si alguna de estas aparece, se evalúa como fase futura con su propio ADR.

---

## 5. Restricciones

| Restricción | Implicancia |
|---|---|
| Presupuesto bajo | Sin NAT Gateway, RDS, Aurora, OpenSearch, ElastiCache ni servidores fijos |
| La tienda principal es la fuente de verdad | Afrodita no modifica stock directamente; envía ventas |
| Solo 2 endpoints nuevos en la tienda principal | Consulta batch de stock y confirmación de pago |
| Dominio en Namecheap | Se mantiene el registrador; DNS en Route 53 (recomendado) o en Namecheap |
| Culqi es el proveedor de pagos | Tokenización en frontend; secreto solo en backend |
| Fathom hosted | Sin infraestructura de analytics propia; se activa al lanzar y no se incluye en el costo de infraestructura |
| Admin de solo lectura | Menos superficie de ataque y menos código |
| 0 tráfico inicial | Optimizar costo, no throughput |
| UI en español (Perú) | PEN, `America/Lima`, textos en español |

---

## 6. Criterios de éxito medibles

### Funcionales

- [ ] Catálogo y detalle de producto con datos sincronizados.
- [ ] Stock visible y validado antes del checkout.
- [ ] Checkout invitado con Culqi en producción (o sandbox documentado).
- [ ] Orden creada en la tienda principal con stock descontado.
- [ ] Cancelación/reembolso restaura stock.
- [ ] Admin muestra sync, inventario, órdenes y reintentos.
- [ ] Sitemap y metadatos correctos; indexación en Search Console.

### No funcionales

| Métrica | Objetivo |
|---|---|
| p95 API | < 500 ms |
| TTFB SSR | < 800 ms |
| LCP | < 2.5 s |
| CLS | < 0.1 |
| INP | < 200 ms |
| Sync lag | < 15 min |
| Disponibilidad | 99.9% (servicios gestionados) |
| Errores 5xx | < 0.5% |
| Cobertura de tests (dominio Go) | ≥ 80% |
| Deploy a dev | < 10 min |
| Costo AWS | ≤ $3/mes con 0 tráfico |

### Portafolio

- [ ] `docs/11-costos-y-star.md` con números reales.
- [ ] ADRs actualizados.
- [ ] README con diagrama y demo.
- [ ] CI verde y badges.
- [ ] Runbook de incidentes.
- [ ] Video o GIF del checkout funcionando.

---

## 7. Glosario

| Término | Significado |
|---|---|
| **Tienda principal** | `ec-shop.store`, fuente de verdad |
| **Afrodita** | La nueva tienda (`afrodita-joyeria.com`) |
| **Sync** | Proceso de traer catálogo/inventario desde la tienda principal |
| **Push / confirm** | Enviar una venta o confirmación de pago a la tienda principal |
| **Saga** | Secuencia de pasos con compensación si algo falla |
| **Outbox** | Registro local de eventos pendientes de enviar |
| **DLQ** | Dead Letter Queue: mensajes que fallaron repetidamente |
| **ADR** | Architecture Decision Record |
| **STAR** | Situation, Task, Action, Result |
| **SSR** | Server-Side Rendering |
| **TTL** | Time To Live (DynamoDB) |
| **ULID** | Identificador ordenable por tiempo |
| **PEN** | Sol peruano |
