import { describe, expect, it } from 'vitest';
import { centsToSoles, formatPrice } from '../src/lib/format';

describe('formatPrice', () => {
	it('converts cents to a two-decimal string', () => {
		expect(centsToSoles(24900)).toBe('249.00');
	});

	it('prefixes prices with the PEN symbol', () => {
		expect(formatPrice(19900)).toBe('S/ 199.00');
	});
});
