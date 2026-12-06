# 06 — Roadmap y pendientes

> Ordenado por impacto para una tienda ya en producción. Última actualización: 2026-12-06.

## Estado

Producción activa en `afrodita-joyeria.com`: catálogo, storefront SSR, carrito, checkout con Culqi
live + 3DS, reembolsos EC Shop, admin, Libro de Reclamaciones, Fathom `PEN`, Search Console,
hardening y observabilidad cerrados. Sin bloqueos para cobrar.

## Prioridad 1 — Correos propios con SES

**Por qué:** desbloquea confirmación propia, pedido enviado, solicitud de reseña y carrito abandonado.
**Diseño:** [`07-correos-ses.md`](07-correos-ses.md).

Requisitos externos: verificar el dominio en SES, publicar DKIM/SPF/DMARC y salir del sandbox.
Decisión pendiente: ¿el correo de pago reemplaza o complementa el de EC Shop?

## Prioridad 2 — Reseñas de producto

**Por qué:** activa el rich result de rating, mejora conversión y elimina los avisos de Search
Console. El JSON-LD ya está listo.

El flujo vive en EC Shop (otro repo): `reviews:send-product-review-requests`. **Cuidado:** no tiene
dry-run y la primera corrida puede enviar correos a todo el historial `fulfilled`. Antes de correrlo:

1. Contar órdenes `fulfilled` con más de 5 días y sin `ReviewRequest`.
2. Añadir un `--limit` o `--order-id` al comando (recomendado) o probar en staging.
3. Ejecutar en lotes pequeños y moderar las reseñas.

## Prioridad 3 — Validar SEO y analytics

- Rich Results Test sobre una ficha real.
- Core Web Vitals en Search Console.
- Confirmar en Fathom que `Purchase`, `Add to cart` y `Begin checkout` llegan con `PEN`.
- Revisar redirecciones SEO si hay cambios de slug.

## Prioridad 4 — WAF (opcional)

Activar `WAF_ENABLED=true` solo si el abuso vuelve a subir. Costo fijo ~$6/mes, fuera del presupuesto
de $5. Mientras tanto, access logs + rate limit + alarmas cubren el día a día.

## Prioridad 5 — Observabilidad externa y load test

- Sentry/Bugsnag si se quiere tracing de errores además de CloudWatch.
- Ejecutar el load test de [`05-desarrollo.md`](05-desarrollo.md) contra un entorno de prueba, no
  contra pagos reales.

## Prioridad 6 — Gobierno del repo

- Dejar de usar el bypass de required checks y mergear siempre por PR.
- Evaluar la purga del historial Git (correo/ID de cuenta antiguos; el secreto ya fue rotado).
  Requiere reescritura coordinada.

## Prioridad 7 — Producto y negocio

- Envío gratis por monto.
- IGV, boleta/factura y RUC.
- Métodos de envío: delivery, recojo en tienda, motorizado Lima.
- Cupones/descuentos.
- Yape, PagoEfectivo y cuotas.
- Admin con escritura: marcar enviado, cancelar/reembolsar, editar stock, moderar reseñas.
- Buscador, filtros, wishlist y guía de tallas.

## Prioridad 8 — Iniciativas grandes

- **WhatsApp/chatbot** (servicio separado en Python, multi-marca).
- **Marketing:** Google Shopping, catálogo Meta/TikTok, email marketing, carrito abandonado,
  referidos, gift cards.
- **Facturación electrónica SUNAT.**

## Hitos cerrados

- Infra serverless, CI/CD OIDC y dominio con TLS.
- Catálogo + sync cada 15 min y storefront SSR/SEO.
- Checkout con Culqi live + 3DS, SQS/DLQ y reembolsos.
- Admin Cognito de solo lectura + reintento `sync_failed`.
- Hardening: PITR, logs, alarmas M-de-N, throttles/latencia, rate limit, headers, IAM acotado,
  access logs, dashboards y TTL.
- Fathom `PEN`, Search Console y JSON-LD de envío/devolución.

## Criterios de “producción lista”

- [x] Dominio, TLS y redirecciones.
- [x] Pago real probado y reembolso sincronizado.
- [x] DLQ vacía y alarmas suscritas.
- [x] Backups/PITR y retención de logs.
- [x] Libro de Reclamaciones y políticas legales.
- [x] CORS restringido y concurrencia suficiente (1.000).
- [ ] SES propio y reseñas de producto.
