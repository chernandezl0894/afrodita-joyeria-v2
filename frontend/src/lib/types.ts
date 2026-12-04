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

export type ProductReview = {
	id: number;
	rating: number;
	comment?: string | null;
	reviewerName: string;
	submittedAt?: string | null;
	source?: string;
	isVerifiedPurchase?: boolean;
};

export type ProductReviews = {
	average: number;
	count: number;
	items: ProductReview[];
};

export type Product = {
	id: number;
	name: string;
	slug: string;
	description: string;
	shortDescription?: string;
	material?: string;
	careInstructions?: string;
	sizeAndFit?: string;
	deliveryInfo?: string;
	reviews?: ProductReviews;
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

export type OrderStatus =
	| 'pending_payment'
	| 'reserved'
	| 'paid'
	| 'synced'
	| 'payment_failed'
	| 'sync_failed'
	| 'cancelled'
	| 'refunded';

export type OrderCustomer = {
	email: string;
	firstName?: string;
	lastName?: string;
	phone?: string;
	docType?: string;
	docNumber?: string;
	observation?: string;
};

export type OrderShipping = {
	countryId: number;
	departmentId: number;
	provinceId: number;
	districtId: number;
	departmentName?: string;
	provinceName?: string;
	districtName?: string;
	addressLine: string;
	reference?: string;
	method?: string;
	cost: number;
};

export type OrderItem = {
	variantId: number;
	sku: string;
	name: string;
	image?: string;
	quantity: number;
	unitPrice: number;
	lineTotal: number;
};

export type Order = {
	id: string;
	publicToken: string;
	status: OrderStatus;
	paymentStatus: string;
	currency: string;
	subtotal: number;
	shippingTotal: number;
	discountTotal: number;
	grandTotal: number;
	customer: OrderCustomer;
	shipping: OrderShipping;
	items: OrderItem[];
	mainStoreOrderId?: string;
	culqiChargeId?: string;
	createdAt: string;
	updatedAt: string;
};
