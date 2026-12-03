# 18 — Estado actual de la UI del storefront

> Actualizado: 2026-12-01. Esta guía describe la UI implementada y dónde tocarla. El sistema de diseño base sigue siendo Practical UI (`DESIGN.md`).

## 1. Principios vigentes

- **Tipografía:** Inter; no se agregaron fuentes nuevas. Los títulos usan la escala `text-h1` / `text-h2` / `text-h3` del proyecto.
- **Tokens:** colores, superficies, líneas, foco y tipografía salen de `frontend/src/app.css`. No hardcodear colores nuevos.
- **Superficies:** sin sombras en el storefront; cards planas con borde o tinte (`surface-alternate`).
- **Radios:** 8px para cards, imágenes y controles; pills solo para badges pequeños.
- **Contenedor:** `.page-container` centraliza `max-w-6xl` + `px-4 sm:px-6`. Header, footer y páginas lo usan.
- **Ritmo vertical:** `py-10 sm:py-14` en páginas de catálogo/transaccionales; la home usa secciones de marketing con más aire.
- **Accesibilidad:** foco visible, targets de 48px, `aria-current`, `aria-invalid`, `aria-errormessage`, textos alternativos y `prefers-reduced-motion`.

## 2. Header y footer

### Header

- Sticky, fondo `surface-base`, borde inferior.
- Logo a la izquierda; nav de categorías visible desde `xl`; carrito a la derecha.
- Debajo de `xl`, barra horizontal scrolleable de categorías con links de 48px y estado activo con borde inferior.
- `aria-current="page"` en la categoría activa.
- No hay login de clientes; solo `/admin`.

### Footer

- Mismo `page-container` que el resto del sitio.
- Columnas: marca + “Comprar” + “Ayuda”; las dos últimas son `<nav>` con headings semánticos.
- Sin margen superior extra: la separación viene del padding inferior de cada página.
- Links con underline en hover; copyright en barra inferior.

## 3. Home

Archivo: `frontend/src/routes/+page.svelte` (datos en `+page.server.ts`).

- **Hero:** texto a la izquierda y mosaico 3×2 de seis piezas a la derecha; en tablet se apila con mosaico full width. Las piezas son links a su ficha.
- **Colecciones:** cinco tiles 4:5 con imagen y nombre.
- **Novedades:** una sección por colección con los **8 productos más recientes** (4 columnas × 2 filas en desktop; 2 columnas en móvil). Cada sección tiene “Ver todo” hacia su categoría.
- **Reseñas:** marquee CSS con las reseñas de tienda, pausa manual y pausa al hover/focus; en `prefers-reduced-motion` se convierte en fila scrolleable sin duplicados.
- El home se carga desde la API por categoría (`limit=8`) en `+page.server.ts`; si una categoría falla se omite su sección.

## 4. Ficha de producto

Archivo: `frontend/src/routes/producto/[slug]/+page.svelte`.

- Galería principal + thumbnails; el thumbnail activo sigue a `imageSrc` y el contador se oculta si la imagen no pertenece a la galería.
- Precio actual en `ink-strong`; precio anterior tachado en `ink-weak`.
- Selectores de color y talla con borde fuerte y `aria-pressed`; tallas agotadas tachadas y con `aria-label`.
- Cantidad con stepper de 48px, límites por stock y `aria-live`.
- Feedback de “Agregado al carrito” junto a los CTAs; en agotado, WhatsApp pasa a primario.
- “Combina con” con 4 productos; reseñas de producto y de tienda; acordeones de información.
- Modal de video: bloquea scroll, enfoca el cierre y devuelve el foco al trigger.

## 5. Carrito y checkout

### Carrito

- `1fr + 360px` en desktop; resumen “Tu pedido”, contador de artículos, subtotal, envío estimado y total estimado.
- CTA “Continuar al pago”; empty state compartido.

### Checkout

- Mismo contenedor y grid que el carrito; formulario y resumen sticky.
- Placeholders en español; labels siempre visibles; obligatorios con `*` y convención al inicio.
- Validación al enviar; resumen de errores con enlaces al campo, foco y scroll al primer error; los errores se limpian al corregir.
- Campos inválidos con `aria-invalid`, borde de error de 2px y fondo tintado.
- Selects de departamento/provincia/distrito en cascada; hint de carga; total y botón cambian al elegir provincia.
- El modo prueba se indica en el aviso y en el resumen; `PUBLIC_CHECKOUT_DRY_RUN` controla el comportamiento.

## 6. Componentes compartidos

| Componente | Uso |
|---|---|
| `Button.svelte` | Acciones primaria/secundaria/terciaria; targets de 48px |
| `ProductCard.svelte` | Catálogo, relacionados y home; precio fuerte, badge accesible, hover con underline |
| `ReviewCard.svelte` | Reseña con superficie tintada, estrellas/fecha, comentario y autor |
| `ReviewMarquee.svelte` | Marquee CSS duplicado, seamless, pausa y reduced motion |
| `Field.svelte` | Label, hint, error con icono, ids de accesibilidad y `scroll-mt` |
| `CheckoutSummary.svelte` | Resumen sticky, contador, totales y CTA |
| `QuantityStepper.svelte` | Stepper con límites, disabled y `aria-live` |
| `EmptyState.svelte` | Carrito y categorías sin productos |

## 7. Mapa de archivos

```text
frontend/src/
├── app.css                         # tokens, page-container, typography
├── lib/components/                 # Button, ProductCard, ReviewCard, ReviewMarquee, Field, summaries
├── routes/+layout.svelte            # header, footer, skip link
├── routes/+page.svelte              # home
├── routes/+page.server.ts           # colecciones + últimos 8 por categoría
├── routes/categoria/[slug]/         # listado y empty state
├── routes/producto/[slug]/          # ficha, galería, variantes, reseñas
├── routes/carrito/                  # carrito + resumen
├── routes/checkout/                 # formulario, validación y resumen
└── routes/checkout/gracias/[token]/ # confirmación
```

## 8. Verificación

```bash
cd frontend
pnpm check
pnpm lint
pnpm test
pnpm build
```

Revisar manualmente en navegador a **390, 768, 1024 y 1440px**:

- header/footer alineados y sin overflow;
- hero y colecciones;
- ficha: galería, talla/color, carrito y modal;
- carrito/checkout con foco por teclado y errores;
- marquee en movimiento, en pausa y con reduced motion.

## 9. Pendientes de UI

- Lighthouse/Core Web Vitals y optimización de imágenes.
- `loading/empty/error` específicos por sección si se añaden filtros o búsqueda.
- Revisión de copy con la tienda real y fotos de producto definitivas.
- Reseñas de producto reales y moderación.
- Analítica (Fathom) implementada; falta validar pageviews y eventos en el dashboard.
