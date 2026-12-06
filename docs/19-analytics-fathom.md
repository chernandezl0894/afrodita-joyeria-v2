# 19 — Analytics con Fathom

> Actualizado: 2026-12-06. Fathom es la analítica del storefront: cookieless, sin banner de consentimiento para analytics y con eventos de ecommerce. Site ID activo: `AUSAECXA`. Moneda del sitio: `PEN` (confirmada por soporte de Fathom).

## 1. Qué necesitas para activarlo

1. Crear una cuenta en [Fathom](https://usefathom.com/).
2. Crear un sitio para `afrodita-joyeria.com`.
3. Copiar el **Site ID** (por ejemplo `ABCDEFG`).
4. Configurarlo como variable de GitHub:

```text
FATHOM_SITE_ID=ABCDEFG
```

En el frontend se expone como `PUBLIC_FATHOM_SITE_ID`. Si está vacío, el script no se carga y no se envía ningún evento.

5. En el dashboard de Fathom, definir la moneda:
   - `Settings → Sitio → Events → Default currency`.
   - Fathom confirmó por correo que acepta **`PEN`** como moneda peruana. Usar `PEN` (no `peso`).
   - Alternativa: asignar `PEN` solo al evento `Purchase` y dejar el resto sin valor.
   - No hace falta cambiar el código: el script envía `_value` en centavos y la moneda se configura en el dashboard.

No se necesita token de API para tracking. El token de API solo sirve para reportes o administración server-side.

## 2. Cómo está implementado en el proyecto

Archivo principal:

```text
frontend/src/lib/analytics.ts
```

- El script se inyecta una sola vez desde `+layout.svelte` con `initAnalytics()`.
- URL del script: `https://cdn.usefathom.com/script.js`.
- Atributos:
  - `data-site`: Site ID.
  - `data-spa="auto"`: detecta History API, que es lo que usa SvelteKit.
- Si `PUBLIC_FATHOM_SITE_ID` está vacío, todo queda desactivado.
- Los eventos que se disparan antes de que cargue el script quedan en cola.

Variables:

| Variable | Dónde vive | Uso |
|---|---|---|
| `FATHOM_SITE_ID` | GitHub Variables | Se pasa a CDK |
| `PUBLIC_FATHOM_SITE_ID` | Lambda / `.env` local | La lee el frontend |
| `PUBLIC_FATHOM_SITE_ID` | `frontend/.env.example` | Placeholder local |

## 3. Eventos esenciales implementados

Los valores se envían en **centavos**, igual que los precios del proyecto.

| Evento | Cuándo se dispara | Valor |
|---|---|---|
| `Product view` | Al abrir una ficha de producto | Precio de la variante |
| `Add to cart` | Al agregar una pieza | Precio × cantidad |
| `View cart` | Al abrir el carrito con artículos | Subtotal |
| `Remove from cart` | Al quitar una pieza | Precio × cantidad |
| `Begin checkout` | Al entrar al checkout con carrito | Subtotal |
| `Purchase` | En la página de gracias, solo si el pago está confirmado | Total del pedido |
| `Contact WhatsApp` | Al pulsar “Consultar por WhatsApp” en una ficha | Sin valor |

`Purchase` se protege con `localStorage` por `publicToken` para no duplicarlo al refrescar la página de gracias.

### Nombres de eventos

- Usar nombres legibles y estables: `Add to cart`, `Purchase`.
- Evitar caracteres especiales y emojis.
- No incluir datos personales.
- No crear un evento por producto: usa pageviews de Fathom para ver qué producto se visitó y eventos genéricos para el embudo.

## 4. API del script (client-side)

Una vez cargado el script:

```js
fathom.trackEvent('Add to cart', { _value: 12900 });
```

- El nombre es obligatorio.
- `_value` es opcional y va en centavos.
- `fathom.trackPageview()` existe para SPAs que manejan el routing manualmente. En este proyecto usamos `data-spa="history"`, así que no hace falta llamarlo.
- No uses `trackGoal`: está deprecado desde octubre de 2023. Usa `trackEvent`.

Documentación oficial:

- [Embed script](https://usefathom.com/docs/script/embed)
- [Advanced script settings](https://usefathom.com/docs/script/script-advanced)
- [Events](https://usefathom.com/docs/events/overview)
- [Ecommerce conversions](https://usefathom.com/docs/events/ecommerce-conversions)

## 5. API v1 de Fathom (server-side)

Base URL:

```text
https://api.usefathom.com/v1
```

Autenticación:

```http
Authorization: Bearer YOUR_API_TOKEN
Accept: application/json
```

El token se crea en [https://app.usefathom.com/api](https://app.usefathom.com/api) y puede tener permisos:

- `*`: acceso total.
- `all-sites-readonly`: lectura de todos los sitios.
- `read:{site_id}`: lectura de un sitio.
- `manage:{site_id}`: gestión de un sitio.

### Recursos principales

| Recurso | Endpoint | Uso |
|---|---|---|
| Cuenta | `GET /account` | Datos de la cuenta |
| Token | `GET /token` | Metadatos del token |
| Sitios | `GET /sites`, `POST /sites`, `POST /sites/{id}`, `DELETE /sites/{id}` | Administración |
| Eventos | `GET /sites/{id}/events` | Listar eventos y monedas |
| Moneda de evento | `POST /sites/{id}/events/currency` | Asignar moneda por nombre |
| Milestones | `GET/POST /sites/{id}/milestones` | Anotar fechas importantes |
| Reportes | `GET /aggregations` | Pageviews, eventos, fuentes, países, etc. |
| Visitantes actuales | `GET /current_visitors` | Conteo en vivo |

### Reportes

Ejemplo de pageviews:

```bash
curl "https://api.usefathom.com/v1/aggregations?entity=pageview&entity_id=ABCDEFG&aggregates=pageviews&date_grouping=day" \
  -H "Authorization: Bearer $FATHOM_API_TOKEN" \
  -H "Accept: application/json"
```

Ejemplo de conversiones de un evento:

```bash
curl "https://api.usefathom.com/v1/aggregations?entity=event&site_id=ABCDEFG&entity_name=Purchase&aggregates=conversions,value" \
  -H "Authorization: Bearer $FATHOM_API_TOKEN" \
  -H "Accept: application/json"
```

Los valores monetarios se devuelven en centavos.

### Paginación

Los endpoints de listado usan `limit`, `starting_after` y `ending_before`. La respuesta incluye `has_more`.

### Límites

- Tier gratuito: 600 requests/hora y 5 concurrentes.
- Si se excede: `429` con `Retry-After`.
- Cada request cuenta como pageview para el plan.

### Eventos por API

La API v1 **no ingesta eventos**. Para enviar eventos se usa el script del navegador (`fathom.trackEvent`). La API solo lista eventos, asigna moneda y genera reportes.

## 6. Privacidad

- Fathom es cookieless y no usa datos personales.
- No requiere banner de consentimiento para analytics según su enfoque de privacidad.
- No envíes correos, teléfonos, nombres ni IDs de pedido como nombre del evento.
- Para excluir tráfico local, de staging o del admin, usar el firewall de Fathom o un Site ID distinto. En el dashboard, bloquea también `/admin*` para no mezclar visitas internas con las de la tienda.

## 7. Verificación

1. Configurar `FATHOM_SITE_ID`.
2. Desplegar frontend/infra.
3. Abrir el sitio y revisar en DevTools → Network que carga `script.js` con `data-site`.
4. En Fathom, esperar unos minutos y revisar:
   - Pageviews.
   - Events: `Product view`, `Add to cart`, `Begin checkout`, `Purchase`.
5. Probar el flujo completo con checkout en modo prueba. El evento `Purchase` se enviará con el total del pedido, aunque el pago sea simulado.

## 8. Troubleshooting

| Síntoma | Causa probable |
|---|---|
| No carga `script.js` | `PUBLIC_FATHOM_SITE_ID` vacío o deploy sin la variable |
| No aparecen pageviews internos | La navegación SPA no está usando `data-spa="auto"` |
| `Purchase` no aparece | La orden no está en `paid`/`synced` o el evento ya se envió para ese token |
| Valores raros | Se enviaron soles en vez de centavos |
| Datos de local en el dashboard | Falta bloquear localhost en el firewall de Fathom |

## 9. Referencias

- [API v1 (llms.txt)](https://usefathom.com/api/llms.txt)
- [API v1](https://usefathom.com/api/v1)
- [OpenAPI](https://usefathom.com/api/openapi.json)
- [Eventos](https://usefathom.com/docs/events/overview)
- [Script embed](https://usefathom.com/docs/script/embed)
