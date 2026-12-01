import { describe, expect, it } from 'vitest';
import { cartCount, cartSubtotal, clampQuantity, type CartItem } from '../src/lib/cart';

const item: CartItem = {
	variantId: 1,
	productId: 10,
	slug: 'anillo',
	name: 'Anillo',
	sku: 'SKU-1',
	price: 19000,
	quantity: 2,
	stockAvailable: 5
};

describe('cart', () => {
	it('calculates the subtotal and item count', () => {
		expect(cartSubtotal([item, { ...item, variantId: 2, quantity: 1, price: 10000 }])).toBe(48000);
		expect(cartCount([item, { ...item, variantId: 2, quantity: 1 }])).toBe(3);
	});

	it('clamps quantities to the available stock and minimum 1', () => {
		expect(clampQuantity(item, 9)).toBe(5);
		expect(clampQuantity(item, 0)).toBe(1);
		expect(clampQuantity(item, -3)).toBe(1);
	});
});
