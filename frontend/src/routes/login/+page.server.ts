import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

// The v2 storefront has no customer accounts. Old /login links now go to the home page.
export const load: PageServerLoad = () => {
	redirect(301, '/');
};
