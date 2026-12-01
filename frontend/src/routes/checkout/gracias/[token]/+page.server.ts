import { error } from '@sveltejs/kit';
import { getOrder } from '$lib/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, setHeaders }) => {
	try {
		const { data } = await getOrder(params.token);
		setHeaders({ 'cache-control': 'no-store' });
		return { order: data };
	} catch {
		error(404, 'No encontramos este pedido');
	}
};
