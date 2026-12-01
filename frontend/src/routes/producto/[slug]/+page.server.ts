import { error } from '@sveltejs/kit';
import { getProduct, listProducts } from '$lib/api';
import type { Product } from '$lib/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params }) => {
	try {
		const product = await getProduct(params.slug);

		let related: Product[] = [];
		if (product.data.categoryId) {
			try {
				const listing = await listProducts({
					category: String(product.data.categoryId),
					limit: 6
				});
				related = listing.data.filter((entry) => entry.id !== product.data.id).slice(0, 3);
			} catch {
				related = [];
			}
		}

		return { product: product.data, related };
	} catch {
		error(404, 'Producto no encontrado');
	}
};
