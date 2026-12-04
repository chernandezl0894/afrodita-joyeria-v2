package mainstore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	ErrUnauthorized = errors.New("mainstore: unauthorized")
	ErrRateLimited  = errors.New("mainstore: rate limited")
	ErrUnavailable  = errors.New("mainstore: unavailable")
	ErrNotFound     = errors.New("mainstore: not found")
)

// APIError is a structured error returned by the main store.
type APIError struct {
	Status  int
	Code    string
	Message string
	Details map[string][]string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("mainstore: %d %s: %s", e.Status, e.Code, e.Message)
}

// Client is a client for the main store sync and order API.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// New creates a client for the given base URL and Sanctum token.
func New(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

type fetchOptions struct {
	updatedSince string
	cursor       *string
	perPage      int
	extraQuery   url.Values
}

type itemEnvelope[T any] struct {
	Data T `json:"data"`
}

func (c *Client) fetchPage[T any](ctx context.Context, resource string, opts fetchOptions) ([]T, PageMeta, error) {
	endpoint, err := url.Parse(c.baseURL + "/api/v1/sync/" + resource)
	if err != nil {
		return nil, PageMeta{}, fmt.Errorf("mainstore: build url: %w", err)
	}

	query := endpoint.Query()
	if opts.updatedSince != "" {
		query.Set("updated_since", opts.updatedSince)
	}
	if opts.cursor != nil && *opts.cursor != "" {
		query.Set("cursor", *opts.cursor)
	}
	if opts.perPage > 0 {
		query.Set("per_page", strconv.Itoa(opts.perPage))
	}
	for key, values := range opts.extraQuery {
		for _, value := range values {
			query.Add(key, value)
		}
	}
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, PageMeta{}, fmt.Errorf("mainstore: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, PageMeta{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, PageMeta{}, c.apiError(resp)
	}

	var decoded page[T]
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, PageMeta{}, fmt.Errorf("mainstore: decode %s: %w", resource, err)
	}

	return decoded.Data, decoded.Meta, nil
}

func (c *Client) postJSON[T any](ctx context.Context, path string, payload any) (T, error) {
	var zero T

	body, err := json.Marshal(payload)
	if err != nil {
		return zero, fmt.Errorf("mainstore: encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+path,
		bytes.NewReader(body),
	)
	if err != nil {
		return zero, fmt.Errorf("mainstore: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return zero, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return zero, c.apiError(resp)
	}

	var decoded itemEnvelope[T]
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return zero, fmt.Errorf("mainstore: decode order response: %w", err)
	}
	return decoded.Data, nil
}

func (c *Client) apiError(resp *http.Response) error {
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return ErrUnauthorized
	case resp.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case resp.StatusCode == http.StatusTooManyRequests:
		return ErrRateLimited
	case resp.StatusCode >= http.StatusInternalServerError:
		return fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	var envelope struct {
		Error struct {
			Code    string              `json:"code"`
			Message string              `json:"message"`
			Details map[string][]string `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &envelope)

	return &APIError{
		Status:  resp.StatusCode,
		Code:    envelope.Error.Code,
		Message: envelope.Error.Message,
		Details: envelope.Error.Details,
	}
}

func (c *Client) FetchBrands(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Brand, PageMeta, error) {
	return c.fetchPage[Brand](ctx, "brands", fetchOptions{updatedSince: updatedSince, cursor: cursor, perPage: perPage})
}

func (c *Client) FetchCategories(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Category, PageMeta, error) {
	return c.fetchPage[Category](ctx, "categories", fetchOptions{updatedSince: updatedSince, cursor: cursor, perPage: perPage})
}

func (c *Client) FetchSubcategories(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Subcategory, PageMeta, error) {
	return c.fetchPage[Subcategory](ctx, "subcategories", fetchOptions{updatedSince: updatedSince, cursor: cursor, perPage: perPage})
}

func (c *Client) FetchTags(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Tag, PageMeta, error) {
	return c.fetchPage[Tag](ctx, "tags", fetchOptions{updatedSince: updatedSince, cursor: cursor, perPage: perPage})
}

func (c *Client) FetchProducts(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Product, PageMeta, error) {
	return c.fetchPage[Product](ctx, "products", fetchOptions{updatedSince: updatedSince, cursor: cursor, perPage: perPage})
}

func (c *Client) FetchVariants(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Variant, PageMeta, error) {
	return c.fetchPage[Variant](ctx, "variants", fetchOptions{updatedSince: updatedSince, cursor: cursor, perPage: perPage})
}

func (c *Client) FetchVariantImages(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]VariantImage, PageMeta, error) {
	return c.fetchPage[VariantImage](ctx, "variant-images", fetchOptions{updatedSince: updatedSince, cursor: cursor, perPage: perPage})
}

func (c *Client) FetchInventory(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Inventory, PageMeta, error) {
	return c.fetchPage[Inventory](ctx, "inventory", fetchOptions{updatedSince: updatedSince, cursor: cursor, perPage: perPage})
}

// GetInventoryBatch returns stock and current price for the given variants.
func (c *Client) GetInventoryBatch(ctx context.Context, variantIDs []int64) ([]InventoryBatch, error) {
	ids := make([]string, 0, len(variantIDs))
	for _, id := range variantIDs {
		ids = append(ids, strconv.FormatInt(id, 10))
	}
	extra := url.Values{}
	extra.Set("variant_ids", strings.Join(ids, ","))

	data, _, err := c.fetchPage[InventoryBatch](ctx, "inventory", fetchOptions{extraQuery: extra})
	return data, err
}

// CreateOrder reserves stock in the main store.
func (c *Client) CreateOrder(ctx context.Context, payload CreateOrderRequest) (RemoteOrder, error) {
	return c.postJSON[RemoteOrder](ctx, "/api/v1/orders", payload)
}

// ConfirmPayment marks an order as paid or refunded.
func (c *Client) ConfirmPayment(ctx context.Context, externalOrderID string, payload PaymentRequest) (RemoteOrder, error) {
	path := "/api/v1/orders/" + url.PathEscape(externalOrderID) + "/payment"
	return c.postJSON[RemoteOrder](ctx, path, payload)
}

// CancelOrder restores stock for an order.
func (c *Client) CancelOrder(ctx context.Context, externalOrderID string, payload CancelOrderRequest) (RemoteOrder, error) {
	path := "/api/v1/orders/" + url.PathEscape(externalOrderID) + "/cancel"
	return c.postJSON[RemoteOrder](ctx, path, payload)
}

// GetAddresses returns the country/department/province/district tree used at checkout.
func (c *Client) GetAddresses(ctx context.Context) ([]AddressCountry, error) {
	countries, _, err := c.fetchPage[AddressCountry](ctx, "addresses", fetchOptions{})
	return countries, err
}

// FetchReviews returns approved store or product reviews.
func (c *Client) FetchReviews(ctx context.Context, reviewType string, productID int64) ([]Review, error) {
	extra := url.Values{}
	extra.Set("per_page", "100")
	if reviewType != "" {
		extra.Set("type", reviewType)
	}
	if productID > 0 {
		extra.Set("product_id", strconv.FormatInt(productID, 10))
	}

	data, _, err := c.fetchPage[Review](ctx, "reviews", fetchOptions{extraQuery: extra})
	return data, err
}

// GetProvince returns a province with its shipping price.
func (c *Client) GetProvince(ctx context.Context, provinceID int64) (Province, error) {
	provinces, _, err := c.fetchPage[Province](ctx, "provinces", fetchOptions{perPage: 200})
	if err != nil {
		return Province{}, err
	}
	for _, province := range provinces {
		if province.ID == provinceID {
			return province, nil
		}
	}
	return Province{}, ErrNotFound
}
