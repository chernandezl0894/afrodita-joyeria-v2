import { PUBLIC_CULQI_PUBLIC_KEY } from '$app/env/public';

type CulqiInstance = {
	publicKey: string;
	token?: { id: string };
	error?: { user_message?: string; merchant_message?: string };
	settings: (options: {
		title: string;
		currency: string;
		description: string;
		amount: number;
	}) => void;
	open: () => void;
	close?: () => void;
};

type CulqiWindow = Window & {
	Culqi?: CulqiInstance;
	culqi?: () => void;
};

const SCRIPT_URL = 'https://checkout.culqi.com/js/v4';
let scriptPromise: Promise<CulqiInstance> | null = null;

export function culqiPublicKey(): string {
	return PUBLIC_CULQI_PUBLIC_KEY.trim();
}

/** True when the checkout runs without a Culqi key (development fake mode). */
export function isFakePaymentMode(): boolean {
	return culqiPublicKey() === '';
}

function loadCulqi(): Promise<CulqiInstance> {
	if (typeof window === 'undefined') {
		return Promise.reject(new Error('Culqi solo está disponible en el navegador'));
	}
	const current = (window as CulqiWindow).Culqi;
	if (current) {
		return Promise.resolve(current);
	}
	if (scriptPromise) {
		return scriptPromise;
	}

	scriptPromise = new Promise<CulqiInstance>((resolve, reject) => {
		const script = document.createElement('script');
		script.src = SCRIPT_URL;
		script.async = true;
		script.onload = () => {
			const culqi = (window as CulqiWindow).Culqi;
			if (culqi) {
				resolve(culqi);
			} else {
				reject(new Error('No se pudo inicializar Culqi'));
			}
		};
		script.onerror = () => reject(new Error('No se pudo cargar Culqi'));
		document.head.appendChild(script);
	});

	return scriptPromise;
}

/**
 * Opens Culqi Checkout and resolves with the card token (source id).
 * Rejects when Culqi reports an error.
 */
export async function requestCulqiToken(amount: number, description: string): Promise<string> {
	const culqi = await loadCulqi();
	culqi.publicKey = culqiPublicKey();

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
				culqi.close?.();
				finish(() => reject(new Error('La ventana de pago se cerró. Inténtalo de nuevo.')));
			},
			5 * 60 * 1000
		);

		(window as CulqiWindow).culqi = () => {
			if (culqi.token?.id) {
				const token = culqi.token.id;
				culqi.close?.();
				finish(() => resolve(token));
				return;
			}
			const message =
				culqi.error?.user_message ??
				culqi.error?.merchant_message ??
				'No se pudo validar la tarjeta. Revisa los datos e inténtalo de nuevo.';
			culqi.close?.();
			finish(() => reject(new Error(message)));
		};

		culqi.settings({
			title: 'Afrodita Joyería',
			currency: 'PEN',
			description,
			amount
		});
		culqi.open();
	});
}

/** Creates a fake token for development when no Culqi key is configured. */
export function fakeSourceId(): string {
	return `tkn_test_${Date.now().toString(36)}`;
}
