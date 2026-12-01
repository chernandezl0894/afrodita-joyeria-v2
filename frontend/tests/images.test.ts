import { describe, expect, it } from 'vitest';
import { productImage } from '../src/lib/images';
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

describe('productImage', () => {
	it('prefers the primary gallery image', () => {
		const product: Product = {
			...base,
			image: 'https://example.test/product.png',
			images: [
				{
					id: 'gallery',
					url: 'https://example.test/gallery.png',
					sortOrder: 0,
					isPrimary: false
				},
				{
					id: 'primary',
					url: 'https://example.test/primary.png',
					sortOrder: 1,
					isPrimary: true
				}
			]
		};

		expect(productImage(product)).toBe('https://example.test/primary.png');
	});

	it('falls back to the product image and then a variant image', () => {
		expect(productImage({ ...base, image: 'https://example.test/product.png' })).toBe(
			'https://example.test/product.png'
		);

		expect(
			productImage({
				...base,
				variants: [
					{
						id: 1,
						productId: 1,
						sku: 'SKU-1',
						price: 10000,
						image: 'https://example.test/variant.png',
						stockOnHand: 1,
						stockAvailable: 1,
						updatedAt: ''
					}
				]
			})
		).toBe('https://example.test/variant.png');
	});
});
