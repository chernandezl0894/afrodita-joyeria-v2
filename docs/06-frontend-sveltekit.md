# 06 — Frontend en SvelteKit

> **Nota de implementación:** el proyecto se construyó con **SvelteKit 3 + Vite 8** (el scaffold actual). En SvelteKit 3 el alias `$lib` fue reemplazado por `#lib`; en este repo se mantiene `$lib` mediante `alias` en la configuración de Vite y `paths` en `tsconfig.json`. La web se despliega con **SSR** (`adapter-node`) en un Lambda container con Lambda Web Adapter, detrás de CloudFront.
>
> **Estado UI (2026-12-01):** esta guía describe la arquitectura general. El sistema de contenedores, home, ficha, carrito, checkout, marquee y componentes actuales están documentados en [`docs/18-ui-storefront.md`](18-ui-storefront.md).

## 1. Stack

| Pieza | Elección |
|---|---|
| Framework | SvelteKit 3 + Svelte 5 (Vite 8) |
| Lenguaje | TypeScript estricto (`strict: true`, sin `any`) |
| Render | SSR en Lambda + CloudFront |
| Estilos | Tailwind CSS v4 |
| Componentes | `bits-ui` (accesibles) + componentes propios |
| Estado | Svelte stores/runes; carrito en `localStorage` |
| HTTP | `fetch` nativo en `load` y acciones |
| Pagos | Culqi JS (tokenización en el navegador) |
| Analytics | Fathom hosted (al lanzar) |
| Tests | Vitest + Testing Library + Playwright |
| Lint/format | ESLint 9 + Prettier + `svelte-check` |

---

## 2. Estructura

```
frontend/
├── src/
│   ├── app.html
│   ├── app.d.ts
│   ├── app.css
│   ├── hooks.server.ts          # sesión admin (Cognito)
│   ├── lib/
│   │   ├── api.ts               # cliente HTTP tipado
│   │   ├── cart.svelte.ts       # carrito con runes
│   │   ├── seo.ts               # helpers de metadatos/JSON-LD
│   │   ├── fathom.ts            # analytics
│   │   ├── culqi.ts             # tokenización
│   │   └── components/
│   │       ├── Header.svelte
│   │       ├── Footer.svelte
│   │       ├── ProductCard.svelte
│   │       ├── ProductGallery.svelte
│   │       ├── VariantSelector.svelte
│   │       ├── CartDrawer.svelte
│   │       └── Price.svelte
│   └── routes/
│       ├── +layout.svelte
│       ├── +layout.server.ts
│       ├── +page.svelte                 # home
│       ├── +page.server.ts
│       ├── producto/[slug]/
│       │   ├── +page.svelte
│       │   └── +page.server.ts
│       ├── categoria/[slug]/
│       ├── carrito/
│       ├── checkout/
│       │   ├── +page.svelte
│       │   └── +page.server.ts
│       ├── checkout/thank-you/[token]/
│       ├── politicas/[slug]/
│       ├── admin/
│       │   ├── +layout.server.ts        # guard
│       │   ├── +page.svelte             # dashboard
│       │   ├── inventario/
│       │   ├── ordenes/
│       │   ├── sync/
│       │   └── login/
│       ├── sitemap.xml/+server.ts
│       └── robots.txt/+server.ts
├── static/
├── tests/
│   ├── unit/
│   └── e2e/
├── package.json
├── svelte.config.js
├── vite.config.ts
├── eslint.config.js
├── .prettierrc
└── playwright.config.ts
```

---

## 3. Rutas y SEO

| Ruta | Render | Indexable | Notas |
|---|---|---|---|
| `/` | SSR | Sí | Home con destacados |
| `/producto/[slug]` | SSR | Sí | Producto + JSON-LD |
| `/categoria/[slug]` | SSR | Sí | Listado filtrable |
| `/carrito` | CSR/SSR | No | `noindex` |
| `/checkout` | SSR | No | `noindex` |
| `/checkout/thank-you/[token]` | SSR | No | `noindex` |
| `/politicas/[slug]` | SSG/SSR | Sí | Términos, privacidad, etc. |
| `/admin/*` | SSR | No | Requiere auth |
| `/sitemap.xml` | Server | — | Cache 1 h |
| `/robots.txt` | Server | — | Bloquea admin/checkout |

**Importante:** preservar las rutas actuales (`/producto/{slug}`, `/politicas/*`, `/checkout/thank-you/{token}`) para no perder SEO ni enlaces existentes.

---

## 4. SSR y carga de datos

### 4.1 `+page.server.ts` de producto

```ts
import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, fetch }) => {
  const res = await fetch(`/api/products/${params.slug}`);
  if (res.status === 404) error(404, 'Producto no encontrado');
  if (!res.ok) error(502, 'No pudimos cargar el producto');

  const { data } = await res.json();
  return { product: data };
};
```

- El `fetch` interno usa la URL del API configurada en el servidor.
- En el navegador, las acciones usan `PUBLIC_API_BASE_URL`.
- Evitar waterfalls: cargar producto y variantes en una sola llamada.

### 4.2 Metadatos y JSON-LD

```svelte
<script lang="ts">
  import { productJsonLd, absoluteUrl } from '$lib/seo';
  export let data;
  const p = data.product;
</script>

<svelte:head>
  <title>{p.seoTitle ?? `${p.name} | Afrodita Joyería`}</title>
  <meta name="description" content={p.seoDescription ?? p.description.slice(0, 160)} />
  <link rel="canonical" href={absoluteUrl(`/producto/${p.slug}`)} />
  <meta property="og:type" content="product" />
  <meta property="og:title" content={p.name} />
  <meta property="og:description" content={p.description.slice(0, 200)} />
  <meta property="og:image" content={p.image} />
  <meta property="og:url" content={absoluteUrl(`/producto/${p.slug}`)} />
  <meta name="twitter:card" content="summary_large_image" />
  <script type="application/ld+json">{JSON.stringify(productJsonLd(p))}</script>
</svelte:head>
```

JSON-LD mínimo:

```json
{
  "@context": "https://schema.org",
  "@type": "Product",
  "name": "Anillo Aurora",
  "image": ["https://..."],
  "description": "...",
  "sku": "AFR-001-ORO",
  "brand": { "@type": "Brand", "name": "Afrodita" },
  "offers": {
    "@type": "Offer",
    "url": "https://afrodita-joyeria.com/producto/anillo-aurora",
    "priceCurrency": "PEN",
    "price": "199.00",
    "availability": "https://schema.org/InStock",
    "itemCondition": "https://schema.org/NewCondition"
  }
}
```

- `availability`: `InStock`, `OutOfStock`, `PreOrder`.
- Añadir `BreadcrumbList` en producto y categoría.
- Añadir `Organization` en la home.

### 4.3 Sitemap

`src/routes/sitemap.xml/+server.ts`:

- Consulta productos publicados, categorías y páginas estáticas.
- `lastmod` desde `updatedAt`.
- Cache `Cache-Control: public, max-age=3600`.
- Incluir solo URLs canónicas (sin query params).

### 4.4 Robots

```
User-agent: *
Allow: /
Disallow: /admin
Disallow: /checkout
Disallow: /carrito
Sitemap: https://afrodita-joyeria.com/sitemap.xml
```

---

## 5. Carrito

- Estado en `localStorage` (`afrodita.cart.v1`).
- Guardar `variantId`, `quantity` y `updatedAt`; **nunca** confiar en el precio del cliente.
- Revalidar contra el servidor en `prepare`.
- Sincronizar entre pestañas con `storage` event (opcional).

```ts
// src/lib/cart.svelte.ts
export type CartItem = { variantId: number; quantity: number };

class Cart {
  items = $state<CartItem[]>([]);

  add(variantId: number, quantity = 1) {
    const existing = this.items.find((i) => i.variantId === variantId);
    if (existing) existing.quantity += quantity;
    else this.items.push({ variantId, quantity });
    this.persist();
  }

  remove(variantId: number) {
    this.items = this.items.filter((i) => i.variantId !== variantId);
    this.persist();
  }

  private persist() {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem('afrodita.cart.v1', JSON.stringify(this.items));
    }
  }
}

export const cart = new Cart();
```

---

## 6. Checkout

### 6.1 Flujo UI

1. Carrito → “Pagar”.
2. Formulario: datos personales, documento, dirección (ubigeo en cascada), método de envío.
3. Resumen con subtotal, envío y total.
4. `POST /checkout/prepare` → devuelve `orderToken`, `amount`, `currency`.
5. Culqi JS tokeniza la tarjeta.
6. `POST /checkout/confirm` con `orderToken` + `sourceId`.
7. Redirigir a `/checkout/thank-you/{token}`.

### 6.2 Culqi

```ts
// src/lib/culqi.ts
declare global {
  interface Window {
    Culqi?: {
      publicKey: string;
      settings: (opts: Record<string, unknown>) => void;
      open: () => void;
      token?: { id: string };
    };
  }
}

export function initCulqi(publicKey: string, amount: number, email: string) {
  if (!window.Culqi) throw new Error('Culqi JS no cargado');
  window.Culqi.publicKey = publicKey;
  window.Culqi.settings({
    title: 'Afrodita Joyería',
    currency: 'PEN',
    amount,
    email,
  });
}
```

> Verificar la API vigente de Culqi JS al implementar (versión y método de tokenización). El documento asume el flujo `settings` + `open` + `token.id`.

### 6.3 Validaciones

- Email, teléfono, DNI/RUC con formato peruano.
- Dirección: país → departamento → provincia → distrito.
- Stock y precio revalidados en servidor.
- No permitir envío si el carrito está vacío o el stock cambió.

---

## 7. Fathom (al lanzar)

> No se implementa en la Fase 4. Se activa en la Fase 8, cuando la tienda esté lista para lanzar. Si `PUBLIC_FATHOM_SITE_ID` está vacío, el script no se carga.

### 7.1 Carga del script

En `+layout.svelte`:

```svelte
<svelte:head>
  {#if import.meta.env.PUBLIC_FATHOM_SITE_ID}
    <script
      src="https://cdn.usefathom.com/script.js"
      data-site={import.meta.env.PUBLIC_FATHOM_SITE_ID}
      defer
    ></script>
  {/if}
</svelte:head>
```

### 7.2 Pageviews en navegación SPA

```ts
import { afterNavigate } from '$app/navigation';

afterNavigate(() => {
  if (typeof window !== 'undefined' && window.fathom) {
    window.fathom.trackPageview();
  }
});
```

### 7.3 Eventos

```ts
export function track(name: string, value?: number) {
  if (typeof window === 'undefined' || !window.fathom) return;
  window.fathom.trackEvent(name, value ? { _value: value } : undefined);
}
```

Eventos recomendados:

- `view_item` (producto)
- `add_to_cart`
- `begin_checkout`
- `purchase` (en thank-you; incluir valor en céntimos o unidades, según la API)

> Fathom es cookieless; no se necesita banner de cookies. Verificar límites del plan para eventos personalizados. Se activa al lanzar; durante el desarrollo no hay coste ni tráfico de analytics.

---

## 8. Admin y Cognito

- Login en `/admin/login`.
- OIDC con Cognito (PKCE) usando `oidc-client-ts`.
- Guard en `hooks.server.ts`: si no hay sesión, redirigir a login.
- El token se guarda en cookie `httpOnly` (sesión del servidor) o en memoria; nunca en `localStorage` para el admin.
- Las llamadas al API admin incluyen `Authorization: Bearer <access_token>`.
- API Gateway valida el JWT y el grupo `admin`.

```ts
// src/hooks.server.ts
import type { Handle } from '@sveltejs/kit';
import { redirect } from '@sveltejs/kit';

export const handle: Handle = async ({ event, resolve }) => {
  const session = await getAdminSession(event);
  event.locals.admin = session;

  if (event.url.pathname.startsWith('/admin') && !event.url.pathname.startsWith('/admin/login')) {
    if (!session) redirect(303, '/admin/login');
  }

  return resolve(event);
};
```

> La implementación exacta de `getAdminSession` se define en Fase 6 (cookie firmada + refresh token).

---

## 9. Estilos y accesibilidad

- Tailwind CSS v4 con tokens de marca (colores, tipografía, espaciado).
- Componentes accesibles: foco visible, labels, `aria-*`, navegación por teclado.
- Contraste AA mínimo.
- Imágenes con `alt` descriptivo.
- Formularios con mensajes de error asociados.
- `prefers-reduced-motion` respetado.

---

## 10. Rendimiento

- Imágenes con `width`/`height`, `loading="lazy"` (excepto LCP) y `fetchpriority="high"` en la imagen principal.
- Preconnect a `https://api.afrodita-joyeria.com` y al CDN de imágenes.
- Fuentes locales o `font-display: swap`; subset latino.
- Evitar JS innecesario; Svelte compila a poco código.
- Cache de CloudFront para HTML (30–60 s) y assets (1 año, hash).
- Medir con Lighthouse y PageSpeed Insights en cada fase.

---

## 11. Tests

### 11.1 Unitarios (Vitest)

- `cart.svelte.ts`: agregar, quitar, persistir.
- `seo.ts`: JSON-LD correcto, canonical.
- Componentes: `ProductCard`, `Price`, `VariantSelector`.

### 11.2 E2E (Playwright)

- Home → producto → agregar al carrito → checkout (con Culqi mockeado) → thank-you.
- Admin: login (mock) → dashboard → inventario.
- Smoke: todas las rutas responden 200 y sin errores de consola.

### 11.3 Comandos

```bash
cd frontend
pnpm lint
pnpm check
pnpm test
pnpm test:e2e
pnpm build
```

---

## 12. Definición de terminado (frontend)

- [ ] `svelte-check` sin errores.
- [ ] ESLint y Prettier sin cambios pendientes.
- [ ] Tests unitarios y E2E verdes.
- [ ] Lighthouse ≥ 95 en performance, SEO, accessibility y best practices (objetivo).
- [ ] Metadatos y JSON-LD validados.
- [ ] Sitemap y robots correctos.
- [ ] Sin secretos en variables `PUBLIC_*`.
- [ ] Responsive en móvil, tablet y desktop.
