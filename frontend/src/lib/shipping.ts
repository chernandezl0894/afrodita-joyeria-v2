export type ShippingDistrict = {
	id: number;
	province_id: number;
	name: string;
	shipping_price: string;
	has_delivery_express: boolean;
	is_active: boolean;
};

export type ShippingProvince = {
	id: number;
	department_id: number;
	name: string;
	shipcode?: string;
	shipping_price: string;
	is_active: boolean;
	districts: ShippingDistrict[];
};

export type ShippingDepartment = {
	id: number;
	country_id: number;
	name: string;
	provinces: ShippingProvince[];
};

export type ShippingCountry = {
	id: number;
	name: string;
	iso_code_2: string;
	is_active: boolean;
	departments: ShippingDepartment[];
};

const CENTS_PATTERN = /^\d+(\.\d+)?$/;

/** Converts the decimal string returned by the store ("10.00") to cents. */
export function parseShippingCents(value: string | number | null | undefined): number {
	if (value === null || value === undefined) {
		return 0;
	}

	const raw = String(value).trim().replace(',', '.');
	if (!CENTS_PATTERN.test(raw)) {
		return 0;
	}

	return Math.round(Number(raw) * 100);
}

export function activeCountries(countries: ShippingCountry[]): ShippingCountry[] {
	return countries.filter((country) => country.is_active !== false);
}

export function activeProvinces(department: ShippingDepartment | undefined): ShippingProvince[] {
	if (!department) {
		return [];
	}
	return department.provinces.filter((province) => province.is_active !== false);
}

export function activeDistricts(province: ShippingProvince | undefined): ShippingDistrict[] {
	if (!province) {
		return [];
	}
	return province.districts.filter((district) => district.is_active !== false);
}

export function shippingAddressLabel(order: {
	shipping: {
		addressLine?: string;
		reference?: string;
		districtName?: string;
		provinceName?: string;
		departmentName?: string;
	};
}): string {
	const location = [
		order.shipping.districtName,
		order.shipping.provinceName,
		order.shipping.departmentName
	]
		.filter(Boolean)
		.join(', ');
	const line = [order.shipping.addressLine, location].filter(Boolean).join(' · ');
	const reference = order.shipping.reference ? `Ref: ${order.shipping.reference}` : '';
	return [line, reference].filter(Boolean).join(' · ');
}
