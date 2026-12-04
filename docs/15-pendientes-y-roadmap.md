# Pendientes y roadmap

> Actualizado: 2026-12-04. Estado: v2 en producción en `afrodita-joyeria.com`; Culqi live + 3DS; reembolsos EC Shop → Afrodita sincronizados; Fathom activo. Pendiente: Libro de Reclamaciones y hardening.

## 1. Estado actual

| Área | Estado |
|---|---|
| Catálogo, sync y SEO | ✅ |
| Storefront SSR y UI (home, categoría, ficha, carrito, checkout, 404) | ✅ |
| Contenedor, header y footer consistentes | ✅ |
| Reseñas de tienda (marquee) | ✅ |
| Reseñas de producto | 🟡 0; falta activar el flujo real |
| Checkout, Culqi Custom Checkout + 3DS, SQS, DLQ y worker | ✅ live, pago real validado |
| Admin de solo lectura | ✅ |
| Secretos de despliegue y `SESSION_SECRET` | ✅ movidos a GitHub/SSM y rotados |
| Dominio / cutover | ✅ CloudFront + TLS + DNS |
| Correos transaccionales | 🟡 confirmación de compra vía EC Shop; falta validar y completar envío/reseñas |
| Reembolsos EC Shop → Afrodita | ✅ webhook HMAC, estado `refunded` y stock corregido |
| Analytics (Fathom) | ✅ script + eventos; falta moneda y validar tráfico real |
| Logs en vivo | ✅ documentados en `docs/22-logs-en-vivo.md` |
| Libro de Reclamaciones | ⏳ pendiente |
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
- [ ] Confirmar la suscripción de email del topic `CheckoutAlerts`.

### 2.3 Seguridad y configuración

- [x] `SESSION_SECRET` fuerte en GitHub Actions y rotado; sin fallback en el código.
- [x] Correos personales e ID de cuenta fuera de los defaults de infraestructura.
- [x] Secretos de despliegue en GitHub Variables/Secrets; `.env` fuera de Git.
- [x] Restringir CORS a los dominios reales.
- [ ] Revisar IAM de mínimo privilegio.
- [ ] Activar backups/PITR de DynamoDB.
- [ ] Revisar retención de logs.
- [ ] Dejar de usar el bypass de required checks; mergear por PR.
- [ ] Evaluar purga del historial Git (correo/ID de cuenta antiguos; el secreto de sesión ya fue rotado).

### 2.4 Legal y operación

- [x] Términos y condiciones (`/politicas/terminos-y-condiciones`).
- [x] Política de privacidad (`/politicas/privacidad`).
- [x] Política de envíos (`/politicas/envios`).
- [x] Política de devoluciones y reembolsos (`/politicas/devoluciones`).
- [x] Datos de la empresa y contacto (RUC, correo y WhatsApp de EC Shop).
- [x] Libro de reclamaciones virtual: formulario Afrodita + API EC Shop.
- [ ] Correos transaccionales operativos.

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

Hoy la cuenta tiene **10 ejecuciones concurrentes** y los assets pasan por el Lambda SSR. Eso puede producir **429** en la primera carga después de un deploy.

Opciones:

1. Subir la cuota de concurrencia (recomendado).
2. Mover `/_app/*` a un bucket S3 + CloudFront (recomendado a mediano plazo).
3. Mantener el cache actual de 1 año para assets y calentar la home después de cada deploy.

### 3.2 Cola y reconciliación

- Herramienta de **replay de DLQ** (reenviar mensajes).
- Pantalla/reporte de órdenes `sync_failed`.
- Reintento manual de una confirmación.
- Alarmas de:
  - errores del API,
  - errores del worker,
  - 5xx de CloudFront/API,
  - antigüedad de la cola.

### 3.3 Limpieza de órdenes

- `pending_payment` abandonadas.
- `reserved` huérfanas si el proceso muere entre reserva y cobro.
- `payment_failed` con retención definida.
- `sync_failed` con revisión manual.

### 3.4 Observabilidad

- Error tracking (Sentry, Bugsnag o CloudWatch con alertas).
- Dashboard de pedidos, pagos, cola y DLQ.
- Load test del checkout y worker.

---

## 4. Producto y contenido (P2)

### 4.1 Reseñas de producto

Hoy hay 10 reseñas globales de tienda y 0 reseñas de producto.

Plan:

1. Activar el flujo de solicitudes:
   ```bash
   php artisan reviews:send-product-review-requests --backfill
   ```
2. Moderar reseñas en el admin.
3. Añadir `AggregateRating` al JSON-LD cuando existan reseñas.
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

Hoy es de solo lectura. Evaluar:

- Marcar pedidos como enviados.
- Cancelar/reembolsar.
- Editar stock.
- Gestionar reseñas.
- Ver cola/DLQ y reintentar.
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

1. **Libro de Reclamaciones virtual.**
2. **Validar correo de compra con una orden nueva.**
3. **Hardening:** PITR/backups, IAM, alarmas, rate limit, headers y retención.
4. **Concurrencia/S3 assets.**
5. **Replay DLQ + reconciliación + limpieza de órdenes.**
6. **Fathom/SEO:** moneda, eventos y Search Console.
7. **Reseñas de producto.**
8. **WhatsApp chatbot (proyecto separado).**
9. **Mejoras de conversión y marketing.**

---

## 9. Criterios para considerar “producción lista”

- [x] Dominio con TLS y redirecciones.
- [x] Pago real probado de extremo a extremo.
- [x] Orden `paid → synced` visible en la tienda.
- [x] Reembolso EC Shop → Afrodita sincronizado.
- [ ] Correo de confirmación validado con una orden nueva.
- [ ] DLQ sin mensajes y alarmas suscritas.
- [ ] Backups y retención configurados.
- [ ] Libro de Reclamaciones publicado.
- [x] Políticas legales base publicadas.
- [x] CORS restringido.
- [ ] Concurrencia suficiente para el tráfico esperado.
