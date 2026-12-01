import { redirect } from '@sveltejs/kit';
import { isCognitoConfigured, logoutUrl } from '$lib/server/cognito';
import { clearSession } from '$lib/server/session';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ url, cookies }) => {
	clearSession(cookies);
	const target = isCognitoConfigured() ? logoutUrl(url.origin) : '/admin/login';
	throw redirect(302, target);
};
