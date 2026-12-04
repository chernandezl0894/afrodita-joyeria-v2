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

export type ComplaintInput = {
	customerName: string;
	customerFatherLastName: string;
	customerMotherLastName: string;
	customerIdentificationType: string;
	customerIdentificationNumber: string;
	customerAddress: string;
	customerEmail: string;
	customerPhone: string;
	guardianFullname?: string;
	guardianIdentificationType?: string;
	guardianIdentificationNumber?: string;
	guardianEmail?: string;
	guardianPhone?: string;
	guardianAddress?: string;
	reclaimedAmount: string;
	contractedGoodType: string;
	description: string;
	claimType: string;
	claimDetail: string;
	claimOrden: string;
};

export type ComplaintResult = {
	uuid: string;
	source: string;
	claimType: string;
};

export class ApiError extends Error {
	status: number;
	code: string;
	fields: Record<string, string>;

	constructor(status: number, code: string, message: string, fields: Record<string, string> = {}) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.code = code;
		this.fields = fields;
	}
}

export async function createComplaint(input: ComplaintInput): Promise<ComplaintResult> {
	const response = await fetch(`${baseUrl()}/v1/complaints`, {
		method: 'POST',
		headers: {
			Accept: 'application/json',
			'Content-Type': 'application/json'
		},
		body: JSON.stringify(input),
		signal: AbortSignal.timeout(20000)
	});

	let body: {
		data?: ComplaintResult;
		error?: { code?: string; message?: string; details?: { fields?: Record<string, string> } };
	} = {};
	try {
		body = (await response.json()) as typeof body;
	} catch {
		// Ignore invalid error bodies.
	}

	if (!response.ok) {
		throw new ApiError(
			response.status,
			body.error?.code ?? 'complaints_error',
			body.error?.message ?? 'No pudimos registrar el reclamo.',
			body.error?.details?.fields ?? {}
		);
	}

	if (!body.data?.uuid) {
		throw new ApiError(502, 'complaints_error', 'No pudimos registrar el reclamo.');
	}

	return body.data;
}

export async function listProductReviews(productId: number): Promise<ApiItem<ProductReviews>> {
	return get<ApiItem<ProductReviews>>(`/v1/reviews?type=product&productId=${productId}`);
}
