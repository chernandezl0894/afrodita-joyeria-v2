package admin

import "time"

type SyncState struct {
	Resource      string `json:"resource"`
	Status        string `json:"status"`
	LastRunAt     string `json:"lastRunAt,omitempty"`
	LastSuccessAt string `json:"lastSuccessAt,omitempty"`
	LastError     string `json:"lastError,omitempty"`
	Items         int    `json:"items"`
}

type SyncRun struct {
	Resource   string `json:"resource"`
	Status     string `json:"status"`
	StartedAt  string `json:"startedAt"`
	FinishedAt string `json:"finishedAt,omitempty"`
	Items      int    `json:"items"`
	Error      string `json:"error,omitempty"`
}

type Dashboard struct {
	Products   int         `json:"products"`
	Variants   int         `json:"variants"`
	Orders     int         `json:"orders"`
	Sync       []SyncState `json:"sync"`
	RecentRuns []SyncRun   `json:"recentRuns"`
}

type InventoryRow struct {
	ProductID      int64  `json:"productId"`
	ProductName    string `json:"productName"`
	ProductSlug    string `json:"productSlug"`
	VariantID      int64  `json:"variantId"`
	SKU            string `json:"sku"`
	Price          int64  `json:"price"`
	StockOnHand    int    `json:"stockOnHand"`
	StockAvailable int    `json:"stockAvailable"`
}

type OrderRow struct {
	ID            string    `json:"id"`
	Status        string    `json:"status"`
	PaymentStatus string    `json:"paymentStatus"`
	Customer      string    `json:"customer"`
	GrandTotal    int64     `json:"grandTotal"`
	PlacedAt      time.Time `json:"placedAt"`
}

type SyncReport struct {
	States []SyncState `json:"states"`
	Runs   []SyncRun   `json:"runs"`
}
