import { describe, expect, it } from 'vitest';
import { productJsonLd, stripHtml, truncate } from '../src/lib/seo';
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
			price: 15000,
			salePrice: 20000,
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
		expect(json.offers.shippingDetails?.shippingDestination.addressCountry).toBe('PE');
		expect(json.offers.shippingDetails?.shippingRate.currency).toBe('PEN');
		expect(json.offers.hasMerchantReturnPolicy?.merchantReturnDays).toBe(7);
		expect(json.offers.hasMerchantReturnPolicy?.applicableCountry).toBe('PE');
	});

	it('strips HTML from descriptions', () => {
		expect(stripHtml('<p>Oro <b>18k</b></p>')).toBe('Oro 18k');
	});
});

describe('seo helpers', () => {
	it('truncates descriptions at a word boundary', () => {
		const text = 'Anillo de plata 925 bañado en oro con gemas de circón y acabado brillante';
		const result = truncate(text, 40);

		expect(result.endsWith('…')).toBe(true);
		expect(result.length).toBeLessThanOrEqual(41);
		expect(result).not.toContain('  ');
	});

	it('adds aggregateRating when reviews exist', () => {
		const json = productJsonLd(product, 'https://afrodita-joyeria.com', {
			average: 4.8,
			count: 12,
			items: []
		});

		expect(json.aggregateRating?.ratingValue).toBe('4.8');
		expect(json.aggregateRating?.reviewCount).toBe(12);
		expect(json.aggregateRating?.bestRating).toBe('5');
	});

	it('adds individual reviews when product reviews are available', () => {
		const json = productJsonLd(product, 'https://afrodita-joyeria.com', {
			average: 5,
			count: 1,
			items: [
				{
					id: 9,
					rating: 5,
					comment: '<p>Hermoso anillo</p>',
					reviewerName: 'Ana',
					submittedAt: '2026-12-01T10:00:00Z',
					isVerifiedPurchase: true
				}
			]
		});

		expect(json.review).toHaveLength(1);
		expect(json.review?.[0].author.name).toBe('Ana');
		expect(json.review?.[0].reviewRating.ratingValue).toBe('5');
		expect(json.review?.[0].reviewBody).toBe('Hermoso anillo');
		expect(json.review?.[0].datePublished).toBe('2026-12-01');
	});
});
