package mainstore

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchProductsParsesPageAndSendsAuth(t *testing.T) {
	var gotPath, gotAuth, gotUpdatedSince, gotCursor, gotPerPage string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotUpdatedSince = r.URL.Query().Get("updated_since")
		gotCursor = r.URL.Query().Get("cursor")
		gotPerPage = r.URL.Query().Get("per_page")

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [{
				"id": 37,
				"name": "Anillo",
				"slug": "anillo",
				"description": "desc",
				"image": "https://example.test/a.jpg",
				"image_sizes": {"thumb": "https://example.test/a-thumb.jpg"},
				"status": "published",
				"subcategory_id": 1,
				"brand_id": 6,
				"youtube_video_id": null,
				"created_at": "2024-01-01T00:00:00-05:00",
				"updated_at": "2024-01-02T00:00:00-05:00",
				"deleted_at": null,
				"tags": []
			}],
			"meta": {"next_cursor": "abc", "has_more": true, "per_page": 1, "synced_at": "2026-11-30T16:40:14-05:00"}
		}`))
	}))
	defer server.Close()

	client := New(server.URL, "secret-token")
	cursor := "prev"
	items, meta, err := client.FetchProducts(context.Background(), "2026-01-01T00:00:00Z", &cursor, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotPath != "/api/v1/sync/products" {
		t.Fatalf("unexpected path: %s", gotPath)
	}
	if gotAuth != "Bearer secret-token" {
		t.Fatalf("unexpected auth header: %s", gotAuth)
	}
	if gotUpdatedSince != "2026-01-01T00:00:00Z" || gotCursor != "prev" || gotPerPage != "1" {
		t.Fatalf("unexpected query: updated_since=%s cursor=%s per_page=%s", gotUpdatedSince, gotCursor, gotPerPage)
	}
	if len(items) != 1 || items[0].ID != 37 || items[0].BrandID != 6 {
		t.Fatalf("unexpected items: %+v", items)
	}
	if meta.NextCursor == nil || *meta.NextCursor != "abc" || !meta.HasMore {
		t.Fatalf("unexpected meta: %+v", meta)
	}
}

func TestFetchBrandsMapsErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   error
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, want: ErrUnauthorized},
		{name: "rate limited", status: http.StatusTooManyRequests, want: ErrRateLimited},
		{name: "unavailable", status: http.StatusBadGateway, want: ErrUnavailable},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
			}))
			defer server.Close()

			_, _, err := New(server.URL, "token").FetchBrands(context.Background(), "", nil, 10)
			if !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
		})
	}
}

func TestGetAddressesAcceptsIntegerBooleans(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [{
				"id": 1,
				"name": "Perú",
				"iso_code_2": "PE",
				"iso_code_3": "PER",
				"is_active": 1,
				"departments": [{
					"id": 26,
					"country_id": 1,
					"name": "Amazonas",
					"ubigeo_code": "01",
					"provinces": [{
						"id": 2,
						"department_id": 26,
						"name": "Bagua",
						"ubigeo_code": "0102",
						"shipping_price": "20.00",
						"is_active": 1,
						"districts": [{
							"id": 3,
							"province_id": 2,
							"name": "Aramango",
							"ubigeo_code": "010202",
							"shipping_price": "20.00",
							"has_delivery_express": 0,
							"is_active": true
						}]
					}],
					"updated_at": "2026-01-01T00:00:00Z"
				}],
				"updated_at": "2026-01-01T00:00:00Z"
			}],
			"meta": {"countries_count": 1, "synced_at": "2026-01-01T00:00:00Z"}
		}`))
	}))
	defer server.Close()

	client := New(server.URL, "token")
	countries, err := client.GetAddresses(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(countries) != 1 || !bool(countries[0].IsActive) {
		t.Fatalf("unexpected countries: %+v", countries)
	}
	province := countries[0].Departments[0].Provinces[0]
	if !bool(province.IsActive) || len(province.Districts) != 1 {
		t.Fatalf("unexpected province: %+v", province)
	}
	if bool(province.Districts[0].HasDeliveryExpress) {
		t.Fatal("expected has_delivery_express to be false")
	}
}
