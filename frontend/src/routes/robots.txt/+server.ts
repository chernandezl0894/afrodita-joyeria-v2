import { siteUrl } from '$lib/site';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = () => {
	const body = `User-agent: *
Allow: /
Disallow: /admin
Disallow: /checkout
Disallow: /carrito

Sitemap: ${siteUrl()}/sitemap.xml
`;

	return new Response(body, {
		headers: {
			'Content-Type': 'text/plain'
		}
	});
};
