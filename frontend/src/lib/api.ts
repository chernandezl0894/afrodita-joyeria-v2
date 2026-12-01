import { API_BASE_URL } from '$app/env/private';
import type { ApiItem, ApiList, Brand, Category, Order, Product, ProductReviews } from './types';

function baseUrl(): string {
	return API_BASE_URL.replace(/\/$/, '');
}

async function get<T>(path: string): Promise<T> {
	const response = await fetch(`${baseUrl()}${path}`, {
		headers: { Accept: 'application/json' },
		signal: AbortSignal.timeout(15000)
	});
	if (!response.ok) {
		throw new Error(`API ${response.status} ${path}`);
	}
	return (await response.json()) as T;
}

export type ProductQuery = {
	limit?: number;
	category?: string;
	subcategory?: string;
	brand?: string;
	cursor?: string;
};

export async function listProducts(query: ProductQuery = {}): Promise<ApiList<Product>> {
	const search = new URLSearchParams();
	if (query.limit) search.set('limit', String(query.limit));
	if (query.category) search.set('category', query.category);
	if (query.subcategory) search.set('subcategory', query.subcategory);
	if (query.brand) search.set('brand', query.brand);
	if (query.cursor) search.set('cursor', query.cursor);
	const suffix = search.toString();
	return get<ApiList<Product>>(`/v1/products${suffix ? `?${suffix}` : ''}`);
}

export async function listAllProducts(): Promise<Product[]> {
	const products: Product[] = [];
	let cursor: string | undefined;

	for (;;) {
		const page = await listProducts({ limit: 100, cursor });
		products.push(...page.data);
		if (!page.meta?.has_more || !page.meta.next_cursor) {
			break;
		}
		cursor = page.meta.next_cursor;
	}

	return products;
}

export type SitemapProduct = { slug: string; updatedAt: string };

export async function listSitemapProducts(): Promise<{ data: SitemapProduct[] }> {
	return get<{ data: SitemapProduct[] }>('/v1/sitemap/products');
}

export async function getProduct(slug: string): Promise<ApiItem<Product>> {
	return get<ApiItem<Product>>(`/v1/products/${encodeURIComponent(slug)}`);
}

export async function listCategories(): Promise<ApiList<Category>> {
	return get<ApiList<Category>>('/v1/categories');
}

export async function listBrands(): Promise<ApiList<Brand>> {
	return get<ApiList<Brand>>('/v1/brands');
}

export async function getOrder(token: string): Promise<ApiItem<Order>> {
	return get<ApiItem<Order>>(`/v1/orders/${encodeURIComponent(token)}`);
}

export async function listStoreReviews(): Promise<ApiItem<ProductReviews>> {
	return get<ApiItem<ProductReviews>>('/v1/reviews?type=store');
}

export async function listProductReviews(productId: number): Promise<ApiItem<ProductReviews>> {
	return get<ApiItem<ProductReviews>>(`/v1/reviews?type=product&productId=${productId}`);
}
