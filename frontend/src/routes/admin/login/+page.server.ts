import { isCognitoConfigured } from '$lib/server/cognito';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async () => {
	return { configured: isCognitoConfigured() };
};
