import { redirect } from '@sveltejs/kit';
import type { Handle, HandleServerError } from '@sveltejs/kit/hooks';
import { getSession } from '$lib/server/session';

export const handle: Handle = async ({ event, resolve }) => {
	const session = getSession(event.cookies);
	event.locals.admin = session ?? undefined;

	const path = event.url.pathname;
	const isAdmin = path === '/admin' || path.startsWith('/admin/');
	const isAuthPage =
		path === '/admin/login' || path === '/admin/login/start' || path === '/admin/callback';

	if (isAdmin && !isAuthPage && !session) {
		throw redirect(302, '/admin/login');
	}

	if (path === '/admin/login' && session) {
		throw redirect(302, '/admin');
	}

	const response = await resolve(event);
	if (isAdmin) {
		response.headers.set('Cache-Control', 'no-store');
	}
	return response;
};

export const handleError: HandleServerError = ({ error, event, status, message }) => {
	console.error(
		JSON.stringify({
			level: 'error',
			msg: 'ssr.error',
			status,
			message,
			path: event.url.pathname,
			error: error instanceof Error ? (error.stack ?? error.message) : String(error)
		})
	);

	return { message: 'Internal Error' };
};
