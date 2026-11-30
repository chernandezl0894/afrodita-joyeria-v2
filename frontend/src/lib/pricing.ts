import type { Product, Variant } from './types';

export function currentPrice(variant: Variant): number {
	return variant.salePrice && variant.salePrice > 0 ? variant.salePrice : variant.price;
}

export function displayVariant(product: Product): Variant | undefined {
	const variants = product.variants ?? [];
	const available = variants.filter((variant) => variant.stockAvailable > 0);
	const pool = available.length > 0 ? available : variants;
	return [...pool].sort((a, b) => currentPrice(a) - currentPrice(b))[0];
}

export function productPrice(product: Product): { current: number; original?: number } {
	const variant = displayVariant(product);
	if (!variant) {
		return { current: 0 };
	}
	const original = variant.salePrice && variant.salePrice > 0 ? variant.price : undefined;
	return { current: currentPrice(variant), original };
}

export function inStock(product: Product): boolean {
	return (product.variants ?? []).some((variant) => variant.stockAvailable > 0);
}

export function totalStock(product: Product): number {
	return (product.variants ?? []).reduce((sum, variant) => sum + variant.stockAvailable, 0);
}
