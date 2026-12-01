import { browser } from '$app/env';
import { cartCount, cartSubtotal, clampQuantity, type CartItem } from './cart';

const STORAGE_KEY = 'afrodita-cart-v1';

function readStoredCart(): CartItem[] {
	if (!browser) {
		return [];
	}

	try {
		const raw = localStorage.getItem(STORAGE_KEY);
		if (!raw) {
			return [];
		}
		const parsed: unknown = JSON.parse(raw);
		if (!Array.isArray(parsed)) {
			return [];
		}
		return parsed.filter(isCartItem).map((item) => ({
			...item,
			quantity: clampQuantity(item, item.quantity)
		}));
	} catch {
		return [];
	}
}

function isCartItem(value: unknown): value is CartItem {
	if (!value || typeof value !== 'object') {
		return false;
	}
	const item = value as Record<string, unknown>;
	return (
		typeof item.variantId === 'number' &&
		typeof item.productId === 'number' &&
		typeof item.slug === 'string' &&
		typeof item.name === 'string' &&
		typeof item.sku === 'string' &&
		typeof item.price === 'number' &&
		typeof item.quantity === 'number'
	);
}

class CartStore {
	items = $state<CartItem[]>([]);
	ready = $state(false);

	count = $derived(cartCount(this.items));
	subtotal = $derived(cartSubtotal(this.items));

	init(): void {
		if (!browser || this.ready) {
			return;
		}
		this.items = readStoredCart();
		this.ready = true;
	}

	add(item: Omit<CartItem, 'quantity'>, quantity = 1): void {
		this.init();
		const existing = this.items.find((entry) => entry.variantId === item.variantId);
		if (existing) {
			existing.quantity = clampQuantity(existing, existing.quantity + quantity);
			existing.stockAvailable = item.stockAvailable;
		} else {
			const next: CartItem = { ...item, quantity: 1 };
			next.quantity = clampQuantity(next, quantity);
			this.items.push(next);
		}
		this.save();
	}

	setQuantity(variantId: number, quantity: number): void {
		const item = this.items.find((entry) => entry.variantId === variantId);
		if (!item) {
			return;
		}
		item.quantity = clampQuantity(item, quantity);
		this.save();
	}

	remove(variantId: number): void {
		this.items = this.items.filter((item) => item.variantId !== variantId);
		this.save();
	}

	clear(): void {
		this.items = [];
		this.save();
	}

	private save(): void {
		if (!browser) {
			return;
		}
		try {
			localStorage.setItem(STORAGE_KEY, JSON.stringify(this.items));
		} catch {
			// Storage can be unavailable in private mode; keep the in-memory cart.
		}
	}
}

export const cart = new CartStore();
