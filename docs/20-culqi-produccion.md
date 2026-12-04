# 20 — Culqi en producción

> Actualizado: 2026-12-03. Runbook para pasar de `CHECKOUT_DRY_RUN=true` a cobros reales con Culqi.

> **Estado 2026-12-04:** Culqi live activo. Pago real validado (`chr_live_...`), orden `synced` y reembolso sincronizado desde EC Shop. Si la tarjeta usada no disparó 3DS, falta una prueba explícita con una tarjeta que lo requiera.

## 1. Estado del código

El checkout ya contempla:

- **Custom Checkout** (`https://js.culqi.com/checkout-js`) en lugar de Checkout V4.
- **Culqi3DS** (`https://3ds.culqi.com`) para autenticación 3DS.
- `device_finger_print_id` y `antifraud_details`.
- Detección de `action_code=REVIEW` / `AUTENTICAR`.
- Reintento del cargo con `authentication_3DS` sobre la misma orden reservada.
- Cancelación de la reserva si el cliente abandona o falla el 3DS.
- Estado local `reserved` para no duplicar la orden en `ec-shop.store`.

## 2. Precondiciones

- Cuenta Culqi aprobada para producción.
- Llave pública live: `pk_live_...`.
- Llave secreta live: `sk_live_...`.
- El dominio `https://afrodita-joyeria.com` ya está sirviendo la v2.
- `MAINSTORE_TOKEN` y `MAINSTORE_BRAND_ID` siguen funcionando.

## 3. Guardar la llave secreta en SSM

No pegues la llave secreta en el chat, en un archivo del repo ni en un commit. Usa este comando en tu terminal:

```bash
read -s CULQI_SECRET
aws ssm put-parameter \
  --name /afrodita/dev/culqi/secret-key \
  --type SecureString \
  --value "$CULQI_SECRET" \
  --overwrite \
  --region us-east-1 \
  --profile chernandezl
unset CULQI_SECRET
```

Verifica solo el nombre y la fecha, no el valor:

```bash
aws ssm describe-parameters \
  --region us-east-1 \
  --profile chernandezl \
  --parameter-filters "Key=Name,Option=Equals,Values=/afrodita/dev/culqi/secret-key" \
  --query 'Parameters[].{Name:Name,Type:Type,LastModified:LastModifiedDate}'
```

## 4. Configurar la llave pública live

La llave pública sí puede ir en GitHub Variables:

```bash
gh variable set CULQI_PUBLIC_KEY \
  --body "pk_live_..." \
  -R chernandezl0894/afrodita-joyeria-v2
```

## 5. Activar el cobro real

Solo después de guardar el secreto live:

```bash
gh variable set CULQI_FAKE --body "false" -R chernandezl0894/afrodita-joyeria-v2
gh variable set CHECKOUT_DRY_RUN --body "false" -R chernandezl0894/afrodita-joyeria-v2
```

Luego desplegar:

```bash
git push origin main
```

El workflow `infra.yml` despliega la Lambda del API y la web con las nuevas variables.

## 6. Pago controlado

Haz una compra real de **monto mínimo** con una tarjeta de prueba controlada:

1. Agrega una pieza de bajo precio.
2. Completa el checkout con tus datos.
3. Confirma el pago.
4. Si aparece 3DS, completa la autenticación.
5. Verifica:
   - la página de gracias muestra pago confirmado;
   - la orden local queda `paid` y luego `synced`;
   - la orden aparece pagada en `ec-shop.store`;
   - no hay mensajes en la DLQ.
6. Reembolsa la compra desde el panel de Culqi.

## 7. Verificación de la orden

```bash
curl -s "https://deqifh3xn5.execute-api.us-east-1.amazonaws.com/v1/orders/<token>" | jq
```

Estados esperados:

| Estado | Significado |
|---|---|
| `pending_payment` | Orden local creada, aún sin cargo |
| `reserved` | Stock reservado en la tienda principal, esperando 3DS |
| `paid` | Culqi cobró, pendiente de sincronizar |
| `synced` | Pago confirmado en `ec-shop.store` |
| `payment_failed` | Cargo rechazado o 3DS fallido |
| `sync_failed` | Cobro exitoso, fallo al confirmar en la tienda principal |

## 8. Rollback

Para volver a modo prueba:

```bash
gh variable set CHECKOUT_DRY_RUN --body "true" -R chernandezl0894/afrodita-joyeria-v2
```

Y desplegar. El modo prueba no cobra ni reserva stock.

También puedes volver a una llave pública de integración y a un secreto `sk_test_...` en SSM.

## 9. Checklist de salida a producción

- [x] Secreto `sk_live_...` en SSM.
- [x] `CULQI_PUBLIC_KEY=pk_live_...`.
- [x] `CULQI_FAKE=false`.
- [x] `CHECKOUT_DRY_RUN=false`.
- [x] Deploy verde.
- [x] Pago real de monto mínimo aprobado.
- [ ] 3DS probado explícitamente con una tarjeta que lo requiera (si la prueba inicial no lo disparó).
- [x] Orden `paid → synced` y visible en `ec-shop.store`.
- [x] Reembolso de la prueba realizado y sincronizado con Afrodita.
- [ ] DLQ vacía verificada después de tráfico real.
- [ ] Alarmas de checkout revisadas.

## 10. Pendientes operativos

- Limpieza de órdenes `pending_payment` y `reserved` abandonadas.
- Reintento manual de `sync_failed`.
- Replay de DLQ.
- Webhooks de Culqi si se decide usarlos para reconciliación.
