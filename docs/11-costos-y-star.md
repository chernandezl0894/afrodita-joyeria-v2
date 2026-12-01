# 11 — Costos, ahorro y narrativa STAR

> **Confirmado:** Hostinger KVM 1 = **€131.88/año** (€10.99/mes).
>
> **Fathom:** se activa **al lanzamiento** y se contabiliza **aparte**. No forma parte de la comparación de infraestructura porque es un costo que se asumiría con cualquier arquitectura.
>
> Tipo de cambio usado: **1 EUR ≈ 1.08 USD** (aproximado; revisar al momento de la migración).

---

## 0. Estado actual (2026-12-01)

- La v2 ya está desplegada en AWS: storefront, API, sync, checkout en dry-run y admin de solo lectura.
- Preview: `https://de8870zdv2cu4.cloudfront.net`.
- El dominio `https://afrodita-joyeria.com/` sigue en el stack anterior hasta el cutover; el ahorro real se materializa al retirar el VPS.
- La UI del storefront está completa (ver `docs/18-ui-storefront.md`) y la seguridad base fue endurecida: `SESSION_SECRET` rotado y fuera del código.
- La comparativa de esta guía sigue siendo una **proyección** basada en precios y supuestos; aún no hay una factura AWS de varios meses que confirme el ahorro. Usar Cost Explorer después del cutover y registrar los números reales aquí.
- Presupuesto AWS con alertas activo; no se debe asumir “costo cero” sin revisar el consumo real.

---

## 1. Línea base actual (Hostinger)

Datos confirmados:

- Plan **KVM 1**: 1 vCPU, 4 GB RAM, 50 GB SSD, 4 TB de ancho de banda.
- Importe: **€131.88/año**.
- Base de datos y Redis en el mismo VPS.
- Sin backups ni monitoreo contratados (se asumen para el cálculo).

### 1.1 Costo mensual

| Concepto | Cálculo | Mensual |
|---|---|---|
| Hostinger KVM 1 | €131.88 / 12 | **€10.99** |
| Backups externos (asumido) | — | €3.00 |
| Monitoreo (asumido) | — | €5.00 |
| **Total actual** | | **€18.99/mes** |
| **Total anual** | €18.99 × 12 | **€227.88/año** |

En dólares aproximados: **$20.51/mes**, **$246.11/año**.

---

## 2. Costo estimado de la nueva arquitectura

### 2.1 AWS con 0 tráfico

| Servicio | Supuesto | USD/mes |
|---|---|---|
| Route 53 (hosted zone) | 1 zona — **opcional** | $0.50 |
| CloudFront | < 1 GB, free tier | $0.00–0.50 |
| S3 | < 1 GB | $0.02 |
| API Gateway HTTP API | < 10k requests | $0.00–0.10 |
| Lambda | free tier | $0.00 |
| DynamoDB on-demand | < 1 GB, pocas operaciones | $0.00–0.50 |
| SQS | free tier | $0.00 |
| EventBridge Scheduler | free tier | $0.00 |
| Cognito | 1 admin | $0.00 |
| SSM Parameter Store | 3 parámetros standard | $0.00 |
| CloudWatch Logs | 1–2 GB, retención 7–14 días | $0.50–1.00 |
| **Total AWS con Route 53** | | **$1.00–2.50/mes** |
| **Total AWS sin Route 53** | DNS en Namecheap | **$0.50–2.00/mes** |

En euros:

| Escenario | EUR/mes |
|---|---|
| Con Route 53 | **€0.93–2.32** |
| Sin Route 53 | **€0.46–1.85** |

> Route 53 no es obligatorio: el dominio puede seguir usando el DNS de Namecheap. Ver `docs/10-env-y-dominio.md` §5.1.

### 2.2 Fathom (al lanzar, aparte)

| Concepto | USD/mes | EUR/mes |
|---|---|---|
| Fathom Analytics | $15.00 | €13.89 |

- Se activa al lanzamiento, no durante el desarrollo.
- Es un costo **común a cualquier infraestructura**; no se incluye en la comparación de infraestructura.
- Si se activa, el total del proyecto sube ~€13.89/mes.

### 2.3 Dominio

- Ya está pagado en Namecheap y se asume en ambos escenarios.
- No se incluye en la comparación.

---

## 3. Comparación honesta

### 3.1 Infraestructura (sin Fathom)

| Concepto | Actual | Nuevo (con Route 53) | Diferencia |
|---|---|---|---|
| Infraestructura/mes | €18.99 | €0.93–2.32 | **−€16.67 a −€18.06/mes** |
| Infraestructura/año | €227.88 | €11.16–27.84 | **−€200 a −€217/año** |

Si se mantiene el DNS en Namecheap (sin Route 53):

| Concepto | Actual | Nuevo (sin Route 53) | Diferencia |
|---|---|---|---|
| Infraestructura/mes | €18.99 | €0.46–1.85 | **−€17.14 a −€18.53/mes** |
| Infraestructura/año | €227.88 | €5.52–22.20 | **−€206 a −€222/año** |

**Ahorro de infraestructura: ~88% a ~95%.**

### 3.2 Al lanzar, con Fathom

| Concepto | Actual | Nuevo al lanzar | Diferencia |
|---|---|---|---|
| Infraestructura + Fathom/mes | €18.99 | €14.82–16.21 | **−€2.78 a −€4.17/mes** |
| Infraestructura + Fathom/año | €227.88 | €177.84–194.52 | **−€33 a −€50/año** |

**Lectura correcta:** el ahorro de infraestructura es contundente (~90%), pero Fathom consume la mayor parte del ahorro. Como Fathom se asumiría con cualquier arquitectura, la comparación justa para el STAR es la de **infraestructura sin Fathom**.

### 3.3 Ahorro operativo (no cash)

| Actividad | Antes | Después |
|---|---|---|
| Parches del SO | 1–2 h/mes | 0 |
| Backups manuales | 0.5 h/mes | 0 (PITR) |
| Monitoreo | manual | alarmas |
| Deploy | manual/SSH | CI/CD |
| Escalar | redimensionar VPS | automático |
| Recuperación ante fallo | restaurar backup | PITR + redeploy |

Fórmula para el STAR:

```
Ahorro operativo mensual = horas_mes_ahorradas × valor_hora
```

Si tu hora vale €25 y ahorras 2 h/mes, son **€50/mes** de oportunidad, muy por encima del ahorro de infraestructura.

---

## 4. Narrativa STAR

### S — Situación

> “Tenía una tienda de joyería en un VPS de 1 vCPU y 4 GB, con base de datos y Redis en el mismo servidor, sin backups ni monitoreo. El catálogo y el stock vivían en otra tienda (Laravel) y se sincronizaban cada 5 minutos. Había 0 órdenes y el SEO era prioritario.”

### T — Tarea

> “Reemplazarla por una arquitectura serverless con Go y SvelteKit, costo de infraestructura cercano a cero, SEO de primer nivel, sincronización confiable y sin sobreventa, y documentar el proyecto como caso de estudio.”

### A — Acción

> “Diseñé una arquitectura con Lambda ARM64, API Gateway HTTP API, DynamoDB on-demand, SQS + DLQ, Cognito y CloudFront. Implementé IaC con CDK en Go, CI/CD con GitHub OIDC, tests-first con Go/Vitest/Playwright, y una saga de reserva → cobro → confirmación con compensación para evitar sobreventa. Documenté 10 ADRs y un runbook.”

### R — Resultado

Completar con números reales al final:

| Métrica | Antes | Después | Mejora |
|---|---|---|---|
| Costo infra/mes (sin Fathom) | €18.99 | €0.93–2.32 | −88% a −95% |
| Costo infra/año | €227.88 | €11.16–27.84 | −€200 a −€217 |
| Fathom (al lanzar) | No incluido | €13.89/mes | Costo aparte |
| Costo total al lanzar | €18.99 | €14.82–16.21 | −€2.78 a −€4.17/mes |
| p95 API | ___ ms | ___ ms | ___% |
| LCP | ___ s | ___ s | ___% |
| Deploy time | ___ min | ___ min | ___% |
| Sync lag | 5 min | ___ min | — |
| Cobertura tests | 0% | ___% | — |
| Servidores | 1 VPS | 0 | 100% |
| Mantenimiento/mes | ___ h | ___ h | ___% |

**Qué resuelve:**

- Sobreventa por stock desactualizado.
- Costo fijo y mantenimiento manual.
- SEO limitado por SPA/Livewire.
- Falta de observabilidad y backups.
- Despliegues manuales.

**Cuánto ahorra:**

- Infraestructura: ~€200–217/año (88–95%).
- Con Fathom al lanzar: ~€33–50/año, pero Fathom es un costo asumido en cualquier infraestructura.
- Tiempo operativo: variable según tu valor/hora.
- Riesgo: reducción de incidentes y recuperación más rápida.

---

## 5. Métricas a capturar antes de migrar

- [x] Factura actual de Hostinger: €131.88/año (confirmado).
- [ ] Costo de backups y monitoreo (aunque no los tengas, estimar).
- [ ] Lighthouse del sitio actual (performance, SEO, accessibility).
- [ ] TTFB y LCP del sitio actual.
- [ ] Tiempo de deploy actual.
- [ ] Errores/uptime de los últimos 30 días.
- [ ] Horas/mes dedicadas a mantenimiento.
- [ ] Número de productos y variantes.
- [ ] Tráfico y órdenes (0).

Guardar capturas en `docs/evidencias/antes/` (crear en Fase 0).

---

## 6. Métricas a capturar después

- Cost Explorer mensual (captura).
- CloudWatch: p50/p95 de API, errores 5xx, duración de Lambda.
- Sync lag (último éxito vs ahora).
- DLQ depth.
- Lighthouse del sitio nuevo.
- Search Console: impresiones, clics, posición media.
- Fathom (al lanzar): visitas, eventos, conversión.
- Tiempo de deploy (GitHub Actions).
- Cobertura de tests (badge).

Guardar en `docs/evidencias/despues/`.

---

## 7. Artefactos de portafolio

| Artefacto | Dónde |
|---|---|
| README con diagrama y demo | `README.md` |
| ADRs | `docs/02-adr.md` |
| Análisis de costos | `docs/11-costos-y-star.md` |
| Runbook | `docs/13-runbook-operaciones.md` |
| CI/CD | `.github/workflows/` |
| Tests | `backend/`, `frontend/tests/` |
| Capturas de costos | `docs/evidencias/` |
| Video/GIF del checkout | `docs/evidencias/demo.gif` |
| Post técnico (opcional) | Blog personal |

---

## 8. Preguntas típicas de entrevista

1. **¿Por qué serverless y no un VPS?**
   Costo en reposo, cero mantenimiento, escalabilidad y backups gestionados. Reconocer el trade-off: cold starts y lock-in.

2. **¿Por qué DynamoDB y no Postgres?**
   Patrones de acceso por clave, sin JOINs, 0 tráfico, costo on-demand. Reconocer que para reportes complejos no sería la mejor opción.

3. **¿Cómo evitas sobreventa?**
   Sync + consulta batch + reserva atómica en la tienda principal + saga con compensación.

4. **¿Qué pasa si la tienda principal está caída?**
   No se cobra sin reserva; SQS + DLQ para confirmaciones; job de reconciliación.

5. **¿Cómo aseguras el pago?**
   Tokenización en frontend, secreto en backend, validación de webhook, idempotencia, logs sin datos sensibles.

6. **¿Cómo mides el éxito?**
   Costo, latencia, sync lag, cobertura, Lighthouse, Search Console, conversión.

7. **¿Por qué Fathom no está en el costo de infraestructura?**
   Porque es un costo de negocio que se asumiría con cualquier arquitectura y se activa al lanzar. La comparación justa es infraestructura contra infraestructura.

8. **¿Qué harías diferente con más presupuesto?**
   WAF, X-Ray, entorno staging, RDS/Aurora si hubiera reportes complejos, CDN de imágenes con optimización.

9. **¿Qué decisión fue la más difícil?**
   Reserva vs cobro primero; SSR vs estático; DynamoDB vs Postgres. Explicar trade-offs.

---

## 9. Guardrails de costo

- AWS Budgets: $5/mes, alertas 50/80/100%.
- Revisión mensual de Cost Explorer.
- Sin NAT, RDS, OpenSearch, WAF ni instancias.
- Logs con retención corta.
- CloudFront cachea agresivamente.
- DynamoDB on-demand.
- Apagar/destruir `dev` cuando no se use (opcional).
- Alarmas de anomalías de gasto.
- Fathom se activa solo al lanzar.
