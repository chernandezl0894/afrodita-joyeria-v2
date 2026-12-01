import { redirect } from '@sveltejs/kit';
import { adminGet } from '$lib/server/admin-api';
import type { Item, SyncReport } from '$lib/admin-types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.admin) {
		throw redirect(302, '/admin/login');
	}

	let report: SyncReport | null;
	try {
		const response = await adminGet<Item<SyncReport>>(
			'/v1/admin/sync',
			locals.admin.accessToken
		);
		report = response.data;
	} catch {
		report = null;
	}

	return { report };
};
