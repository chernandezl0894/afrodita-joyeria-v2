import type { Product } from './types';

/**
 * Picks the best product image: the primary gallery image, then the product
 * image and finally a variant image. Some synced products have an empty
 * `product.image` but still have gallery images.
 */
export function productImage(product: Product, size?: string): string {
	const images = [...(product.images ?? [])].sort((a, b) => {
		if (a.isPrimary !== b.isPrimary) {
			return a.isPrimary ? -1 : 1;
		}
		return a.sortOrder - b.sortOrder;
	});

	for (const image of images) {
		const url = (size ? image.sizes?.[size] : undefined) ?? image.url;
		if (url) {
			return url;
		}
	}

	if (size && product.imageSizes?.[size]) {
		return product.imageSizes[size];
	}
	if (product.image) {
		return product.image;
	}

	return product.variants?.find((variant) => variant.image)?.image ?? '';
}
