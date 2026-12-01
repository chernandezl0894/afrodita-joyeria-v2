import { adminBaseUrl, isCognitoConfigured, logoutUrl } from '$lib/server/cognito';
import { clearSession } from '$lib/server/session';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ url, cookies }) => {
	clearSession(cookies);
	const target = isCognitoConfigured() ? logoutUrl(adminBaseUrl(url.origin)) : '/admin/login';
	return new Response(null, { status: 302, headers: { Location: target } });
};
