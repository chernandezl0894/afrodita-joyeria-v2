import { fail, redirect } from '@sveltejs/kit';
import { adminGet, adminPost } from '$lib/server/admin-api';
import type { OrderRow, Page } from '$lib/admin-types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	if (!locals.admin) {
		throw redirect(302, '/admin/login');
	}

	const status = url.searchParams.get('status')?.trim() ?? '';
	const query = new URLSearchParams({ limit: '100' });
	if (status) {
		query.set('status', status);
	}

	let rows: OrderRow[];
	try {
		const response = await adminGet<Page<OrderRow>>(
			`/v1/admin/orders?${query.toString()}`,
			locals.admin.accessToken
		);
		rows = response.data;
	} catch {
		rows = [];
	}

	return { rows, status };
};

export const actions: Actions = {
	retry: async ({ locals, request }) => {
		if (!locals.admin) {
			throw redirect(302, '/admin/login');
		}

		const form = await request.formData();
		const orderId = String(form.get('orderId') ?? '').trim();
		if (!orderId || orderId.length > 64) {
			return fail(400, { message: 'Orden inválida.' });
		}

		try {
			await adminPost<{ status: string }>(
				`/v1/admin/orders/${encodeURIComponent(orderId)}/retry-sync`,
				locals.admin.accessToken
			);
			return { success: true, message: 'Sync reintentado. La orden quedó sincronizada.' };
		} catch {
			return fail(502, { message: 'No se pudo reintentar el sync. Revisa los logs del API.' });
		}
	}
};
