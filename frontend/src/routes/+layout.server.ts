import { listCategories } from '$lib/api';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ url }) => {
	if (url.pathname.startsWith('/admin')) {
		return { categories: [] };
	}

	try {
		const categories = await listCategories();
		return { categories: categories.data };
	} catch {
		return { categories: [] };
	}
};
