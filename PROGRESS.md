# Progreso — Afrodita Joyería v2

> Seguimiento del proyecto. Última actualización: **2026-12-03**. El agente debe leer este archivo, `README.md`, `docs/16-prompt-continuacion.md` y `docs/18-ui-storefront.md` al inicio de cada sesión.

## Estado actual

- **Fase:** v2 desplegada en AWS; cutover de dominio y pagos reales pendiente.
- **Último hito:** refresh completo del storefront (home, ficha, checkout, header/footer), endurecimiento de secretos y documentación de continuidad.
- **Preview AWS:** `https://de8870zdv2cu4.cloudfront.net` (HTTP 200).
- **Dominio comercial:** `https://afrodita-joyeria.com/` sigue apuntando al stack anterior (nginx/Laravel) hasta el cutover de DNS.
- **Tienda fuente:** `https://ec-shop.store` — catálogo, stock y pedidos.
- **Checkout:** implementado, en `CHECKOUT_DRY_RUN=true` con llaves de prueba.
- **Próximo paso:** cutover de dominio + Culqi live + hardening final.
- **Bloqueos:** DNS/TLS, pago controlado real y protección de rama (el push directo omite los checks).

---

## Cutover de dominio (en curso 2026-12-03)

- [x] Certificado ACM solicitado en `us-east-1` para `afrodita-joyeria.com` y `www.afrodita-joyeria.com`; pendiente validar los CNAME en Namecheap.
- [x] Páginas legales base adaptadas de EC Shop: privacidad, términos, devoluciones y envíos.
- [x] Datos de contacto y empresa unificados con EC Shop (`soporte@ec-shop.store`, +51 970 866 290, RUC 10419326939).
- [x] `301` de `/login` al inicio, porque la v2 no tiene cuentas de cliente.
- [x] Sitemap incluye el índice de políticas y las cuatro páginas legales.
- [ ] Validar el certificado ACM en Namecheap.
- [ ] Configurar aliases de CloudFront, redirect `www` → apex, CORS restringido y `ADMIN_BASE_URL`.
- [ ] Cambiar el DNS de Namecheap a CloudFront.
- [ ] Libro de reclamaciones virtual.
- [x] Fathom Analytics configurado con Site ID `AUSAECXA`; script SPA y eventos de ecommerce desplegados.
- [ ] Configurar la moneda del sitio en Fathom y validar pageviews/eventos con tráfico real.
- [x] Checkout migrado a Culqi Custom Checkout + Culqi3DS, con antifraude y reintento sobre orden reservada.
- [x] Llaves live cargadas, `CHECKOUT_DRY_RUN=false` y cobro real validado con 3DS.
- [x] Reembolsos EC Shop → Afrodita por webhook HMAC; estado local `refunded`.
- [x] Confirmación de compra por correo desde EC Shop en órdenes de integración.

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
| 0 — Preparación | 🟡 DNS/baseline/evidencias pendientes |
| 1 — Calidad base | ✅ (Playwright y lefthook pendientes) |
| 2 — Infra base | ✅ |
| 3 — Catálogo + sync | ✅ (alarma stale pendiente) |
| 4 — Storefront | ✅ (Lighthouse pendiente) |
| 5 — Checkout | 🟡 UI/backend listos; cobro real pendiente |
| 6 — Admin | ✅ solo lectura |
| 7 — Hardening | 🟡 secretos rotados; faltan CORS, IAM, PITR, rate limit, headers y pruebas de carga |
| 8 — Cutover + STAR | 🟡 README y About listos; faltan DNS, Culqi live, Fathom y release |

---

## Próximos pasos priorizados

1. **Cutover de dominio:** ACM, alias CloudFront, Route 53/Namecheap, `SITE_URL`, callbacks de Cognito, cookies/CORS y redirects.
2. **Culqi live:** secret en SSM, llave pública live, `CHECKOUT_DRY_RUN=false`, pago controlado y verificación de orden `synced`.
3. **Hardening:** CORS restringido, IAM mínimo, PITR/backups, alarmas de API/worker/5xx, rate limiting y headers de seguridad.
4. **Concurrencia/assets:** subir cuota de Lambda y evaluar `/_app/*` en S3 + CloudFront.
5. **Reseñas de producto:** activar `reviews:send-product-review-requests` y moderación.
6. **Correos transaccionales:** SES, DKIM/SPF/DMARC y envío asíncrono.
7. **Operación:** replay de DLQ, reconciliación `sync_failed`, limpieza de órdenes.
8. **Gobierno del repo:** usar PR y exigir checks; no volver a pushear directo a `main` salvo emergencia.
9. **Historial:** evaluar purga de correo/ID de cuenta antiguos; el secreto de sesión anterior ya fue rotado.

---

## URLs y entornos

| Recurso | Valor |
|---|---|
| Preview v2 | `https://de8870zdv2cu4.cloudfront.net` |
| Tienda actual (legacy hasta cutover) | `https://afrodita-joyeria.com/` |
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
