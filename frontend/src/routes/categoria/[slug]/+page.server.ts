import { error } from '@sveltejs/kit';
import { listCategories, listProducts } from '$lib/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params }) => {
	const categories = await listCategories();
	const category = categories.data.find((item) => item.slug === params.slug);
	if (!category) {
		error(404, 'Categoría no encontrada');
	}

	const products = await listProducts({ category: String(category.id), limit: 100 });
	return { category, products: products.data };
};
