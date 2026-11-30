package mainstore

import (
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

// Client is a read-only client for the main store sync API.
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
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

type fetchOptions struct {
	updatedSince string
	cursor       *string
	perPage      int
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

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, PageMeta{}, ErrUnauthorized
	case resp.StatusCode == http.StatusNotFound:
		return nil, PageMeta{}, ErrNotFound
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, PageMeta{}, ErrRateLimited
	case resp.StatusCode >= http.StatusInternalServerError:
		return nil, PageMeta{}, ErrUnavailable
	case resp.StatusCode != http.StatusOK:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, PageMeta{}, fmt.Errorf(
			"mainstore: unexpected status %d: %s",
			resp.StatusCode,
			strings.TrimSpace(string(body)),
		)
	}

	var decoded page[T]
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, PageMeta{}, fmt.Errorf("mainstore: decode %s: %w", resource, err)
	}

	return decoded.Data, decoded.Meta, nil
}

func (c *Client) FetchBrands(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Brand, PageMeta, error) {
	return c.fetchPage[Brand](ctx, "brands", fetchOptions{updatedSince, cursor, perPage})
}

func (c *Client) FetchCategories(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Category, PageMeta, error) {
	return c.fetchPage[Category](ctx, "categories", fetchOptions{updatedSince, cursor, perPage})
}

func (c *Client) FetchSubcategories(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Subcategory, PageMeta, error) {
	return c.fetchPage[Subcategory](ctx, "subcategories", fetchOptions{updatedSince, cursor, perPage})
}

func (c *Client) FetchTags(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Tag, PageMeta, error) {
	return c.fetchPage[Tag](ctx, "tags", fetchOptions{updatedSince, cursor, perPage})
}

func (c *Client) FetchProducts(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Product, PageMeta, error) {
	return c.fetchPage[Product](ctx, "products", fetchOptions{updatedSince, cursor, perPage})
}

func (c *Client) FetchVariants(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Variant, PageMeta, error) {
	return c.fetchPage[Variant](ctx, "variants", fetchOptions{updatedSince, cursor, perPage})
}

func (c *Client) FetchVariantImages(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]VariantImage, PageMeta, error) {
	return c.fetchPage[VariantImage](ctx, "variant-images", fetchOptions{updatedSince, cursor, perPage})
}

func (c *Client) FetchInventory(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]Inventory, PageMeta, error) {
	return c.fetchPage[Inventory](ctx, "inventory", fetchOptions{updatedSince, cursor, perPage})
}
