export type CartItem = {
	variantId: number;
	productId: number;
	slug: string;
	name: string;
	sku: string;
	image?: string;
	imageSizes?: Record<string, string>;
	price: number;
	originalPrice?: number;
	color?: string;
	size?: string;
	quantity: number;
	stockAvailable: number;
};

export function lineTotal(item: CartItem): number {
	return item.price * item.quantity;
}

export function cartSubtotal(items: CartItem[]): number {
	return items.reduce((sum, item) => sum + lineTotal(item), 0);
}

export function cartCount(items: CartItem[]): number {
	return items.reduce((sum, item) => sum + item.quantity, 0);
}

export function clampQuantity(item: CartItem, quantity: number): number {
	const max = Math.max(1, item.stockAvailable);
	return Math.min(max, Math.max(1, Math.trunc(quantity) || 1));
}
