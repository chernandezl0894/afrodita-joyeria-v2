import { describe, expect, it } from 'vitest';
import { productJsonLd, stripHtml } from '../src/lib/seo';
import type { Product } from '../src/lib/types';

const product: Product = {
	id: 1,
	name: 'Anillo',
	slug: 'anillo',
	description: '<p>Oro <b>18k</b></p>',
	status: 'published',
	brandId: 6,
	categoryId: 1,
	subcategoryId: 1,
	image: 'https://example.test/a.jpg',
	createdAt: '2026-01-01T00:00:00Z',
	updatedAt: '2026-01-02T00:00:00Z',
	variants: [
		{
			id: 1,
			productId: 1,
			sku: 'SKU-1',
			price: 20000,
			salePrice: 15000,
			stockOnHand: 2,
			stockAvailable: 2,
			updatedAt: '2026-01-02T00:00:00Z'
		}
	]
};

describe('seo', () => {
	it('builds product JSON-LD with the sale price and canonical URL', () => {
		const json = productJsonLd(product, 'https://afrodita-joyeria.com');

		expect(json.offers.price).toBe('150.00');
		expect(json.offers.priceCurrency).toBe('PEN');
		expect(json.offers.availability).toBe('https://schema.org/InStock');
		expect(json.offers.url).toBe('https://afrodita-joyeria.com/producto/anillo');
	});

	it('strips HTML from descriptions', () => {
		expect(stripHtml('<p>Oro <b>18k</b></p>')).toBe('Oro 18k');
	});
});
