import type { Product, ProductReviews } from './types';
import { currentPrice, displayVariant, inStock } from './pricing';

export const BRAND_NAME = 'Afrodita Joyería';
export const SUPPORT_EMAIL = 'soporte@ec-shop.store';
export const SUPPORT_PHONE = '+51 970 866 290';

export function stripHtml(html: string): string {
	return html
		.replace(/<[^>]*>/g, ' ')
		.replace(/\s+/g, ' ')
		.trim();
}

/** Truncates at a word boundary and appends an ellipsis. */
export function truncate(text: string, max: number): string {
	const clean = text.trim();
	if (clean.length <= max) {
		return clean;
	}

	const cut = clean.slice(0, max + 1);
	const lastSpace = cut.lastIndexOf(' ');
	return `${(lastSpace > max * 0.6 ? cut.slice(0, lastSpace) : clean.slice(0, max)).trimEnd()}…`;
}

function join(baseUrl: string, path: string): string {
	const base = baseUrl.replace(/\/$/, '');
	return `${base}${path.startsWith('/') ? path : `/${path}`}`;
}

export type ProductJsonLd = {
	'@context': string;
	'@type': 'Product';
	name: string;
	image: string[];
	description: string;
	sku: string;
	url: string;
	brand: { '@type': 'Brand'; name: string };
	offers: {
		'@type': 'Offer';
		url: string;
		priceCurrency: string;
		price: string;
		priceValidUntil: string;
		availability: string;
		itemCondition: string;
		seller: { '@type': 'Organization'; name: string };
		shippingDetails?: {
			'@type': 'OfferShippingDetails';
			shippingRate: { '@type': 'MonetaryAmount'; value: string; currency: string };
			shippingDestination: { '@type': 'DefinedRegion'; addressCountry: string };
			deliveryTime: {
				'@type': 'ShippingDeliveryTime';
				handlingTime: {
					'@type': 'QuantitativeValue';
					minValue: number;
					maxValue: number;
					unitCode: string;
				};
				transitTime: {
					'@type': 'QuantitativeValue';
					minValue: number;
					maxValue: number;
					unitCode: string;
				};
			};
			shippingSettingsLink?: string;
		};
		hasMerchantReturnPolicy?: {
			'@type': 'MerchantReturnPolicy';
			applicableCountry: string;
			returnPolicyCategory: string;
			merchantReturnDays: number;
			returnMethod: string;
			returnFees: string;
			merchantReturnLink: string;
		};
	};
	review?: Array<{
		'@type': 'Review';
		reviewRating: {
			'@type': 'Rating';
			ratingValue: string;
			bestRating: string;
			worstRating: string;
		};
		author: { '@type': 'Person'; name: string };
		reviewBody?: string;
		datePublished?: string;
	}>;
	aggregateRating?: {
		'@type': 'AggregateRating';
		ratingValue: string;
		reviewCount: number;
		bestRating: string;
		worstRating: string;
	};
};

export function productJsonLd(
	product: Product,
	baseUrl: string,
	reviews?: ProductReviews
): ProductJsonLd {
	const variant = displayVariant(product);
	const price = variant ? currentPrice(variant) / 100 : 0;
	const images = (product.images ?? [])
		.map((image) => image.sizes?.gallery ?? image.url)
		.filter((url): url is string => Boolean(url))
		.slice(0, 5);
	if (images.length === 0 && product.image) {
		images.push(product.image);
	}

	const url = join(baseUrl, `/producto/${product.slug}`);
	const data: ProductJsonLd = {
		'@context': 'https://schema.org',
		'@type': 'Product',
		name: product.name,
		image: images,
		description: truncate(stripHtml(product.description), 300),
		sku: variant?.sku ?? String(product.id),
		url,
		brand: { '@type': 'Brand', name: BRAND_NAME },
		offers: {
			'@type': 'Offer',
			url,
			priceCurrency: 'PEN',
			price: price.toFixed(2),
			priceValidUntil: `${new Date().getUTCFullYear() + 1}-12-31`,
			availability: inStock(product)
				? 'https://schema.org/InStock'
				: 'https://schema.org/OutOfStock',
			itemCondition: 'https://schema.org/NewCondition',
			seller: { '@type': 'Organization', name: BRAND_NAME },
			// Shipping is calculated by district at checkout; this is the minimum national rate
			// shown as a reference in the shipping policy.
			shippingDetails: {
				'@type': 'OfferShippingDetails',
				shippingRate: { '@type': 'MonetaryAmount', value: '10.00', currency: 'PEN' },
				shippingDestination: { '@type': 'DefinedRegion', addressCountry: 'PE' },
				deliveryTime: {
					'@type': 'ShippingDeliveryTime',
					handlingTime: { '@type': 'QuantitativeValue', minValue: 0, maxValue: 1, unitCode: 'DAY' },
					transitTime: { '@type': 'QuantitativeValue', minValue: 1, maxValue: 3, unitCode: 'DAY' }
				},
				shippingSettingsLink: join(baseUrl, '/politicas/envios')
			},
			hasMerchantReturnPolicy: {
				'@type': 'MerchantReturnPolicy',
				applicableCountry: 'PE',
				returnPolicyCategory: 'https://schema.org/MerchantReturnFiniteReturnWindow',
				merchantReturnDays: 7,
				returnMethod: 'https://schema.org/ReturnByMail',
				returnFees: 'https://schema.org/ReturnFeesCustomerResponsibility',
				merchantReturnLink: join(baseUrl, '/politicas/devoluciones')
			}
		}
	};

	if (reviews && reviews.count > 0) {
		data.aggregateRating = {
			'@type': 'AggregateRating',
			ratingValue: reviews.average.toFixed(1),
			reviewCount: reviews.count,
			bestRating: '5',
			worstRating: '1'
		};

		const items = reviews.items
			.filter((review) => Number.isFinite(review.rating) && review.rating > 0)
			.slice(0, 5);

		if (items.length > 0) {
			data.review = items.map((review) => ({
				'@type': 'Review',
				reviewRating: {
					'@type': 'Rating',
					ratingValue: String(Math.min(5, Math.max(1, review.rating))),
					bestRating: '5',
					worstRating: '1'
				},
				author: {
					'@type': 'Person',
					name: review.reviewerName?.trim() || 'Cliente de Afrodita'
				},
				...(review.comment ? { reviewBody: truncate(stripHtml(review.comment), 500) } : {}),
				...(review.submittedAt ? { datePublished: review.submittedAt.slice(0, 10) } : {})
			}));
		}
	}

	return data;
}

export function organizationJsonLd(baseUrl: string) {
	return {
		'@context': 'https://schema.org',
		'@type': 'Organization',
		name: BRAND_NAME,
		url: baseUrl,
		logo: join(baseUrl, '/logo-512.png'),
		description:
			'Joyería fina en plata 925 y oro con envío a todo el Perú. Anillos, aretes, collares y pulseras.',
		email: SUPPORT_EMAIL,
		telephone: SUPPORT_PHONE,
		address: {
			'@type': 'PostalAddress',
			addressLocality: 'Lima',
			addressCountry: 'PE'
		},
		contactPoint: {
			'@type': 'ContactPoint',
			contactType: 'customer service',
			email: SUPPORT_EMAIL,
			telephone: SUPPORT_PHONE,
			availableLanguage: ['es']
		}
	};
}

export function websiteJsonLd(baseUrl: string) {
	return {
		'@context': 'https://schema.org',
		'@type': 'WebSite',
		name: BRAND_NAME,
		url: baseUrl,
		inLanguage: 'es-PE'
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
