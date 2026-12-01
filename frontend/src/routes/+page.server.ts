import { listCategories, listProducts, listStoreReviews } from '$lib/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async () => {
	const [products, categories, reviews] = await Promise.all([
		listProducts({ limit: 8 }),
		listCategories(),
		listStoreReviews().catch(() => ({
			data: { average: 0, count: 0, items: [] }
		}))
	]);

	return {
		products: products.data,
		categories: categories.data,
		storeReviews: reviews.data
	};
};
