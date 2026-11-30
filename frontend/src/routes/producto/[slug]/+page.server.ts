import { error } from '@sveltejs/kit';
import { getProduct } from '$lib/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params }) => {
	try {
		const product = await getProduct(params.slug);
		return { product: product.data };
	} catch {
		error(404, 'Producto no encontrado');
	}
};
