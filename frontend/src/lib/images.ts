import type { Product } from './types';

/**
 * Widths published by the main store image profiles. Keep this map in sync
 * with `ec-shop.store/config/media.php`.
 */
const IMAGE_WIDTHS: Record<string, number> = {
	thumbnail: 240,
	small: 480,
	gallery: 1080
};

export type ResponsiveImage = {
	src: string;
	srcset?: string;
	sizes?: string;
	width: number;
	height: number;
};

function sortedImages(product: Product) {
	return [...(product.images ?? [])].sort((a, b) => {
		if (a.isPrimary !== b.isPrimary) {
			return a.isPrimary ? -1 : 1;
		}
		return a.sortOrder - b.sortOrder;
	});
}

/**
 * Picks the best product image: the primary gallery image, then the product
 * image and finally a variant image. Some synced products have an empty
 * `product.image` but still have gallery images.
 */
export function productImage(product: Product, size?: string): string {
	for (const image of sortedImages(product)) {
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

/**
 * Builds a responsive image descriptor from the main store image variants.
 * Falls back to the original URL when no variants exist.
 */
export function responsiveImage(
	sizes: Record<string, string> | undefined,
	fallback: string,
	layoutSizes: string,
	intrinsic = { width: 1080, height: 1080 }
): ResponsiveImage {
	const candidates = Object.entries(sizes ?? {})
		.filter(([key, url]) => Boolean(url) && IMAGE_WIDTHS[key] !== undefined)
		.sort((a, b) => (IMAGE_WIDTHS[a[0]] ?? 0) - (IMAGE_WIDTHS[b[0]] ?? 0))
		.map(([key, url]) => `${url} ${IMAGE_WIDTHS[key]}w`);

	const src = sizes?.small ?? sizes?.gallery ?? sizes?.thumbnail ?? fallback;

	return {
		src,
		srcset: candidates.length > 1 ? candidates.join(', ') : undefined,
		sizes: candidates.length > 1 ? layoutSizes : undefined,
		...intrinsic
	};
}

export function productImageResponsive(product: Product, layoutSizes: string): ResponsiveImage {
	const primary = sortedImages(product)[0];
	const sizes = primary?.sizes ?? product.imageSizes;
	const fallback =
		sizes?.small ??
		sizes?.gallery ??
		primary?.url ??
		product.image ??
		product.variants?.find((variant) => variant.image)?.image ??
		'';

	return responsiveImage(sizes, fallback, layoutSizes);
}
