# Progreso — Afrodita Joyería v2

> Estado al **2026-12-06**. Documento corto: el detalle vive en `docs/README.md`.

## Estado

- **Producción:** `https://afrodita-joyeria.com` (CloudFront + Lambda + DynamoDB).
- **Checkout:** Culqi live + 3DS, `CHECKOUT_DRY_RUN=false`, reembolsos EC Shop sincronizados.
- **Admin:** Cognito, solo lectura + reintento manual de `sync_failed`.
- **Analytics:** Fathom `PEN` (Site ID `AUSAECXA`); falta validar eventos con tráfico real.
- **SEO:** Search Console configurado; JSON-LD con envío, devolución, review y aggregateRating.
- **Operación:** PITR, TTL, logs 14 días, alarmas M-de-N, access logs y dashboards.
- **Sin bloqueos** para cobrar. Pendientes externos: SES y reseñas de producto.

## Último hito

Cierre de P0/P1: cuota Lambda en 1.000, alarmas de throttles/latencia, access logs, dashboards,
assets `/_app/*` en S3 + CloudFront, JSON-LD de envío/devolución, retención de `payment_failed` y
reintento de `sync_failed` desde el admin.

## Siguiente

1. **SES** — correos propios (`docs/07-correos-ses.md`); requiere DNS/SES y decidir si reemplaza el
   correo de EC Shop.
2. **Reseñas de producto** — activar el flujo en EC Shop con rollout seguro (sin `--backfill` a
   ciegas) y moderar.
3. **Validar SEO/analytics** — Rich Results, Core Web Vitals y eventos de Fathom.
4. **WAF opcional** — solo si el abuso vuelve a subir (`WAF_ENABLED=true`).

Detalle y prioridades P2/P3 en `docs/06-roadmap.md`.

## Documentos

| Necesito… | Documento |
|---|---|
| Resolver un incidente | `docs/01-runbook.md` |
| Planificar el siguiente sprint | `docs/06-roadmap.md` |
| Entender arquitectura | `docs/02-arquitectura.md` |
| Tocar datos/contratos/backend | `docs/03-datos-y-contratos.md` |
| Tocar UI/SEO/analytics | `docs/04-frontend.md` |
| Desarrollar o desplegar | `docs/05-desarrollo.md` |
| Implementar correos | `docs/07-correos-ses.md` |

## Verificación rápida

```bash
cd frontend && pnpm check && pnpm lint && pnpm test && pnpm build
cd ../backend && go test ./...
cd ../infra && go build ./...
```

## URLs

| Recurso | Valor |
|---|---|
| Tienda | `https://afrodita-joyeria.com` |
| Preview | `https://de8870zdv2cu4.cloudfront.net` |
| API | `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com` |
| Admin | `/admin` |
| Tienda fuente | `https://ec-shop.store` |
| Brand Afrodita | `brand_id = 6` |
| Stack Web | `AfroditaDevWeb` |

## Reglas

- No versionar secretos, `.env`, correos personales ni IDs de cuenta.
- `SESSION_SECRET` en GitHub Actions Secrets; sin fallback en código.
- Deploy normal con el rol acotado; admin solo break-glass.
- Preferir PR con checks verdes; no cambiar DNS, pagos ni Cognito sin confirmación.
