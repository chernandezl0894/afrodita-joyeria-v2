import { listCategories, listProducts, listStoreReviews } from '$lib/api';
import type { PageServerLoad } from './$types';

const LATEST_PER_CATEGORY = 8;

export const load: PageServerLoad = async () => {
	const [categories, reviews] = await Promise.all([
		listCategories(),
		listStoreReviews().catch(() => ({
			data: { average: 0, count: 0, items: [] }
		}))
	]);

	const sections = await Promise.all(
		categories.data.map(async (category) => {
			const products = await listProducts({
				category: String(category.id),
				limit: LATEST_PER_CATEGORY
			}).catch(() => ({ data: [] }));

			return { category, products: products.data };
		})
	);

	return {
		sections: sections.filter((section) => section.products.length > 0),
		categories: categories.data,
		storeReviews: reviews.data
	};
};
