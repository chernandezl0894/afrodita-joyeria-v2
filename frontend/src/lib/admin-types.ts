export type SyncState = {
	resource: string;
	status: string;
	lastRunAt?: string;
	lastSuccessAt?: string;
	lastError?: string;
	items: number;
};

export type SyncRun = {
	resource: string;
	status: string;
	startedAt: string;
	finishedAt?: string;
	items: number;
	error?: string;
};

export type AdminDashboard = {
	products: number;
	variants: number;
	orders: number;
	sync: SyncState[];
	recentRuns: SyncRun[];
};

export type InventoryRow = {
	productId: number;
	productName: string;
	productSlug: string;
	variantId: number;
	sku: string;
	price: number;
	stockOnHand: number;
	stockAvailable: number;
};

export type OrderRow = {
	id: string;
	status: string;
	paymentStatus: string;
	customer: string;
	grandTotal: number;
	placedAt: string;
};

export type SyncReport = {
	states: SyncState[];
	runs: SyncRun[];
};

export type Page<T> = {
	data: T[];
	meta?: { next_cursor?: string | null; has_more?: boolean };
};

export type Item<T> = { data: T };
