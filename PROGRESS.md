# Progreso — Afrodita Joyería v2

> Seguimiento del proyecto. Última actualización: **2026-12-06**. El agente debe leer este archivo, `README.md`, `docs/16-prompt-continuacion.md`, `docs/18-ui-storefront.md`, `docs/22-logs-en-vivo.md` y `docs/15-pendientes-y-roadmap.md` al inicio de cada sesión.

## Estado actual

- **Fase:** producción activa. v2 sirve `afrodita-joyeria.com`; Culqi live + 3DS; reembolsos sincronizados con EC Shop.
- **Último hito:** cierre de P0/P1 — cuota Lambda en 1.000, alarmas M-de-N + throttles/latencia, access logs, dashboards, assets `/_app/*` en S3 + CloudFront, JSON-LD con envío/devolución, retención de `payment_failed` y reintento manual de `sync_failed`.
- **Preview AWS:** `https://de8870zdv2cu4.cloudfront.net` (HTTP 200).
- **Dominio comercial:** `https://afrodita-joyeria.com/` apunta a CloudFront.
- **Tienda fuente:** `https://ec-shop.store` — catálogo, stock y pedidos.
- **Checkout:** live, `CHECKOUT_DRY_RUN=false`, con Custom Checkout, Culqi3DS y antifraude.
- **Analytics:** Fathom activo con Site ID `AUSAECXA` y moneda `PEN`; falta validar eventos con tráfico real.
- **SEO:** Search Console configurado; JSON-LD con `shippingDetails`, `hasMerchantReturnPolicy`, `review` y `aggregateRating` cuando hay datos.
- **Próximo paso:** correos propios con SES (requiere DNS/SES) y activar solicitudes de reseña en EC Shop.
- **Bloqueos:** ninguno crítico para cobrar. SES y reseñas dependen de sistemas externos.

---

## Producción y continuidad (2026-12-04)

- [x] Certificado ACM emitido y validado para `afrodita-joyeria.com` y `www.afrodita-joyeria.com`.
- [x] CloudFront con aliases, TLS y redirect `www` → apex.
- [x] DNS de Namecheap apuntando a CloudFront.
- [x] Páginas legales: privacidad, términos, devoluciones y envíos.
- [x] Datos de contacto y empresa unificados con EC Shop (`soporte@ec-shop.store`, +51 970 866 290, RUC 10419326939).
- [x] `301` de `/login` al inicio.
- [x] Sitemap incluye políticas.
- [x] Fathom activo con Site ID `AUSAECXA`; script SPA y eventos de ecommerce.
- [x] Checkout migrado a Culqi Custom Checkout + Culqi3DS, con antifraude.
- [x] Llaves live cargadas, `CHECKOUT_DRY_RUN=false` y cobro real validado (`chr_live_...`).
- [x] Reembolsos EC Shop → Afrodita por webhook HMAC; orden local `refunded` y stock corregido.
- [x] Confirmación de compra por correo desde EC Shop en órdenes de integración.
- [x] Correo de compra validado con una orden real (`01M91495...`, EC Shop 320): `ApprovedOrder` y `OrderPlaced` enviados.
- [x] Callback de Cognito corregido para usar `https://afrodita-joyeria.com/admin/callback`.
- [x] Logs en vivo documentados en `docs/22-logs-en-vivo.md`.
- [x] Libro de Reclamaciones: formulario Afrodita + API interna EC Shop, probado con un reclamo.
- [x] CloudFront permite POST y SvelteKit usa `ORIGIN` público para CSRF.
- [x] Moneda del sitio en Fathom: `PEN` (confirmado por soporte).
- [ ] Validar eventos de Fathom con tráfico real.
- [x] Auditoría SEO y de imágenes: metadatos, OG/Twitter, JSON-LD, sitemap y WebP responsive.
- [x] Lighthouse post-deploy: home 98/100/100/100 y producto 94/100/100/100; LCP 1.9 s y 2.5 s.
- [x] Search Console configurado y sitemap enviado.
- [ ] Rich Results y Core Web Vitals (validar tras el deploy de JSON-LD).
- [ ] Evaluar el proxy de imágenes por CloudFront (`/storage/*`).
- [ ] Verificar que el reclamo de prueba llegó a EC Shop y que se enviaron los correos.
- [x] Hardening base: PITR en DynamoDB, retención de logs de 14 días y alarmas de API/worker/sync.
- [x] Rate limiting del HTTP API (50 req/s, burst 100).
- [x] Headers de seguridad en CloudFront (HSTS, nosniff, frame, referrer).
- [x] Limpieza horaria de órdenes `pending_payment`/`reserved`.
- [x] `sync-stale` pasó a `OK`.
- [x] Rol de deploy acotado (`afrodita-github-deploy-scoped`); admin queda como break-glass.
- [x] `Infra Diff` con `cdk diff` usando el rol acotado.
- [x] Replay de DLQ y reconciliación horaria de órdenes `sync_failed`.
- [x] Checkout con estados de carga por etapa y aviso al intentar salir durante el pago.
- [x] Integración EC Shop: `shipping_type` normalizado (`delivery` → `scheduled`) y validado en ambos lados.
- [x] Verificación sintética del fix: orden remota 319 creada y cancelada, sin cobro.
- [x] Fix de sync: las variantes conservan su stock al re-sincronizar el catálogo; stock restaurado con sync completo de inventario.
- [ ] Backups exportados a S3 si se requiere retención mayor a PITR.
- [x] Search Console; falta revisión de redirecciones SEO.
- [x] Cuota de concurrencia de Lambda en 1.000 y alarmas de throttles/latencia.
- [x] Access logs del HTTP API y dashboards de API/checkout/web.
- [x] `_app/*`, favicons, logo y OG image en S3 + CloudFront (OAC).
- [x] `payment_failed` con retención de 30 días (DynamoDB TTL).
- [x] Reintento manual de `sync_failed` desde `/admin/ordenes?status=sync_failed`.

---

## Hito G — UI, seguridad y documentación (completado 2026-12-01)

### Storefront

- [x] Contenedor compartido `page-container` (`max-w-6xl`, paddings consistentes) en header, footer, home, categoría, ficha, carrito, checkout, 404 y confirmación.
- [x] Header responsive: nav en desktop, barra horizontal de categorías con targets de 48px, estado activo y `aria-current`.
- [x] Footer con landmarks, headings semánticos y separación consistente.
- [x] Home: hero con mosaico 3×2, colecciones y última selección de 8 productos por categoría en 4×2.
- [x] Marquee de reseñas en CSS, pausa manual/hover/focus y respeto a `prefers-reduced-motion`.
- [x] Ficha: galería sincronizada, estados de color/talla, cantidad, feedback de carrito, CTA de agotado, relacionados y modal de video accesible.
- [x] Checkout: placeholders en español, resumen 1fr + 360px, errores por campo y resumen superior, foco en el primer error, limpieza de errores al corregir.
- [x] Carrito, categoría, 404 y thank-you alineados al mismo sistema visual.
- [x] Sin fuentes nuevas ni cambios de identidad; se mantiene Practical UI/Inter y los tokens existentes.

### Seguridad

- [x] Eliminados del código el `SESSION_SECRET` por defecto, correos personales y el prefijo de Cognito con ID de cuenta.
- [x] `SESSION_SECRET` movido a GitHub Actions Secrets y rotado.
- [x] `BUDGET_EMAIL`, `ADMIN_EMAIL` y `COGNITO_DOMAIN_PREFIX` movidos a GitHub Variables.
- [x] Guard en CDK: un deploy sin esas variables falla en vez de usar defaults inseguros.
- [x] Fallback de sesión en frontend eliminado; el admin exige `SESSION_SECRET` fuerte.
- [x] `.env` fuera de Git; `.env.example` y docs solo con placeholders.
- [x] Auditoría del árbol actual: sin claves privadas, tokens reales ni credenciales AWS.
- [ ] Purga del historial Git de valores antiguos (correo/ID de cuenta; el secreto viejo ya fue rotado). Requiere reescritura coordinada.

### Documentación y despliegue

- [x] README reescrito con narrativa STAR, comparativa VPS/serverless, badges, enlaces y uso.
- [x] About de GitHub con descripción, homepage y topics.
- [x] Documentación de continuidad (`docs/16`, `docs/18`, `docs/README.md`).
- [x] Deploy de seguridad en AWS exitoso; Frontend y Infra en verde.
- [ ] Cutover de dominio.

---

## Hito F — Checkout (UI y backend listos; cobro real pendiente)

- [x] Inventario batch + confirmación de pago en `ec-shop.store`.
- [x] Cliente `mainstore`: inventario, crear orden, confirmar, cancelar, provincia/envío.
- [x] Órdenes locales en DynamoDB con token público.
- [x] `POST /v1/checkout/prepare`, `POST /v1/checkout/confirm`, `GET /v1/orders/{token}`.
- [x] `GET /v1/shipping/addresses` con árbol de departamentos/provincias/distritos.
- [x] CORS en API Gateway para checkout del navegador.
- [x] Culqi JS + modo fake/dry-run.
- [x] Flujo carrito → checkout → thank-you verificado en navegador.
- [x] SQS + DLQ + worker idempotente de confirmación asíncrona.
- [x] Alarmas de DLQ y antigüedad de cola.
- [x] UI de checkout actualizada: placeholders, validación accesible, resumen sticky, modo prueba.
- [ ] Culqi live + SSM secret + `CHECKOUT_DRY_RUN=false`.
- [ ] Pago controlado real y verificación `paid → synced`.
- [ ] Limpieza de órdenes `pending_payment` abandonadas.

---

## Hitos anteriores

### Hito A — Fundaciones + CI/CD (completado)

- [x] Repo GitHub público, backend Go, frontend SvelteKit, infra CDK Go.
- [x] CI/CD OIDC y deploy a `dev` al mergear a `main`.
- [x] Protección de `main` configurada; **pendiente dejar de usar el bypass** de checks.

### Hito B — Web mínima + alertas (completado)

- [x] Stack Web + CloudFront.
- [x] Budget con alertas SNS.

### Hito C — Sync + catálogo (completado)

- [x] Cliente mainstore con cursor/auth, DynamoDB catalog/sync, Lambda sync + EventBridge cada 15 min.
- [x] API de catálogo, sync real (81 productos, 242 variantes, 484 imágenes).
- [ ] Alarma de sync stale.

### Hito D — Storefront SSR + SEO (completado)

- [x] SSR en Lambda + CloudFront, home/categoría/producto.
- [x] SEO, canonical, Open Graph, JSON-LD, sitemap y robots.
- [ ] Lighthouse ≥ 95 (pendiente de medir).

### Hito E — Admin de solo lectura (completado)

- [x] Cognito, login OIDC + PKCE, sesión httpOnly, API JWT + grupo admin.
- [x] Dashboard, inventario, órdenes y sync runs.
- [x] `SESSION_SECRET` fuerte inyectado desde GitHub Actions.
- [ ] Reintento/forzar sync (acción de escritura opcional).

---

## Fases

| Fase | Estado |
|---|---|
| 0 — Preparación | ✅ dominio, TLS y DNS en producción |
| 1 — Calidad base | 🟡 Playwright y lefthook pendientes |
| 2 — Infra base | ✅ |
| 3 — Catálogo + sync | ✅ alarma `sync-stale` activa |
| 4 — Storefront | ✅ Lighthouse 98/94 y assets en S3 + CloudFront |
| 5 — Checkout | ✅ Culqi live + 3DS + reembolsos sincronizados |
| 6 — Admin | ✅ solo lectura + reintento de `sync_failed` |
| 7 — Hardening | ✅ PITR, logs, alarmas, rate limit, headers, IAM acotado, DLQ y reconciliación |
| 8 — Cutover + STAR | ✅ dominio, Culqi live, Fathom y reembolsos |

---

## Próximos pasos priorizados

1. **Correos transaccionales:** SES/DKIM/SPF/DMARC para envío, reseñas y carrito abandonado (`docs/27`).
2. **Reseñas de producto:** activar solicitudes en EC Shop, moderar y validar Rich Results.
3. **WAF opcional:** activar solo si el abuso vuelve a subir (costo fijo fuera del presupuesto).
4. **Observabilidad externa:** Sentry/Bugsnag y load test del checkout (`docs/28`).
5. **Gobierno del repo:** usar PR y exigir checks; no volver a pushear directo a `main` salvo emergencia.
6. **Historial:** evaluar purga de correo/ID de cuenta antiguos; el secreto de sesión anterior ya fue rotado.

---

## URLs y entornos

| Recurso | Valor |
|---|---|
| Preview v2 | `https://de8870zdv2cu4.cloudfront.net` |
| Tienda en producción | `https://afrodita-joyeria.com/` |
| API | `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com` |
| Admin | `/admin` (Cognito) |
| Tienda fuente | `https://ec-shop.store` |
| Brand Afrodita | `brand_id = 6` |
| Web stack | `AfroditaDevWeb` |

Variables de despliegue relevantes (GitHub): `AWS_ROLE_ARN`, `AWS_REGION`, `BUDGET_EMAIL`, `ADMIN_EMAIL`, `COGNITO_DOMAIN_PREFIX`, `CULQI_FAKE`, `CULQI_PUBLIC_KEY`, `CHECKOUT_DRY_RUN`; secreto `SESSION_SECRET`.

---

## Reglas para la siguiente sesión

- Leer `README.md`, `docs/16-prompt-continuacion.md`, `docs/18-ui-storefront.md` y `docs/15-pendientes-y-roadmap.md`.
- No versionar herramientas de agentes (`.agents/`, `skills-lock.json`); ya fueron retiradas del repo.
- No escribir secretos ni correos personales en el código; usar GitHub Variables/Secrets o SSM.
- No tocar DNS, dominio ni pagos reales sin confirmación explícita.
- Verificar con `pnpm check`, `pnpm lint`, `pnpm test`, `pnpm build`, `go test ./...` y `cdk synth`.
- Los cambios de frontend/infra empujan CI y despliegue al mergear a `main`; los docs no.
