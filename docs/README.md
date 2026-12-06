# Documentación — Afrodita Joyería v2

> Índice de documentación. Última actualización: **2026-12-06**.
>
> Estado: v2 en producción en `afrodita-joyeria.com`; Culqi live + 3DS; reembolsos EC Shop → Afrodita sincronizados; Fathom con moneda `PEN`; Search Console configurado; hardening y Libro de Reclamaciones cerrados.

## Empezar aquí

| Documento | Para qué |
|---|---|
| [README](../README.md) | Visión, STAR, stack, enlaces y uso |
| [PROGRESS](../PROGRESS.md) | Estado real, hitos, pendientes y próximos pasos |
| [Prompt de continuación](16-prompt-continuacion.md) | Contexto listo para una nueva sesión |
| [UI del storefront](18-ui-storefront.md) | Sistema visual, páginas, componentes y verificación |
| [Desarrollo local](17-dev-local.md) | Correr la UI y el stack en local |
| [Pendientes y roadmap](15-pendientes-y-roadmap.md) | Prioridades, cutover, pagos y mejoras |

## Arquitectura y decisiones

| Documento | Contenido |
|---|---|
| [00 — Contexto y objetivos](00-contexto-y-objetivos.md) | Negocio, alcance y criterios de éxito |
| [01 — Arquitectura](01-arquitectura.md) | Diagrama, flujos y servicios |
| [02 — ADRs](02-adr.md) | Decisiones técnicas y trade-offs |
| [03 — Contratos de la tienda principal](03-contratos-tienda-principal.md) | API de `ec-shop.store` |
| [04 — DynamoDB](04-datos-dynamodb.md) | Modelo y patrones de acceso |
| [05 — Backend Go](05-backend-go.md) | Estructura, configuración y tests |
| [06 — Frontend SvelteKit](06-frontend-sveltekit.md) | Arquitectura del frontend (referencia; estado UI en 18) |
| [07 — Infra CDK](07-infra-cdk.md) | Stacks, recursos y despliegue |
| [08 — CI/CD](08-ci-cd.md) | GitHub Actions y OIDC |
| [09 — Testing y calidad](09-testing-y-calidad.md) | Tests, linters y formatters |

## Operación

| Documento | Contenido |
|---|---|
| [10 — Entornos, variables y dominio](10-env-y-dominio.md) | Configuración, secretos y DNS |
| [11 — Costos y STAR](11-costos-y-star.md) | Comparativa VPS vs. serverless |
| [12 — Plan por fases](12-plan-de-fases.md) | Plan original y estado actual |
| [13 — Runbook](13-runbook-operaciones.md) | Incidentes, DLQ, sync y deploy |
| [14 — Guía para agentes](14-guia-para-agente-llm.md) | Reglas de trabajo |
| [19 — Analytics con Fathom](19-analytics-fathom.md) | Script, eventos de ecommerce y API v1 |
| [20 — Culqi en producción](20-culqi-produccion.md) | Llaves live, 3DS, pago controlado y rollback |
| [21 — Reembolsos EC Shop → Afrodita](21-webhook-reembolsos-ecshop.md) | Webhook HMAC, estados y correos |
| [22 — Logs en vivo](22-logs-en-vivo.md) | CloudWatch, filtros y eventos clave |
| [23 — Libro de Reclamaciones](23-libro-reclamaciones.md) | Formulario Afrodita + API EC Shop |
| [24 — Hardening de producción](24-hardening-produccion.md) | PITR, logs, alarmas, rate limit, headers e IAM |
| [25 — DLQ y reconciliación](25-dlq-reconciliacion.md) | Replay de pagos y retry de `sync_failed` |
| [26 — SEO y performance](26-seo-y-performance.md) | Etiquetas, datos estructurados, sitemap e imágenes |
| [27 — Correos con SES](27-correos-ses.md) | Diseño, DKIM/SPF/DMARC y plantillas transaccionales |
| [28 — Observabilidad y load test](28-observabilidad-y-load-test.md) | Dashboards, access logs, alarmas y k6 |

## Reglas de continuidad

- No versionar `.agents/` ni `skills-lock.json`; las herramientas de agentes quedaron fuera del repo.
- No escribir secretos, correos personales ni IDs de cuenta en el código.
- `SESSION_SECRET` se inyecta desde GitHub Actions Secrets; no tiene fallback en el código.
- El dominio comercial sigue en el stack anterior hasta el cutover.
- Mantener `CHECKOUT_DRY_RUN=true` hasta el pago controlado real.
- Preferir PR; el push directo a `main` puede omitir los required checks.
