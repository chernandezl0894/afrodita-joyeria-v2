# Pendientes y roadmap

> Actualizado: 2026-12-03. Estado: v2 desplegada en AWS; UI completa; checkout en modo prueba; certificado ACM emitido y dominio pendiente de cutover.

## 1. Estado actual

| Área | Estado |
|---|---|
| Catálogo, sync y SEO | ✅ |
| Storefront SSR y UI (home, categoría, ficha, carrito, checkout, 404) | ✅ |
| Contenedor, header y footer consistentes | ✅ |
| Reseñas de tienda (marquee) | ✅ |
| Reseñas de producto | 🟡 0; falta activar el flujo real |
| Checkout, Culqi Custom Checkout + 3DS, SQS, DLQ y worker | ✅ en modo prueba; falta llaves live |
| Admin de solo lectura | ✅ |
| Secretos de despliegue y `SESSION_SECRET` | ✅ movidos a GitHub y rotados |
| Dominio / cutover | ⏳ el dominio sigue en el stack anterior |
| Correos transaccionales | 🟡 confirmación de compra vía EC Shop; faltan envío, reseñas y recuperación |
| Reembolsos EC Shop → Afrodita | ✅ webhook HMAC y estado `refunded` |
| Analytics (Fathom) | ✅ script + eventos; falta moneda y validar tráfico real |
| WhatsApp / chatbot | ⏳ propuesto |
| Documentación de continuidad | ✅ README, PROGRESS, docs/16, docs/18 |

URLs actuales:

- Preview v2: `https://de8870zdv2cu4.cloudfront.net`
- Tienda actual: `https://afrodita-joyeria.com/` (legacy hasta cutover)
- API: `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com`
- Admin: `/admin`
- Tienda fuente: `https://ec-shop.store`
- Brand Afrodita: `brand_id = 6`

Modo actual:

- `CHECKOUT_DRY_RUN=true`
- Culqi con llaves de prueba
- SQS/DLQ desplegados, pero sin mensajes mientras el checkout esté en dry-run
- `SESSION_SECRET` fuerte en GitHub Actions, sin fallback en el código

---

## 2. Bloqueantes antes de producción (P0)

### 2.1 Dominio y cutover

- Asociar dominio y certificado TLS a CloudFront.
- Crear/validar hosted zone y registros DNS.
- Redirigir el dominio antiguo al nuevo (301) cuando corresponda.
- Actualizar:
  - `SITE_URL`
  - `ADMIN_BASE_URL`
  - callbacks y logout de Cognito
  - `PUBLIC_API_BASE_URL` si se publica un dominio de API
- Revisar cookies, `SameSite`, CORS y `Origin` de checkout.

### 2.2 Pagos reales

- Guardar la secret key **live** de Culqi en SSM.
- Configurar `CULQI_PUBLIC_KEY` live y `CULQI_FAKE=false`.
- Pasar `CHECKOUT_DRY_RUN=false`.
- Hacer un pago controlado y verificar:
  - orden local `paid`
  - worker SQS la pasa a `synced`
  - orden visible y pagada en `ec-shop.store`
- Confirmar la suscripción de email del topic `CheckoutAlerts`.

### 2.3 Seguridad y configuración

- [x] `SESSION_SECRET` fuerte en GitHub Actions y rotado; sin fallback en el código.
- [x] Correos personales e ID de cuenta fuera de los defaults de infraestructura.
- [x] Secretos de despliegue en GitHub Variables/Secrets; `.env` fuera de Git.
- [ ] Restringir CORS a los dominios reales (hoy `*`).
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
- [ ] Libro de reclamaciones virtual (Perú).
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

1. **Cutover del dominio + Cognito + variables.**
2. **Culqi live + `CHECKOUT_DRY_RUN=false` + pago controlado.**
3. **Concurrencia/S3 assets + alarmas + backups.**
4. **Correos transaccionales con SES.**
5. **Replay DLQ + reconciliación + limpieza de órdenes.**
6. **Reseñas de producto.**
7. **WhatsApp chatbot (proyecto separado).**
8. **Mejoras de conversión y marketing.**

---

## 9. Criterios para considerar “producción lista”

- Dominio con TLS y redirecciones.
- Pago real probado de extremo a extremo.
- Orden `paid → synced` visible en la tienda.
- Correo de confirmación recibido.
- DLQ sin mensajes y alarmas suscritas.
- Backups y retención configurados.
- Políticas legales publicadas.
- CORS restringido.
- Concurrencia suficiente para el tráfico esperado.
