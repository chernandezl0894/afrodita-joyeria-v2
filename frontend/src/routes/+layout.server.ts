import { listCategories } from '$lib/api';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async () => {
	try {
		const categories = await listCategories();
		return { categories: categories.data };
	} catch {
		return { categories: [] };
	}
};
