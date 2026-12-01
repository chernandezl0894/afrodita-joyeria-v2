import { redirect } from '@sveltejs/kit';
import { adminGet } from '$lib/server/admin-api';
import type { InventoryRow, Page } from '$lib/admin-types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.admin) {
		throw redirect(302, '/admin/login');
	}

	let rows: InventoryRow[];
	try {
		const response = await adminGet<Page<InventoryRow>>(
			'/v1/admin/inventory?limit=100',
			locals.admin.accessToken
		);
		rows = response.data;
	} catch {
		rows = [];
	}

	return { rows };
};
