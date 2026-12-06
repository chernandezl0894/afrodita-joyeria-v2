# 07 — Correos transaccionales con Amazon SES

> Estado: **diseño listo, implementación pendiente**. Requiere verificar el dominio en SES y
> publicar DKIM/SPF/DMARC, acciones fuera de este repositorio. Última actualización: 2026-12-06.

## 1. Objetivo

Enviar desde el dominio propio (`pedidos@afrodita-joyeria.com`, `soporte@...`) en lugar de depender
solo de EC Shop:

- Confirmación de pago.
- Pedido enviado + tracking.
- Solicitud de reseña.
- Recuperación de carrito (solo con consentimiento).
- Respuesta de soporte.

Hoy EC Shop envía `ApprovedOrder` y `OrderPlaced`. No duplicar la confirmación hasta migrar ese flujo
o acordar quién envía qué.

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
- Reintentos con SQS dedicada si el volumen crece; el worker actual ya es asíncrono.

## 3. Prerrequisitos AWS/DNS

1. Verificar el dominio en SES (`us-east-1`).
2. Publicar los 3 CNAME de DKIM.
3. SPF (`v=spf1 include:amazonses.com ~all`) y DMARC (`p=none` al inicio).
4. MAIL FROM personalizado (`mail.afrodita-joyeria.com`) si se quiere alinear el remitente.
5. Solicitar salida del sandbox de SES.
6. Configurar rebotes/quejas con SNS.

## 4. Recursos CDK

- `aws_ses.EmailIdentity` para el dominio.
- `aws_ses.ConfigurationSet` con event destination a SNS.
- Topic SNS `EmailBounces` suscrito al correo de alertas.
- IAM del worker: `ses:SendEmail`, `ses:SendRawEmail` sobre la identidad.
- Variables: `EMAIL_FROM`, `EMAIL_FROM_NAME`, `EMAIL_ENABLED`, `SES_REGION`.

SES tiene costo variable bajo; el WAF y otros recursos con costo fijo deben validarse contra el
presupuesto de $5/mes.

## 5. Plantillas

- `order-paid`: resumen, total, envío y enlace a `/checkout/gracias/<token>`.
- `order-shipped`: operador, tracking y fecha estimada.
- `review-request`: enlace a la ficha del producto; solo si la orden está entregada.
- `abandoned-cart`: solo con opt-in explícito.

Requisitos: HTML + texto plano, sin datos de tarjeta/CVV, `Reply-To` real, enlaces absolutos y
`List-Unsubscribe` en marketing.

## 6. Plan de implementación

1. Verificar dominio/DKIM y salir del sandbox (externo).
2. Crear `backend/internal/email` con interfaz `Sender` y adaptador SES v2.
3. Añadir `order-paid` y enviarlo desde el worker tras `synced`.
4. Guardar idempotencia y registrar `email.sent` / `email.failed` en logs JSON.
5. Alarmas de rebotes/quejas y dashboard de envíos.
6. Migrar envío, reseñas y carrito abandonado en fases.

## 7. Criterios de aceptación

- Un correo de prueba llega a Gmail/Outlook sin spam.
- DKIM/SPF/DMARC en `pass`.
- Un reintento del worker no duplica el correo.
- Un fallo de SES no cambia el estado de la orden ni bloquea el checkout.
- Rebotes y quejas generan alerta.
