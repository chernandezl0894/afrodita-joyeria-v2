# Documentación — Afrodita Joyería v2

> Set corto y priorizado. Última actualización: **2026-12-06**.
> Estado: producción activa en `afrodita-joyeria.com`; Culqi live + 3DS; Fathom `PEN`; Search Console configurado.

## Prioridad 1 — Operación

**[01 — Runbook](01-runbook.md)** — qué hacer cuando algo falla: alarmas, logs, DLQ, sync, Culqi,
reembolsos, backups y rotación de secretos. Es el documento que se abre durante un incidente.

## Prioridad 2 — Qué sigue

**[06 — Roadmap](06-roadmap.md)** — pendientes ordenados por impacto, criterios de cierre y estado
de las iniciativas grandes. Incluye el orden recomendado: SES → reseñas → SEO → WAF.

## Prioridad 3 — Entender el sistema

**[02 — Arquitectura](02-arquitectura.md)** — principios, diagrama, componentes, flujos, ADRs,
seguridad y guardrails de costo.

**[03 — Datos y contratos](03-datos-y-contratos.md)** — modelo DynamoDB, estados de orden,
endpoints de `ec-shop.store` y estructura del backend Go.

## Prioridad 4 — Producto y UI

**[04 — Frontend](04-frontend.md)** — SvelteKit, rutas, UI, accesibilidad, SEO/JSON-LD y Fathom.

## Prioridad 5 — Desarrollo y despliegue

**[05 — Desarrollo](05-desarrollo.md)** — local, tests, CI/CD, variables de entorno, deploy y
reglas para agentes.

## Prioridad 6 — Iniciativa abierta

**[07 — Correos con SES](07-correos-ses.md)** — diseño de correos propios: DKIM/SPF/DMARC,
plantillas, idempotencia y plan de implementación.

---

## Cómo leer según el momento

| Situación | Documento |
|---|---|
| Hay una alarma o un incidente | `01-runbook.md` |
| Voy a planificar el siguiente sprint | `06-roadmap.md` |
| Necesito tocar el backend o DynamoDB | `03-datos-y-contratos.md` |
| Necesito tocar la UI o el SEO | `04-frontend.md` |
| Voy a desplegar o configurar CI | `05-desarrollo.md` |
| Voy a implementar correos | `07-correos-ses.md` |

## Reglas de continuidad

- No versionar `.env`, secretos, correos personales ni IDs de cuenta.
- `SESSION_SECRET` vive en GitHub Actions Secrets; no tiene fallback en el código.
- El deploy normal usa el rol acotado (`SCOPED_DEPLOY_ROLE_ARN`); el rol admin es break-glass.
- `CHECKOUT_DRY_RUN=false` en producción. No cambiar DNS, pagos reales ni callbacks de Cognito sin
  una ventana de mantenimiento y confirmación.
- Preferir PR con checks verdes; evitar el push directo a `main`.
