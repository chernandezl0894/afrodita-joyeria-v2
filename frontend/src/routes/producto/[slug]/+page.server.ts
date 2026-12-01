import { error } from '@sveltejs/kit';
import { getProduct, listProductReviews, listProducts, listStoreReviews } from '$lib/api';
import type { Product } from '$lib/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params }) => {
	try {
		const product = await getProduct(params.slug);
		const emptyReviews = { average: 0, count: 0, items: [] };

		const [related, productReviews, storeReviews] = await Promise.all([
			(async () => {
				if (!product.data.categoryId) {
					return [] as Product[];
				}
				try {
					const listing = await listProducts({
						category: String(product.data.categoryId),
						limit: 8
					});
					return listing.data.filter((entry) => entry.id !== product.data.id).slice(0, 4);
				} catch {
					return [] as Product[];
				}
			})(),
			listProductReviews(product.data.id).catch(() => ({ data: emptyReviews })),
			listStoreReviews().catch(() => ({ data: emptyReviews }))
		]);

		return {
			product: product.data,
			related,
			productReviews: productReviews.data,
			storeReviews: storeReviews.data
		};
	} catch {
		error(404, 'Producto no encontrado');
	}
};
