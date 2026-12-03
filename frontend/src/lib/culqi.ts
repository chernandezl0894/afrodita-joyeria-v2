import { PUBLIC_CULQI_PUBLIC_KEY } from '$app/env/public';
import type { Authentication3DS } from '$lib/checkout-api';

type CulqiCustomer = {
	email?: string;
	firstName?: string;
	lastName?: string;
};

type CulqiCheckoutInstance = {
	token?: { id: string; email?: string };
	order?: unknown;
	error?: { user_message?: string; merchant_message?: string };
	culqi?: () => void;
	open: () => void;
	close?: () => void;
};

type CulqiCheckoutConstructor = new (
	publicKey: string,
	config: {
		settings: { title: string; currency: string; amount: number };
		client?: CulqiCustomer;
		options?: Record<string, unknown>;
		appearance?: Record<string, unknown>;
	}
) => CulqiCheckoutInstance;

type Culqi3DSInstance = {
	publicKey: string;
	settings: {
		charge: { totalAmount: number; returnUrl: string; currency?: string };
		card: { email: string };
	};
	options?: Record<string, unknown>;
	generateDevice: () => Promise<string | null>;
	initAuthentication: (tokenId?: string) => Promise<void>;
	reset: () => void;
};

type CulqiWindow = Window & {
	CulqiCheckout?: CulqiCheckoutConstructor;
	Culqi3DS?: Culqi3DSInstance;
};

const CHECKOUT_SCRIPT = 'https://js.culqi.com/checkout-js';
const THREE_DS_SCRIPT = 'https://3ds.culqi.com';

let checkoutPromise: Promise<CulqiCheckoutConstructor> | null = null;
let threeDSPromise: Promise<Culqi3DSInstance> | null = null;

export function culqiPublicKey(): string {
	return PUBLIC_CULQI_PUBLIC_KEY.trim();
}

/** True when the checkout runs without a Culqi key (development fake mode). */
export function isFakePaymentMode(): boolean {
	return culqiPublicKey() === '';
}

function loadScript(src: string): Promise<void> {
	return new Promise((resolve, reject) => {
		const script = document.createElement('script');
		script.src = src;
		script.async = true;
		script.onload = () => resolve();
		script.onerror = () => reject(new Error('No se pudo cargar Culqi'));
		document.head.appendChild(script);
	});
}

function loadCheckout(): Promise<CulqiCheckoutConstructor> {
	if (typeof window === 'undefined') {
		return Promise.reject(new Error('Culqi solo está disponible en el navegador'));
	}
	const current = (window as CulqiWindow).CulqiCheckout;
	if (current) {
		return Promise.resolve(current);
	}
	if (checkoutPromise) {
		return checkoutPromise;
	}

	checkoutPromise = loadScript(CHECKOUT_SCRIPT).then(() => {
		const constructor = (window as CulqiWindow).CulqiCheckout;
		if (!constructor) {
			throw new Error('No se pudo inicializar Culqi Checkout');
		}
		return constructor;
	});

	return checkoutPromise;
}

function load3DS(): Promise<Culqi3DSInstance> {
	if (typeof window === 'undefined') {
		return Promise.reject(new Error('Culqi 3DS solo está disponible en el navegador'));
	}
	const current = (window as CulqiWindow).Culqi3DS;
	if (current) {
		return Promise.resolve(current);
	}
	if (threeDSPromise) {
		return threeDSPromise;
	}

	threeDSPromise = loadScript(THREE_DS_SCRIPT).then(() => {
		const instance = (window as CulqiWindow).Culqi3DS;
		if (!instance) {
			throw new Error('No se pudo inicializar Culqi 3DS');
		}
		return instance;
	});

	return threeDSPromise;
}

/**
 * Opens the Culqi Custom Checkout and resolves with the card token (source id).
 * Rejects when Culqi reports an error.
 */
export async function requestCulqiToken(amount: number, customer?: CulqiCustomer): Promise<string> {
	const CulqiCheckout = await loadCheckout();

	const checkout = new CulqiCheckout(culqiPublicKey(), {
		settings: {
			title: 'Afrodita Joyería',
			currency: 'PEN',
			amount
		},
		client: customer,
		options: {
			lang: 'es',
			installments: false,
			modal: true,
			paymentMethods: {
				tarjeta: true,
				yape: false,
				billetera: false,
				bancaMovil: false,
				agente: false,
				cuotealo: false
			}
		},
		appearance: {
			theme: 'default',
			hiddenCulqiLogo: false,
			hiddenBannerContent: false,
			hiddenBanner: false,
			hiddenToolBarAmount: false,
			menuType: 'select',
			buttonCardPayText: 'Pagar',
			defaultStyle: {
				bannerColor: '#12131A',
				buttonBackground: '#12131A',
				menuColor: '#12131A',
				linksColor: '#4C64D9',
				buttonTextColor: '#FFFFFF',
				priceColor: '#12131A'
			}
		}
	});

	return new Promise<string>((resolve, reject) => {
		let settled = false;
		const finish = (callback: () => void) => {
			if (settled) {
				return;
			}
			settled = true;
			clearTimeout(timer);
			callback();
		};

		// Culqi does not notify when the customer closes its modal; this
		// fallback re-enables the form instead of leaving it stuck forever.
		const timer = setTimeout(
			() => {
				checkout.close?.();
				finish(() => reject(new Error('La ventana de pago se cerró. Inténtalo de nuevo.')));
			},
			5 * 60 * 1000
		);

		checkout.culqi = () => {
			if (checkout.token?.id) {
				const token = checkout.token.id;
				checkout.close?.();
				finish(() => resolve(token));
				return;
			}
			const message =
				checkout.error?.user_message ??
				checkout.error?.merchant_message ??
				'No se pudo validar la tarjeta. Revisa los datos e inténtalo de nuevo.';
			checkout.close?.();
			finish(() => reject(new Error(message)));
		};

		checkout.open();
	});
}

/**
 * Generates the device fingerprint required by Culqi's antifraud engine.
 * It must be sent with every charge attempt.
 */
export async function generateCulqiDevice(): Promise<string> {
	const culqi3ds = await load3DS();
	culqi3ds.publicKey = culqiPublicKey();
	const deviceId = await culqi3ds.generateDevice();
	if (!deviceId) {
		throw new Error('No pudimos validar el dispositivo para el pago. Inténtalo de nuevo.');
	}
	return deviceId;
}

/**
 * Opens the Culqi 3DS challenge and resolves with the authentication parameters
 * that must be sent back to the backend to retry the charge.
 */
export function authenticateCulqi3DS(
	tokenId: string,
	amount: number,
	email: string
): Promise<Authentication3DS> {
	return load3DS().then((culqi3ds) => {
		culqi3ds.publicKey = culqiPublicKey();
		culqi3ds.options = {
			showModal: true,
			showLoading: true,
			showIcon: true,
			style: {
				btnColor: '#12131A',
				btnTextColor: '#FFFFFF'
			}
		};
		culqi3ds.settings = {
			charge: {
				totalAmount: amount,
				returnUrl: `${window.location.origin}/checkout`,
				currency: 'PEN'
			},
			card: { email }
		};

		return new Promise<Authentication3DS>((resolve, reject) => {
			let settled = false;
			const cleanup = () => {
				window.removeEventListener('message', onMessage);
				clearTimeout(timer);
				culqi3ds.reset();
			};
			const finish = (callback: () => void) => {
				if (settled) {
					return;
				}
				settled = true;
				cleanup();
				callback();
			};
			const onMessage = (event: MessageEvent) => {
				if (event.origin !== window.location.origin) {
					return;
				}
				const data = event.data as {
					parameters3DS?: Authentication3DS;
					error?: string;
					loading?: boolean;
				};
				if (data.loading) {
					return;
				}
				if (data.parameters3DS) {
					finish(() => resolve(data.parameters3DS as Authentication3DS));
					return;
				}
				if (data.error) {
					finish(() => reject(new Error(data.error)));
				}
			};

			const timer = setTimeout(
				() => {
					finish(() =>
						reject(new Error('La autenticación 3DS tardó demasiado. Inténtalo de nuevo.'))
					);
				},
				5 * 60 * 1000
			);

			window.addEventListener('message', onMessage, false);
			culqi3ds.initAuthentication(tokenId).catch((error: unknown) => {
				finish(() => reject(error instanceof Error ? error : new Error('No se pudo iniciar 3DS')));
			});
		});
	});
}

/** Creates a fake token for development when no Culqi key is configured. */
export function fakeSourceId(): string {
	return `tkn_test_${Date.now().toString(36)}`;
}
