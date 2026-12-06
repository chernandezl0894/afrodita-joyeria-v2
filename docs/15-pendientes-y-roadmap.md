# Pendientes y roadmap

> Actualizado: 2026-12-06. Estado: v2 en producción en `afrodita-joyeria.com`; Culqi live + 3DS; reembolsos EC Shop → Afrodita sincronizados; Libro de Reclamaciones, hardening y correo de compra validados; Fathom activo con moneda `PEN`; Search Console configurado. Pendiente: correos propios con SES, reseñas de producto y WAF opcional.

## 1. Estado actual

| Área | Estado |
|---|---|
| Catálogo, sync y SEO | ✅ |
| Storefront SSR y UI (home, categoría, ficha, carrito, checkout, 404) | ✅ |
| Contenedor, header y footer consistentes | ✅ |
| Reseñas de tienda (marquee) | ✅ |
| Reseñas de producto | 🟡 0; JSON-LD listo; falta activar el flujo de solicitud en EC Shop |
| Checkout, Culqi Custom Checkout + 3DS, SQS, DLQ y worker | ✅ live, pago real validado |
| Admin de solo lectura | ✅ |
| Secretos de despliegue y `SESSION_SECRET` | ✅ movidos a GitHub/SSM y rotados |
| Dominio / cutover | ✅ CloudFront + TLS + DNS |
| Correos transaccionales | 🟡 confirmación de compra vía EC Shop; falta validar y completar envío/reseñas |
| Reembolsos EC Shop → Afrodita | ✅ webhook HMAC, estado `refunded` y stock corregido |
| Analytics (Fathom) | ✅ script + eventos; moneda `PEN` confirmada; validar tráfico real |
| Logs en vivo | ✅ documentados en `docs/22-logs-en-vivo.md` |
| Libro de Reclamaciones | ✅ formulario + API EC Shop |
| Hardening | ✅ PITR, logs, alarmas, rate limit, headers, limpieza, IAM acotado, DLQ y reconciliación |
| WhatsApp / chatbot | ⏳ propuesto |
| Documentación de continuidad | ✅ README, PROGRESS, docs/16, docs/18, docs/22 |

URLs actuales:

- Producción: `https://afrodita-joyeria.com/`
- Preview v2: `https://de8870zdv2cu4.cloudfront.net`
- API: `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com`
- Admin: `/admin`
- Tienda fuente: `https://ec-shop.store`
- Brand Afrodita: `brand_id = 6`

Modo actual:

- `CHECKOUT_DRY_RUN=false`
- Culqi live + Culqi3DS
- SQS/DLQ operativos
- `SESSION_SECRET` fuerte en GitHub Actions, sin fallback en el código
- Webhook EC Shop → Afrodita con HMAC

---

## 2. Producción y pendientes P0

### 2.1 Dominio y cutover

- [x] Dominio y certificado TLS en CloudFront.
- [x] DNS en Namecheap apuntando a CloudFront.
- [x] Redirect `www` → apex.
- [x] `SITE_URL`, `ADMIN_BASE_URL` y callbacks de Cognito.
- [x] CORS restringido y cookies de sesión revisadas.

### 2.2 Pagos reales

- [x] Secret key live en SSM.
- [x] `CULQI_PUBLIC_KEY` live y `CULQI_FAKE=false`.
- [x] `CHECKOUT_DRY_RUN=false`.
- [x] Pago real validado y reembolsado.
- [x] Worker SQS y orden `synced` verificados.
- [x] Confirmar la suscripción de email del topic `CheckoutAlerts`.

### 2.3 Seguridad y configuración

- [x] `SESSION_SECRET` fuerte en GitHub Actions y rotado; sin fallback en el código.
- [x] Correos personales e ID de cuenta fuera de los defaults de infraestructura.
- [x] Secretos de despliegue en GitHub Variables/Secrets; `.env` fuera de Git.
- [x] Restringir CORS a los dominios reales.
- [x] Revisar IAM de mínimo privilegio: deploy usa el rol acotado; admin queda como break-glass.
- [x] Activar backups/PITR de DynamoDB.
- [x] Revisar retención de logs (14 días en Lambda/API).
- [ ] Dejar de usar el bypass de required checks; mergear por PR.
- [ ] Evaluar purga del historial Git (correo/ID de cuenta antiguos; el secreto de sesión ya fue rotado).

### 2.4 Legal y operación

- [x] Términos y condiciones (`/politicas/terminos-y-condiciones`).
- [x] Política de privacidad (`/politicas/privacidad`).
- [x] Política de envíos (`/politicas/envios`).
- [x] Política de devoluciones y reembolsos (`/politicas/devoluciones`).
- [x] Datos de la empresa y contacto (RUC, correo y WhatsApp de EC Shop).
- [x] Libro de reclamaciones virtual: formulario Afrodita + API EC Shop.
- [ ] Correos propios desde `afrodita-joyeria.com` con SES (diseño en [`27 — Correos con SES`](27-correos-ses.md)).

### 2.5 Reglas de negocio pendientes

- Envío gratis por compras mayores a un monto (la tienda antigua lo tenía).
- Boleta/factura electrónica y RUC.
- IGV y desglose de impuestos.
- Métodos de envío: delivery, recojo en tienda, motorizado Lima.
- Cupones/descuentos.
- Métodos de pago adicionales: Yape, PagoEfectivo, cuotas.

---

## 3. Fiabilidad y operación (P1)

### 3.1 Concurrencia de Lambda y assets

- [x] Cuota de concurrencia de Lambda subida de **10 a 1.000**.
- [x] `/_app/*`, favicons, logo y `og-default.jpg` servidos desde **S3 + CloudFront** (OAC), no desde el Lambda SSR.
- [x] El deploy construye `frontend/build/client` antes de `cdk synth/deploy`.

### 3.2 Cola y reconciliación

- [x] Herramienta de **replay de DLQ** (`backend/cmd/replay-dlq`, con `-dry-run`).
- [x] Reintento automático horario de órdenes `sync_failed` desde la Lambda de cleanup.
- [x] Alarmas de errores del API, throttles, latencia, errores del worker, 5xx de CloudFront/API y antigüedad de la cola.
- [x] Pantalla de órdenes `sync_failed` en `/admin/ordenes?status=sync_failed` con reintento manual por orden.

### 3.3 Limpieza de órdenes

- [x] `pending_payment` abandonadas (TTL de 7 días + cleanup).
- [x] `reserved` huérfanas si el proceso muere entre reserva y cobro.
- [x] `payment_failed` con retención de 30 días vía DynamoDB TTL.
- [x] `sync_failed` con revisión manual y reintento desde el admin.

### 3.4 Observabilidad

- [x] Dashboards de API, checkout (cola/DLQ/worker) y web en CloudWatch.
- [x] Alarmas de throttles, latencia y 5xx con ventanas M-de-N.
- [x] Error tracking con CloudWatch (logs JSON con `request_id`). Sentry/Bugsnag queda como mejora opcional.
- [x] Guía y script de load test en [`28 — Observabilidad y load test`](28-observabilidad-y-load-test.md); ejecución pendiente contra entorno de prueba.

---

## 4. Producto y contenido (P2)

### 4.1 Reseñas de producto

Hoy hay 10 reseñas globales de tienda y 0 reseñas de producto.

Plan:

1. Activar el flujo de solicitudes en EC Shop (repo Laravel, fuera de este repo):
   ```bash
   php artisan reviews:send-product-review-requests --backfill
   ```
2. Moderar reseñas en EC Shop.
3. [x] `review` y `AggregateRating` ya se generan en el JSON-LD cuando hay reseñas de producto.
4. Valorar fotos en reseñas.

### 4.2 Catálogo y conversión

- Buscador.
- Filtros por categoría, material, talla y precio.
- Favoritos / wishlist.
- Guía de tallas interactiva.
- “Vistos recientemente”.
- Aviso de stock.
- Productos relacionados por categoría/estilo.
- Cupones y campañas.
- Página de colecciones.

### 4.3 Admin

Sigue siendo de solo lectura salvo el reintento de sync. Evaluar:

- [x] Ver órdenes `sync_failed` y reintentar el sync por orden.
- Marcar pedidos como enviados.
- Cancelar/reembolsar.
- Editar stock.
- Gestionar reseñas.
- Ver cola/DLQ y reintentar mensajes.
- Descargar reportes.

---

## 5. Correos transaccionales desde el dominio de Afrodita

### Recomendación

Usar **Amazon SES** por estar ya en AWS, coste bajo y control de dominio.

### Dominio

- Verificar el dominio en SES.
- Configurar DKIM, SPF y DMARC.
- Configurar MAIL FROM personalizado.
- Solicitar salida del sandbox de SES.
- Configurar bounce/complaint handling con SNS.

### Correos

- Confirmación de pedido.
- Pago confirmado.
- Pedido enviado + tracking.
- Solicitud de reseña.
- Recuperación de carrito (solo con consentimiento).
- Respuesta de soporte.

### Implementación

- Servicio de email en Go o worker dedicado.
- Plantillas HTML/texto.
- Envío asíncrono con SQS (no bloquear checkout).
- Idempotencia por `orderId + template`.
- From: `pedidos@afrodita-joyeria.com`, `soporte@...`.
- Reply-To real.
- Registro de envíos y errores.

No hace falta un proyecto separado: puede vivir en el backend/worker actual.

---

## 6. WhatsApp / chatbot de atención

### Recomendación

Crear un **servicio separado en Python**, reutilizable para `ec-shop.store` y Afrodita.

### Por qué separado

- WhatsApp requiere webhooks, verificación de firma, sesiones y posiblemente procesos de larga duración.
- Python tiene mejor ecosistema para LLM/RAG y automatización.
- Se puede desplegar y escalar independientemente del storefront.
- Evita mezclar runtime Go/Svelte con el bot.
- Permite multi-marca con un `tenant` (Afrodita / EC Shop).

### Arquitectura propuesta

```text
WhatsApp Cloud API
  → API Gateway / webhook
  → FastAPI (Lambda + Mangum o ECS Fargate)
  → SQS para trabajos largos
  → DynamoDB para conversaciones y estado
  → LLM + RAG (políticas, productos, reseñas)
  → herramientas internas:
       - consultar pedido
       - consultar stock
       - recomendar producto
       - derivar a humano
```

### MVP por fases

1. FAQ: envíos, materiales, cuidados, tallas, cambios.
2. Estado de pedido por número/teléfono.
3. Recomendación de productos.
4. Handoff a humano.
5. Campañas y recuperación de carrito (opt-in).

### Requisitos

- WhatsApp Business Platform (Meta) o proveedor tipo 360dialog/Twilio.
- Webhook con verificación de firma.
- Ventana de 24 horas y plantillas aprobadas.
- Opt-in y privacidad.
- No pedir datos de tarjeta por chat.
- Rate limiting y logs.

---

## 7. Mejoras futuras para ecommerce de joyería en Perú

### Pagos

- Yape, PagoEfectivo, transferencia.
- Cuotas sin interés.
- 3D Secure.
- Webhooks de Culqi y reconciliación.
- Reembolsos y notas de crédito.

### Envíos

- Integración Olva Courier / Shalom.
- Motorizado en Lima.
- Tracking automático.
- Fechas estimadas por provincia.
- Recojo en tienda.

### Facturación

- Boleta/factura electrónica SUNAT.
- RUC y razón social.
- Integración con proveedor de facturación.

### Marketing

- Google Shopping / Merchant Center.
- Catálogo de Meta y TikTok.
- Email marketing.
- Carrito abandonado.
- Programa de referidos.
- Gift cards.
- Fidelización.

### Confianza

- Reseñas con fotos.
- Garantía y certificado de plata 925.
- Política de devoluciones clara.
- Pago seguro visible.
- Libro de reclamaciones.

### Experiencia

- Búsqueda y filtros.
- Guía de tallas.
- Wishlist.
- Comparador.
- Contenido editorial (blog/cuidados).
- Chatbot y atención por WhatsApp.

### Analítica

- GA4 / Fathom.
- Meta Pixel y eventos de compra.
- Consentimiento de cookies.
- Search Console.
- Core Web Vitals.

---

## 8. Orden recomendado

1. **Correos propios con SES** (requiere verificar dominio/DKIM y salir del sandbox).
2. **Reseñas de producto** (activar solicitudes en EC Shop y moderar).
3. **WAF** si el abuso vuelve a subir (opt-in por costo).
4. **WhatsApp chatbot (proyecto separado).**
5. **Mejoras de conversión y marketing.**

---

## 9. Criterios para considerar “producción lista”

- [x] Dominio con TLS y redirecciones.
- [x] Pago real probado de extremo a extremo.
- [x] Orden `paid → synced` visible en la tienda.
- [x] Reembolso EC Shop → Afrodita sincronizado.
- [x] Correo de confirmación validado con una orden nueva.
- [x] DLQ sin mensajes y alarmas suscritas.
- [x] Backups y retención configurados (PITR + logs de 14 días).
- [x] Libro de Reclamaciones publicado.
- [x] Políticas legales base publicadas.
- [x] CORS restringido.
- [x] Concurrencia suficiente para el tráfico esperado (cuota 1.000).
