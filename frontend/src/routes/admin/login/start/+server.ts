import { createHash, randomBytes } from 'node:crypto';
import { adminBaseUrl, authorizeUrl } from '$lib/server/cognito';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ url, cookies }) => {
	const state = randomBytes(16).toString('hex');
	const verifier = randomBytes(32).toString('base64url');
	const challenge = createHash('sha256').update(verifier).digest('base64url');
	const secure = url.protocol === 'https:';
	const base = adminBaseUrl(url.origin);

	cookies.set('afrodita_pkce', verifier, {
		path: '/',
		httpOnly: true,
		sameSite: 'lax',
		secure,
		maxAge: 600
	});
	cookies.set('afrodita_state', state, {
		path: '/',
		httpOnly: true,
		sameSite: 'lax',
		secure,
		maxAge: 600
	});

	return new Response(null, {
		status: 302,
		headers: {
			Location: authorizeUrl(base, state, challenge),
			'Cache-Control': 'no-store'
		}
	});
};
