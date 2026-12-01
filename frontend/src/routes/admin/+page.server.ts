import { redirect } from '@sveltejs/kit';
import { adminGet } from '$lib/server/admin-api';
import type { AdminDashboard, Item } from '$lib/admin-types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.admin) {
		throw redirect(302, '/admin/login');
	}

	let dashboard: AdminDashboard | null;
	try {
		const response = await adminGet<Item<AdminDashboard>>(
			'/v1/admin/dashboard',
			locals.admin.accessToken
		);
		dashboard = response.data;
	} catch {
		dashboard = null;
	}

	return { dashboard };
};
