import { browser } from '$app/env';
import { PUBLIC_FATHOM_SITE_ID } from '$app/env/public';

type FathomOptions = { _value?: number };

type Fathom = {
	trackEvent: (name: string, options?: FathomOptions) => void;
	trackPageview: (options?: { url?: string; referrer?: string }) => void;
};

declare global {
	interface Window {
		fathom?: Fathom;
	}
}

const SITE_ID = (PUBLIC_FATHOM_SITE_ID ?? '').trim();
const SCRIPT_ID = 'fathom-script';

let started = false;
let pending: Array<{ name: string; value?: number }> = [];

function send(name: string, value?: number): boolean {
	if (!browser || typeof window.fathom?.trackEvent !== 'function') {
		return false;
	}

	const options =
		typeof value === 'number' && Number.isFinite(value) && value > 0
			? { _value: Math.round(value) }
			: undefined;

	window.fathom.trackEvent(name, options);
	return true;
}

function flush(): void {
	if (pending.length === 0) {
		return;
	}

	const queue = pending;
	pending = [];

	for (const event of queue) {
		if (!send(event.name, event.value)) {
			pending.push(event);
		}
	}
}

/**
 * Injects the Fathom embed script once per browser session.
 * The script is only loaded when PUBLIC_FATHOM_SITE_ID is configured.
 */
export function initAnalytics(): void {
	if (!browser || !SITE_ID || started || document.getElementById(SCRIPT_ID)) {
		return;
	}

	started = true;
	const script = document.createElement('script');
	script.id = SCRIPT_ID;
	script.src = 'https://cdn.usefathom.com/script.js';
	script.setAttribute('data-site', SITE_ID);
	// SvelteKit uses the History API for client-side navigation.
	script.setAttribute('data-spa', 'auto');
	script.defer = true;
	script.addEventListener('load', flush);
	document.head.appendChild(script);
}

/**
 * Tracks a Fathom event. Values are in cents, matching the product prices.
 * Events fired before the script finishes loading are queued.
 */
export function trackEvent(name: string, value?: number): void {
	if (!browser || !SITE_ID) {
		return;
	}

	if (!send(name, value)) {
		pending.push({ name, value });
	}
}

/**
 * Sends the purchase event at most once per order and browser.
 * The thank-you page can be refreshed safely.
 */
export function trackPurchaseOnce(orderToken: string, value: number): void {
	if (!browser || !SITE_ID) {
		return;
	}

	const key = `afrodita:fathom:purchase:${orderToken}`;
	try {
		if (localStorage.getItem(key)) {
			return;
		}
		localStorage.setItem(key, '1');
	} catch {
		// Storage can be unavailable in private mode; still send the event.
	}

	trackEvent('Purchase', value);
}
