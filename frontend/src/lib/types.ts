export type Variant = {
	id: number;
	productId: number;
	sku: string;
	price: number;
	salePrice?: number | null;
	color?: string;
	hex?: string;
	size?: string;
	image?: string;
	imageSizes?: Record<string, string>;
	stockOnHand: number;
	stockAvailable: number;
	updatedAt: string;
};

export type ProductImage = {
	id: string;
	url: string;
	sizes?: Record<string, string>;
	sortOrder: number;
	isPrimary: boolean;
	alt?: string;
	variantId?: number | null;
};

export type Tag = { id: number; name: string; slug: string };

export type Product = {
	id: number;
	name: string;
	slug: string;
	description: string;
	status: string;
	brandId: number;
	categoryId: number;
	subcategoryId: number;
	image: string;
	imageSizes?: Record<string, string>;
	youtubeVideoId?: string;
	tags?: Tag[];
	variants?: Variant[];
	images?: ProductImage[];
	createdAt: string;
	updatedAt: string;
};

export type Brand = {
	id: number;
	name: string;
	slug: string;
	image?: string;
	imageSizes?: Record<string, string>;
	isActive: boolean;
	updatedAt: string;
};

export type Category = {
	id: number;
	name: string;
	slug: string;
	image?: string;
	imageSizes?: Record<string, string>;
	isActive: boolean;
	updatedAt: string;
};

export type ApiList<T> = {
	data: T[];
	meta?: { next_cursor?: string | null; has_more?: boolean };
};

export type ApiItem<T> = { data: T };
