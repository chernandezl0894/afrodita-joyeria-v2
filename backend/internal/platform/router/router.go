package router

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/catalog"
)

// New builds the HTTP router for the public API.
func New(catalogService *catalog.Service) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{http.MethodGet, http.MethodOptions},
		AllowedHeaders: []string{"Accept", "Content-Type"},
		MaxAge:         300,
	}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/v1", func(r chi.Router) {
		r.Get("/products", listProducts(catalogService))
		r.Get("/products/{slug}", getProduct(catalogService))
		r.Get("/sitemap/products", listSitemapProducts(catalogService))
		r.Get("/categories", listCategories(catalogService))
		r.Get("/brands", listBrands(catalogService))
	})

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Recurso no encontrado")
	})

	return r
}

func listProducts(service *catalog.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "catalog_unavailable", "Catálogo no disponible")
			return
		}

		limit := int32(24)
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil {
				limit = int32(parsed)
			}
		}

		listing := catalog.Listing{Kind: catalog.ListingPublished}
		if value := r.URL.Query().Get("category"); value != "" {
			listing = catalog.Listing{Kind: catalog.ListingCategory, ID: value}
		}
		if value := r.URL.Query().Get("subcategory"); value != "" {
			listing = catalog.Listing{Kind: catalog.ListingSubcategory, ID: value}
		}
		if value := r.URL.Query().Get("brand"); value != "" {
			listing = catalog.Listing{Kind: catalog.ListingBrand, ID: value}
		}

		products, next, err := service.List(r.Context(), listing, limit, r.URL.Query().Get("cursor"))
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}

		var nextCursor any
		if next != "" {
			nextCursor = next
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"data": products,
			"meta": map[string]any{
				"next_cursor": nextCursor,
				"has_more":    next != "",
			},
		})
	}
}

func getProduct(service *catalog.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "catalog_unavailable", "Catálogo no disponible")
			return
		}

		product, err := service.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
		if errors.Is(err, catalog.ErrNotFound) {
			writeError(w, http.StatusNotFound, "product_not_found", "Producto no encontrado") //nolint:misspell
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"data": product})
	}
}

func listCategories(service *catalog.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "catalog_unavailable", "Catálogo no disponible")
			return
		}

		categories, err := service.Categories(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": categories})
	}
}

func listSitemapProducts(service *catalog.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "catalog_unavailable", "Catálogo no disponible")
			return
		}

		products, err := service.SitemapProducts(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": products})
	}
}

func listBrands(service *catalog.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "catalog_unavailable", "Catálogo no disponible")
			return
		}

		brands, err := service.Brands(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": brands})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
