# 27 — Correos transaccionales con Amazon SES

> Estado: **diseño listo, implementación pendiente**. Requiere verificar el dominio en SES y
> publicar registros DNS (DKIM/SPF/DMARC), acciones que se hacen fuera de este repositorio.
>
> Actualizado: 2026-12-06.

## 1. Objetivo

Enviar correos desde el dominio propio (`pedidos@afrodita-joyeria.com`, `soporte@...`) en lugar de
depender solo de la tienda principal:

- Confirmación de pago.
- Pedido enviado + tracking.
- Solicitud de reseña.
- Recuperación de carrito (solo con consentimiento).
- Respuesta de soporte.

Hoy EC Shop envía `ApprovedOrder` y `OrderPlaced`; no se debe duplicar la confirmación hasta migrar
ese flujo o acordar quién envía qué.

## 2. Arquitectura propuesta

```text
checkout-worker (SQS)
  → email.Send(template, order)
  → SES v2 SendEmail
  → SNS: bounces / complaints
  → CloudWatch: métricas y alarmas
```

- El envío ocurre **después** de que la orden quedó `synced`; un fallo de correo nunca revierte el pago.
- Idempotencia por `orderId + template`: guardar `emailSentAt` en la orden o una clave
  `EMAIL#<orderId>#<template>` en DynamoDB.
- Reintentos con SQS dedicada si el volumen crece; para el volumen actual, el worker ya es asíncrono.

## 3. Prerrequisitos en AWS/DNS

1. Verificar el dominio en SES (región `us-east-1`).
2. Publicar los 3 CNAME de DKIM que entrega SES.
3. Configurar SPF (`v=spf1 include:amazonses.com ~all`) y DMARC (`p=none` al inicio).
4. Configurar MAIL FROM personalizado (`mail.afrodita-joyeria.com`) si se quiere alinear el remitente.
5. Solicitar salida del sandbox de SES (producción).
6. Configurar notificaciones de rebotes/quejas con SNS.

## 4. Recursos CDK (propuesta)

En un stack `AfroditaDevEmail` o dentro de `CheckoutStack`:

- `aws_ses.EmailIdentity` para el dominio.
- `aws_ses.ConfigurationSet` con reputación y event destination a SNS.
- Topic SNS `EmailBounces` con suscripción al correo de alertas.
- IAM para la Lambda del worker: `ses:SendEmail`, `ses:SendRawEmail` sobre la identidad.
- Variables: `EMAIL_FROM`, `EMAIL_FROM_NAME`, `EMAIL_ENABLED`, `SES_REGION`.

El WAF y SES tienen costo fijo; validar contra el presupuesto de $5/mes antes de activar.

## 5. Plantillas

- `order-paid`: resumen, total, método de envío y enlace a `/gracias?token=...`.
- `order-shipped`: operador, tracking y fecha estimada.
- `review-request`: enlace a la ficha del producto; solo si la orden está `synced` y entregada.
- `abandoned-cart`: solo con opt-in explícito.

Requisitos:

- HTML + texto plano.
- Sin datos de tarjeta ni CVV.
- `Reply-To` real y `List-Unsubscribe` en marketing.
- Enlaces absolutos al dominio público.

## 6. Plan de implementación

1. Verificar dominio/DKIM y salir del sandbox (externo).
2. Crear el paquete `backend/internal/email` con interfaz `Sender` y adaptador SES v2.
3. Añadir la plantilla `order-paid` y enviarla desde el worker tras `synced`.
4. Guardar idempotencia y registrar `email.sent` / `email.failed` en logs JSON.
5. Añadir alarmas de rebotes/quejas y un dashboard de envíos.
6. Migrar envío, reseñas y carrito abandonado en fases.

## 7. Criterios de aceptación

- Un correo de prueba llega a Gmail/Outlook sin spam.
- DKIM/SPF/DMARC en `pass` en el encabezado.
- Un reintento del worker no duplica el correo.
- Un fallo de SES no cambia el estado de la orden ni bloquea el checkout.
- Rebotes y quejas generan alerta.
