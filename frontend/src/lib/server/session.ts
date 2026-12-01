import { createHmac, timingSafeEqual } from 'node:crypto';
import type { Cookies } from '@sveltejs/kit';

export const SESSION_COOKIE = 'afrodita_admin';

export type AdminSession = {
	email: string;
	groups: string[];
	accessToken: string;
	refreshToken?: string;
	expiresAt: number;
};

function secret(): string {
	const value = process.env.SESSION_SECRET?.trim();
	if (!value || value === 'change-me-in-production') {
		throw new Error('SESSION_SECRET is not configured with a strong value');
	}
	return value;
}

function sign(payload: string): string {
	return createHmac('sha256', secret()).update(payload).digest('base64url');
}

export function encodeSession(session: AdminSession): string {
	const payload = Buffer.from(JSON.stringify(session)).toString('base64url');
	return `${payload}.${sign(payload)}`;
}

export function decodeSession(value: string): AdminSession | null {
	const [payload, signature] = value.split('.');
	if (!payload || !signature) {
		return null;
	}

	const expected = sign(payload);
	if (signature.length !== expected.length) {
		return null;
	}
	if (!timingSafeEqual(Buffer.from(signature), Buffer.from(expected))) {
		return null;
	}

	try {
		const session = JSON.parse(Buffer.from(payload, 'base64url').toString('utf8')) as AdminSession;
		if (!session.accessToken || !session.expiresAt) {
			return null;
		}
		return session;
	} catch {
		return null;
	}
}

const cookieOptions = {
	path: '/',
	httpOnly: true,
	sameSite: 'lax' as const,
	secure: process.env.NODE_ENV === 'production',
	maxAge: 60 * 60
};

export function setSession(cookies: Cookies, session: AdminSession): void {
	cookies.set(SESSION_COOKIE, encodeSession(session), cookieOptions);
}

export function getSession(cookies: Cookies): AdminSession | null {
	const value = cookies.get(SESSION_COOKIE);
	if (!value) {
		return null;
	}
	const session = decodeSession(value);
	if (!session) {
		return null;
	}
	if (session.expiresAt <= Date.now()) {
		return null;
	}
	return session;
}

export function clearSession(cookies: Cookies): void {
	cookies.delete(SESSION_COOKIE, { path: '/' });
}
