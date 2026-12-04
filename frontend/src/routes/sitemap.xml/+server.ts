import { listCategories, listSitemapProducts } from '$lib/api';
import { policyList } from '$lib/content/policies';
import { siteUrl } from '$lib/site';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async () => {
	const base = siteUrl();
	const [products, categories] = await Promise.all([listSitemapProducts(), listCategories()]);

	const entries = [
		{ loc: `${base}/`, lastmod: undefined as string | undefined },
		{ loc: `${base}/politicas`, lastmod: undefined as string | undefined },
		{ loc: `${base}/libro-de-reclamaciones`, lastmod: undefined as string | undefined },
		...policyList.map((policy) => ({
			loc: `${base}/politicas/${policy.slug}`,
			lastmod: undefined as string | undefined
		})),
		...categories.data.map((category) => ({
			loc: `${base}/categoria/${category.slug}`,
			lastmod: category.updatedAt
		})),
		...products.data.map((product) => ({
			loc: `${base}/producto/${product.slug}`,
			lastmod: product.updatedAt
		}))
	];

	const body = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${entries
	.map(
		(entry) =>
			`  <url><loc>${entry.loc}</loc>${entry.lastmod ? `<lastmod>${entry.lastmod}</lastmod>` : ''}</url>`
	)
	.join('\n')}
</urlset>
`;

	return new Response(body, {
		headers: {
			'Content-Type': 'application/xml',
			'Cache-Control': 'public, max-age=3600'
		}
	});
};
