import { listCategories, listProducts } from '$lib/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async () => {
	const [products, categories] = await Promise.all([
		listProducts({ limit: 8 }),
		listCategories()
	]);

	return { products: products.data, categories: categories.data };
};
