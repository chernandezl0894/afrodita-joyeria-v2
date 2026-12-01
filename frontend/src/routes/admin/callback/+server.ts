import { error, redirect } from '@sveltejs/kit';
import { adminBaseUrl, decodeJwt, exchangeCode, groupsFromClaims } from '$lib/server/cognito';
import { setSession } from '$lib/server/session';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ url, cookies }) => {
	const code = url.searchParams.get('code');
	const state = url.searchParams.get('state');
	const expectedState = cookies.get('afrodita_state');
	const verifier = cookies.get('afrodita_pkce');

	if (!code || !state || !expectedState || state !== expectedState || !verifier) {
		error(400, 'Solicitud de autenticación inválida');
	}

	const tokens = await exchangeCode(
		code,
		`${adminBaseUrl(url.origin)}/admin/callback`,
		verifier
	);
	const accessClaims = decodeJwt(tokens.access_token);
	const idClaims = decodeJwt(tokens.id_token);
	const accessGroups = groupsFromClaims(accessClaims);
	const groups = accessGroups.length > 0 ? accessGroups : groupsFromClaims(idClaims);

	if (!groups.includes('admin')) {
		error(403, 'No tienes acceso al panel de administración');
	}

	const email = String(idClaims.email ?? accessClaims.username ?? accessClaims.sub ?? '');

	setSession(cookies, {
		email,
		groups,
		accessToken: tokens.access_token,
		refreshToken: tokens.refresh_token,
		expiresAt: Date.now() + (tokens.expires_in ?? 3600) * 1000
	});
	cookies.delete('afrodita_state', { path: '/' });
	cookies.delete('afrodita_pkce', { path: '/' });

	throw redirect(302, '/admin');
};
