import { describe, expect, it } from 'vitest';
import { inStock, productPrice, totalStock } from '../src/lib/pricing';
import type { Product } from '../src/lib/types';

const base: Product = {
	id: 1,
	name: 'Anillo',
	slug: 'anillo',
	description: '',
	status: 'published',
	brandId: 6,
	categoryId: 1,
	subcategoryId: 1,
	image: '',
	createdAt: '',
	updatedAt: ''
};

describe('pricing', () => {
	it('uses the sale price when present and keeps the original price', () => {
		const product: Product = {
			...base,
			variants: [
				{
					id: 1,
					productId: 1,
					sku: 'SKU-1',
					price: 20000,
					salePrice: 15000,
					stockOnHand: 2,
					stockAvailable: 2,
					updatedAt: ''
				}
			]
		};

		expect(productPrice(product)).toEqual({ current: 15000, original: 20000 });
	});

	it('detects out of stock products', () => {
		const product: Product = {
			...base,
			variants: [
				{
					id: 1,
					productId: 1,
					sku: 'SKU-1',
					price: 10000,
					stockOnHand: 0,
					stockAvailable: 0,
					updatedAt: ''
				}
			]
		};

		expect(inStock(product)).toBe(false);
		expect(totalStock(product)).toBe(0);
	});
});
