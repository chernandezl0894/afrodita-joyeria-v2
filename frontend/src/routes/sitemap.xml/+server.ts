import { listCategories, listSitemapProducts } from '$lib/api';
import { policyList } from '$lib/content/policies';
import { siteUrl } from '$lib/site';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async () => {
	const base = siteUrl();
	const [products, categories] = await Promise.all([listSitemapProducts(), listCategories()]);

	const productLastmod = products.data
		.map((product) => product.updatedAt)
		.filter(Boolean)
		.sort()
		.at(-1);
	const categoryLastmod = categories.data
		.map((category) => category.updatedAt)
		.filter(Boolean)
		.sort()
		.at(-1);
	const catalogLastmod = [productLastmod, categoryLastmod].filter(Boolean).sort().at(-1);
	const policiesLastmod = '2026-12-03T00:00:00Z';
	const complaintsLastmod = '2026-12-04T00:00:00Z';

	const entries = [
		{ loc: `${base}/`, lastmod: catalogLastmod },
		{ loc: `${base}/politicas`, lastmod: policiesLastmod },
		{ loc: `${base}/libro-de-reclamaciones`, lastmod: complaintsLastmod },
		...policyList.map((policy) => ({
			loc: `${base}/politicas/${policy.slug}`,
			lastmod: policiesLastmod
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
