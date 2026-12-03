import { PUBLIC_API_BASE_URL } from '$app/env/public';
import type { ShippingCountry } from './shipping';

function apiBaseUrl(): string {
	return PUBLIC_API_BASE_URL.replace(/\/$/, '');
}

export type CheckoutItemInput = {
	variantId: number;
	quantity: number;
};

export type CheckoutCustomerInput = {
	email: string;
	firstName?: string;
	lastName?: string;
	phone?: string;
	docType?: string;
	docNumber?: string;
	observation?: string;
};

export type CheckoutShippingInput = {
	countryId: number;
	departmentId: number;
	provinceId: number;
	districtId: number;
	departmentName?: string;
	provinceName?: string;
	districtName?: string;
	addressLine: string;
	reference?: string;
	method?: string;
};

export type PrepareCheckoutInput = {
	items: CheckoutItemInput[];
	customer: CheckoutCustomerInput;
	shipping: CheckoutShippingInput;
};

export type Preparation = {
	orderToken: string;
	orderId: string;
	amount: number;
	currency: string;
};

export type Authentication3DS = {
	eci: string;
	xid: string;
	cavv: string;
	protocolVersion: string;
	directoryServerTransactionId: string;
};

export type Confirmation = {
	orderToken: string;
	status: string;
	paymentStatus: string;
	culqiChargeId?: string;
	requires3ds?: boolean;
};

export class CheckoutError extends Error {
	status: number;
	code: string;
	details: string[];

	constructor(status: number, code: string, message: string, details: string[] = []) {
		super(message);
		this.name = 'CheckoutError';
		this.status = status;
		this.code = code;
		this.details = details;
	}
}

type ErrorBody = {
	error?: {
		code?: string;
		message?: string;
		details?: { items?: string[] };
	};
};

function errorMessage(code: string, fallback: string): string {
	switch (code) {
		case 'stock_insufficient':
			return 'Una de las piezas ya no tiene stock suficiente. Ajusta tu carrito e inténtalo de nuevo.';
		case 'invalid_province':
			return 'No pudimos calcular el envío para esa zona. Elige otra provincia.';
		case 'payment_failed':
			return 'El pago no se pudo procesar. Revisa los datos de tu tarjeta e inténtalo de nuevo.';
		case 'invalid_status':
			return 'Este pedido ya no permite esa acción. Vuelve al carrito para empezar de nuevo.';
		case 'order_not_found':
			return 'No encontramos el pedido.';
		default:
			return fallback || 'Algo salió mal. Inténtalo de nuevo en unos segundos.';
	}
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
	const response = await fetch(`${apiBaseUrl()}${path}`, {
		...init,
		headers: {
			Accept: 'application/json',
			'Content-Type': 'application/json',
			...init.headers
		},
		signal: AbortSignal.timeout(30000)
	});

	if (!response.ok) {
		let body: ErrorBody = {};
		try {
			body = (await response.json()) as ErrorBody;
		} catch {
			// Ignore invalid error bodies.
		}
		const code = body.error?.code ?? 'internal_error';
		const message = errorMessage(code, body.error?.message ?? '');
		throw new CheckoutError(response.status, code, message, body.error?.details?.items ?? []);
	}

	return (await response.json()) as T;
}

export async function prepareCheckout(input: PrepareCheckoutInput): Promise<Preparation> {
	const response = await request<{ data: Preparation }>('/v1/checkout/prepare', {
		method: 'POST',
		body: JSON.stringify(input)
	});
	return response.data;
}

export async function confirmCheckout(
	orderToken: string,
	sourceId: string,
	deviceId?: string,
	authentication3DS?: Authentication3DS
): Promise<Confirmation> {
	const response = await request<{ data: Confirmation }>('/v1/checkout/confirm', {
		method: 'POST',
		body: JSON.stringify({
			orderToken,
			sourceId,
			deviceId,
			authentication3DS
		})
	});
	return response.data;
}

export async function cancelCheckout(orderToken: string): Promise<void> {
	await request<{ data: { status: string } }>('/v1/checkout/cancel', {
		method: 'POST',
		body: JSON.stringify({ orderToken })
	});
}

export async function fetchShippingAddresses(): Promise<ShippingCountry[]> {
	const response = await request<{ data: ShippingCountry[] }>('/v1/shipping/addresses');
	return response.data;
}
