import { describe, expect, it } from 'vitest';
import {
	activeDistricts,
	activeProvinces,
	parseShippingCents,
	shippingAddressLabel
} from '../src/lib/shipping';

describe('shipping', () => {
	it('parses the decimal shipping price to cents', () => {
		expect(parseShippingCents('20.00')).toBe(2000);
		expect(parseShippingCents('10.5')).toBe(1050);
		expect(parseShippingCents('')).toBe(0);
		expect(parseShippingCents('abc')).toBe(0);
	});

	it('filters inactive provinces and districts', () => {
		const provinces = activeProvinces({
			id: 1,
			country_id: 1,
			name: 'Lima',
			provinces: [
				{
					id: 1,
					department_id: 1,
					name: 'Lima',
					shipping_price: '10.00',
					is_active: true,
					districts: []
				},
				{
					id: 2,
					department_id: 1,
					name: 'Cañete',
					shipping_price: '20.00',
					is_active: false,
					districts: []
				}
			]
		});

		expect(provinces.map((province) => province.name)).toEqual(['Lima']);
		expect(activeDistricts(undefined)).toEqual([]);
	});

	it('builds a readable shipping address', () => {
		expect(
			shippingAddressLabel({
				shipping: {
					addressLine: 'Av. Siempre Viva 123',
					reference: 'Frente al parque',
					districtName: 'Miraflores',
					provinceName: 'Lima',
					departmentName: 'Lima'
				}
			})
		).toBe('Av. Siempre Viva 123 · Miraflores, Lima, Lima · Ref: Frente al parque');
	});
});
