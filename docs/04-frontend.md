# 04 — Frontend, UI y SEO

> SvelteKit 3 + Svelte 5 + TypeScript + Tailwind 4. Última actualización: 2026-12-06.

## 1. Estructura

```text
frontend/src/
├── app.css                         # tokens, page-container, tipografía
├── lib/components/                 # Button, ProductCard, Field, resúmenes, marquee
├── lib/{api,seo,analytics,cart,checkout-api,shipping,pricing}.ts
├── routes/+layout.svelte           # header, footer, skip link
├── routes/+page.svelte             # home
├── routes/categoria/[slug]/        # listado
├── routes/producto/[slug]/         # ficha, galería, variantes, reseñas
├── routes/carrito/                 # carrito + resumen
├── routes/checkout/                # formulario + resumen
├── routes/checkout/gracias/[token] # confirmación
├── routes/politicas/               # legal
└── routes/admin/                   # dashboard, inventario, órdenes, sync
```

## 2. UI

- **Contenedor:** `.page-container` (`max-w-6xl` + `px-4 sm:px-6`) en header, footer y páginas.
- **Tipografía:** Inter; escalas `text-h1/h2/h3`. No agregar fuentes nuevas.
- **Tokens:** colores, superficies, foco y tipografía salen de `frontend/src/app.css`.
- **Superficies:** cards planas con borde o tinte; sin sombras en el storefront.
- **Radios:** 8px para cards, imágenes y controles; pills solo para badges.
- **Accesibilidad:** foco visible, targets de 48px, `aria-current`, `aria-invalid`, `aria-errormessage`,
  textos alternativos y `prefers-reduced-motion`.
- **Home:** hero 3×2, colecciones y 8 productos por categoría (4×2).
- **Ficha:** galería sincronizada, variantes, cantidad, feedback de carrito, relacionados y modal de
  video accesible.
- **Carrito/checkout:** grid `1fr + 360px`, resumen sticky, validación accesible, foco en el primer
  error y limpieza al corregir.
- **Admin:** solo lectura salvo el reintento de `sync_failed`.

## 3. SEO y datos estructurados

- Metadatos, canonical, OG/Twitter, sitemap y `robots.txt`.
- JSON-LD en producto:
  - `Product` + `Offer` (PEN, precio, disponibilidad, condición, vendedor).
  - `shippingDetails`: destino PE, tarifa referencial S/10, 0–1 día de preparación y 1–3 de tránsito.
  - `hasMerchantReturnPolicy`: 7 días, devolución por correo, país PE.
  - `review` y `aggregateRating` solo cuando hay reseñas reales.
- `Organization`, `WebSite` y `BreadcrumbList`.
- Google Search Console configurado. Los avisos “falta review/aggregateRating” son no críticos hasta
  que existan reseñas de producto.

Comandos de verificación:

```bash
curl -s https://afrodita-joyeria.com/producto/<slug> \
  | grep -o 'shippingDetails\|hasMerchantReturnPolicy'
```

## 4. Analytics con Fathom

- Site ID `AUSAECXA`; script cookieless con `data-spa="auto"`.
- Moneda del sitio: **`PEN`** (confirmada por soporte). No se envía en el código: el script manda
  `_value` en centavos y la moneda se configura en el dashboard.
- Eventos: `Product view`, `Add to cart`, `View cart`, `Remove from cart`, `Begin checkout`,
  `Purchase`, `Contact WhatsApp`.
- `trackPurchaseOnce` evita duplicar el evento al refrescar la página de gracias.
- Si `PUBLIC_FATHOM_SITE_ID` está vacío, todo queda desactivado.

## 5. Admin

- Login OIDC + PKCE con Cognito; sesión httpOnly firmada.
- API protegida con JWT Authorizer y grupo `admin`.
- Órdenes: `/admin/ordenes?status=sync_failed` con **Reintentar sync** por orden.
- El resto del panel es de solo lectura.

## 6. Verificación

```bash
cd frontend
pnpm check
pnpm lint
pnpm test
pnpm build
```

Revisar manualmente a **390, 768, 1024 y 1440 px**: header/footer, home, ficha, carrito/checkout,
errores de formulario, foco por teclado y marquee con `prefers-reduced-motion`.

## 7. Pendientes de UI

- Rich Results y Core Web Vitals tras el último deploy.
- Reseñas de producto reales y moderación.
- Filtros/búsqueda y estados `loading/empty/error` si se agregan.
- Revisión de copy y fotos definitivas.
