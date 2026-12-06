# 26 — SEO, etiquetas e imágenes

> Auditoría: 2026-12-04. Alcance: `https://afrodita-joyeria.com` (home, categoría, producto, políticas, carrito, checkout y legales).

## 1. Resumen

La base técnica ya estaba bien: HTTPS, redirects, canonical, `robots.txt`, sitemap, un solo `H1`, datos estructurados de producto y breadcrumbs. Los huecos estaban en etiquetas sociales incompletas, JSON-LD de marca muy pobre y, sobre todo, imágenes: la ficha de producto cargaba PNG de ~350 KB y las tarjetas relacionadas usaban el original en lugar de la variante WebP.

Lighthouse antes de los cambios:

| Página | Performance | Accesibilidad | Buenas prácticas | SEO | LCP |
| --- | --- | --- | --- | --- | --- |
| Home | 92 | 100 | 100 | 100 | 2.6 s |
| Producto | 84 | 100 | 100 | 100 | 4.2 s |

Lighthouse después del deploy:

| Página | Performance | Accesibilidad | Buenas prácticas | SEO | LCP |
| --- | --- | --- | --- | --- | --- |
| Home | 98 | 100 | 100 | 100 | 1.9 s |
| Producto | 94 | 100 | 100 | 100 | 2.5 s |

El LCP del producto era la imagen principal. Con las variantes WebP y `srcset` el peso de esa imagen baja de ~350 KB a ~35 KB (gallery) o ~13 KB (small), y el peso total de la página pasó de ~590 KB a ~288 KB.

## 2. Checklist técnico

### Dominio y rastreo

- [x] `https://afrodita-joyeria.com` responde 200.
- [x] `http://` redirige 301 a HTTPS.
- [x] `www` redirige 301 al dominio sin `www`.
- [x] URL con barra final redirige 308 a la versión canónica.
- [x] `robots.txt` permite el catálogo y bloquea `/admin`, `/checkout` y `/carrito`.
- [x] `robots.txt` declara el sitemap.
- [x] `sitemap.xml` incluye home, políticas, libro de reclamaciones, categorías y productos (93 URLs).
- [x] `lastmod` en categorías y productos; ahora también en home, políticas y libro.
- [x] Verificar la propiedad en Google Search Console y enviar `sitemap.xml`.
- [ ] Revisar el informe de páginas indexadas y errores de cobertura.

### Etiquetas y metadatos

- [x] `lang="es"` en el documento.
- [x] Título único por página, con marca y keyword principal.
- [x] Meta description en home, categoría, producto, políticas y libro.
- [x] Descripciones truncadas en límite de palabra y con elipsis (sin cortes a mitad de frase).
- [x] Canonical absoluto y consistente.
- [x] `og:type`, `og:title`, `og:description`, `og:url`, `og:image` y `og:image:alt`.
- [x] `og:site_name` y `og:locale=es_PE` globales.
- [x] `twitter:card`, `twitter:title`, `twitter:description` y `twitter:image`.
- [x] Metadatos de producto: `product:price:amount`, `product:price:currency` y `product:availability`.
- [x] Imagen social por defecto: `static/og-default.jpg` (1200×630).
- [x] Logo cuadrado para datos estructurados: `static/logo-512.png` (512×512).
- [x] `theme-color` y preconnect a `ec-shop.store`.

### Datos estructurados

- [x] `Organization` con nombre, URL, logo, descripción, email, teléfono, dirección y `contactPoint`.
- [x] `WebSite` con nombre, URL e idioma.
- [x] `Product` con nombre, imágenes, descripción, SKU, URL, marca y oferta.
- [x] `Offer` con precio, moneda PEN, disponibilidad, condición, vendedor y `priceValidUntil`.
- [x] `AggregateRating` y `review` cuando el producto tiene reseñas (0 hoy; se activan solos).
- [x] `hasMerchantReturnPolicy`: 7 días, devolución por correo, país PE.
- [x] `shippingDetails`: destino PE, tarifa referencial S/10, 0–1 día de preparación y 1–3 de tránsito.
- [x] `BreadcrumbList` en producto y categoría.
- [ ] Validar con Google Rich Results Test después del deploy.
- Nota: Search Console marcará “falta review/aggregateRating” mientras no existan reseñas de
  producto. Son avisos no críticos; el código ya los emite cuando hay datos.

### Imágenes

- [x] Variantes WebP generadas en EC Shop para las imágenes que faltaban (34 registros actualizados).
- [x] El sync de Afrodita volvió a leer el catálogo completo y ya recibe `thumbnail`, `small` y `gallery`.
- [x] Ficha de producto usa `srcset` con 480w/1080w y `sizes`.
- [x] Tarjetas de producto usan `srcset` con 240w/480w/1080w y `sizes`.
- [x] Hero y colecciones usan `srcset`.
- [x] `width` y `height` en imágenes para evitar CLS.
- [x] Imagen principal con `fetchpriority="high"`; el resto con `loading="lazy"` y `decoding="async"`.
- [x] Miniaturas de galería usan `thumbnail` (240×240, ~6 KB).
- [x] Carrito, resumen de checkout y agradecimiento usan la miniatura cuando está disponible.
- [x] Preconnect y dns-prefetch a `ec-shop.store`.
- [x] Imágenes de EC Shop con `Cache-Control: public, max-age=2592000`.

### Rendimiento

- [x] HTML comprimido (~30 KB en home, ~9 KB en producto con gzip/brotli).
- [x] CloudFront cachea HTML y assets.
- [x] Assets `/_app/*` con cache larga.
- [x] Sin JavaScript de terceros bloqueante más allá de Fathom.
- [ ] Medir Core Web Vitals con tráfico real en Search Console.
- [ ] Evaluar un behavior de CloudFront para `/storage/*` y servir las imágenes desde el mismo dominio.
- [ ] Evaluar `srcset` para las imágenes de pedidos en la página de agradecimiento.

### Contenido, confianza y posicionamiento

- [x] Páginas legales: privacidad, términos, devoluciones y envíos.
- [x] Libro de Reclamaciones.
- [x] Datos de contacto visibles y consistentes.
- [x] Reseñas de producto y de tienda.
- [ ] Crear una página “Nosotros” con historia, taller y materiales (E-E-A-T).
- [ ] Publicar guías de compra (tallas de anillos, cuidado de la plata, tipos de oro).
- [ ] Ficha de Google Business Profile con NAP consistente.
- [ ] Conseguir reseñas y enlaces locales (marketplaces, directorios, prensa).
- [ ] Configurar la moneda correcta en Fathom (PEN; la API de Fathom usa `peso`).
- [ ] Evaluar Google Merchant Center y el feed de EC Shop.

## 3. Comandos de verificación

```bash
# Metadatos y canonical
curl -s https://afrodita-joyeria.com/ | grep -E '<title>|description|canonical|og:|twitter:'

# Sitemap y robots
curl -s https://afrodita-joyeria.com/robots.txt
curl -s https://afrodita-joyeria.com/sitemap.xml | grep -c '<url>'

# Redirects
curl -s -o /dev/null -w '%{http_code} %{redirect_url}\n' https://www.afrodita-joyeria.com/
curl -s -o /dev/null -w '%{http_code} %{redirect_url}\n' http://afrodita-joyeria.com/

# Imágenes
curl -s -o /dev/null -w '%{size_download} bytes\n' \
  https://ec-shop.store/storage/products/gallery/<archivo>.webp
```

Lighthouse (con Chromium de Playwright):

```bash
CHROME_PATH=~/.cache/ms-playwright/chromium-*/chrome-linux64/chrome \
  npx lighthouse https://afrodita-joyeria.com/ \
  --only-categories=performance,seo,accessibility,best-practices \
  --view
```

## 4. Prioridad siguiente

1. [x] Search Console: dominio verificado y sitemap enviado.
2. Rich Results Test sobre una ficha de producto y la home (tras el deploy del nuevo JSON-LD).
3. Medir Core Web Vitals después del deploy y comparar LCP del producto.
4. Evaluar el proxy de imágenes por CloudFront (`/storage/*`).
5. Contenido: página “Nosotros” y 2–3 guías de compra.
6. Google Business Profile y primeras reseñas externas.
