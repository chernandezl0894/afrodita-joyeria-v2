import { siteUrl } from '$lib/site';

type CognitoConfig = {
	domain: string;
	clientId: string;
};

export type TokenResponse = {
	access_token: string;
	id_token: string;
	refresh_token?: string;
	expires_in: number;
	token_type: string;
};

function config(): CognitoConfig {
	const domain = (process.env.COGNITO_DOMAIN ?? '').replace(/^https?:\/\//, '').replace(/\/$/, '');
	const clientId = process.env.COGNITO_CLIENT_ID ?? '';
	if (!domain || !clientId) {
		throw new Error('Cognito no configurado');
	}
	return { domain, clientId };
}

export function isCognitoConfigured(): boolean {
	return Boolean(process.env.COGNITO_DOMAIN && process.env.COGNITO_CLIENT_ID);
}

export function adminBaseUrl(origin: string): string {
	const configured = process.env.ADMIN_BASE_URL?.trim();
	return (configured || siteUrl() || origin).replace(/\/$/, '');
}

export function authorizeUrl(origin: string, state: string, codeChallenge: string): string {
	const { domain, clientId } = config();
	const params = new URLSearchParams({
		response_type: 'code',
		client_id: clientId,
		redirect_uri: `${origin}/admin/callback`,
		scope: 'openid email profile',
		state,
		code_challenge: codeChallenge,
		code_challenge_method: 'S256'
	});
	return `https://${domain}/oauth2/authorize?${params.toString()}`;
}

export function logoutUrl(origin: string): string {
	const { domain, clientId } = config();
	const params = new URLSearchParams({
		client_id: clientId,
		logout_uri: `${origin}/admin/login`
	});
	return `https://${domain}/logout?${params.toString()}`;
}

export async function exchangeCode(
	code: string,
	redirectUri: string,
	codeVerifier: string
): Promise<TokenResponse> {
	const { domain, clientId } = config();
	const body = new URLSearchParams({
		grant_type: 'authorization_code',
		client_id: clientId,
		code,
		redirect_uri: redirectUri,
		code_verifier: codeVerifier
	});

	const response = await fetch(`https://${domain}/oauth2/token`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
		body
	});
	if (!response.ok) {
		throw new Error(`Cognito token ${response.status}`);
	}
	return (await response.json()) as TokenResponse;
}

export async function refreshTokens(refreshToken: string): Promise<TokenResponse> {
	const { domain, clientId } = config();
	const body = new URLSearchParams({
		grant_type: 'refresh_token',
		client_id: clientId,
		refresh_token: refreshToken
	});

	const response = await fetch(`https://${domain}/oauth2/token`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
		body
	});
	if (!response.ok) {
		throw new Error(`Cognito refresh ${response.status}`);
	}
	return (await response.json()) as TokenResponse;
}

export function decodeJwt(token: string): Record<string, unknown> {
	const payload = token.split('.')[1];
	if (!payload) {
		return {};
	}
	try {
		return JSON.parse(Buffer.from(payload, 'base64url').toString('utf8')) as Record<
			string,
			unknown
		>;
	} catch {
		return {};
	}
}

export function groupsFromClaims(claims: Record<string, unknown>): string[] {
	const raw = claims['cognito:groups'];
	if (Array.isArray(raw)) {
		return raw.map(String);
	}
	if (typeof raw === 'string') {
		return raw
			.replace(/^\[|\]$/g, '')
			.split(',')
			.map((group) => group.trim().replace(/^"|"$/g, ''))
			.filter(Boolean);
	}
	return [];
}
