import { describe, expect, it } from 'vitest';
import {
	productCare,
	productDelivery,
	productMaterial,
	productSizeAndFit,
	reviewDate
} from '../src/lib/product-info';
import type { Product, Variant } from '../src/lib/types';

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

const variant: Variant = {
	id: 1,
	productId: 1,
	sku: 'SKU-1',
	price: 19000,
	size: '5',
	stockOnHand: 5,
	stockAvailable: 5,
	updatedAt: ''
};

describe('product info', () => {
	it('uses the stored material and infers it from the description', () => {
		expect(productMaterial({ ...base, material: 'Plata 925' })).toBe('Plata 925');

		expect(
			productMaterial({
				...base,
				name: 'Anillo Plata 925 con baño de oro blanco',
				description: '<p>Engastado con circonias 5A.</p>'
			})
		).toBe('Plata 925 con baño de oro blanco y circonias 5A');
	});

	it('uses the selected size in the size and fit copy', () => {
		expect(productSizeAndFit(base, variant)).toContain('Talla 5');
		expect(productSizeAndFit({ ...base, sizeAndFit: 'Guía propia' })).toBe('Guía propia');
	});

	it('provides care and delivery fallbacks', () => {
		expect(productCare(base)).toContain('Evita el contacto con perfumes');
		expect(productDelivery(base)).toContain('Envíos a todo el Perú');
	});

	it('formats review dates for Peru', () => {
		expect(reviewDate('2026-12-01T12:00:00Z')).toMatch(/2026/);
		expect(reviewDate(null)).toBe('');
	});
});
