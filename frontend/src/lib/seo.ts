import type { Product } from './types';
import { currentPrice, displayVariant, inStock } from './pricing';

export const BRAND_NAME = 'Afrodita Joyería';

export function stripHtml(html: string): string {
	return html
		.replace(/<[^>]*>/g, ' ')
		.replace(/\s+/g, ' ')
		.trim();
}

function join(baseUrl: string, path: string): string {
	const base = baseUrl.replace(/\/$/, '');
	return `${base}${path.startsWith('/') ? path : `/${path}`}`;
}

export function productJsonLd(product: Product, baseUrl: string) {
	const variant = displayVariant(product);
	const price = variant ? currentPrice(variant) / 100 : 0;
	const images = (product.images ?? []).map((image) => image.url).filter(Boolean);
	if (images.length === 0 && product.image) {
		images.push(product.image);
	}

	return {
		'@context': 'https://schema.org',
		'@type': 'Product',
		name: product.name,
		image: images,
		description: stripHtml(product.description).slice(0, 300),
		sku: variant?.sku ?? String(product.id),
		brand: { '@type': 'Brand', name: BRAND_NAME },
		offers: {
			'@type': 'Offer',
			url: join(baseUrl, `/producto/${product.slug}`),
			priceCurrency: 'PEN',
			price: price.toFixed(2),
			availability: inStock(product)
				? 'https://schema.org/InStock'
				: 'https://schema.org/OutOfStock',
			itemCondition: 'https://schema.org/NewCondition'
		}
	};
}

export function organizationJsonLd(baseUrl: string) {
	return {
		'@context': 'https://schema.org',
		'@type': 'Organization',
		name: BRAND_NAME,
		url: baseUrl,
		logo: join(baseUrl, '/favicon.svg')
	};
}

export function breadcrumbJsonLd(items: { name: string; path: string }[], baseUrl: string) {
	return {
		'@context': 'https://schema.org',
		'@type': 'BreadcrumbList',
		itemListElement: items.map((item, index) => ({
			'@type': 'ListItem',
			position: index + 1,
			name: item.name,
			item: join(baseUrl, item.path)
		}))
	};
}
