package router

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/admin"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/catalog"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/checkout"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/integrations/ecshop"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/reviews"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/shipping"
)

// New builds the HTTP router for the public API and the admin panel.
func New(
	catalogService *catalog.Service,
	adminService *admin.Service,
	checkoutService *checkout.Service,
	shippingService *shipping.Service,
	reviewsService *reviews.Service,
	ecshopWebhook *ecshop.Service,
	complaintsClient *ecshop.ComplaintsClient,
	allowedOrigins []string,
) http.Handler {
	origins := allowedOrigins
	if len(origins) == 0 {
		origins = []string{"*"}
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: origins,
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		AllowedHeaders: []string{"Accept", "Content-Type", "Authorization"},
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

		r.Get("/shipping/addresses", listShippingAddresses(shippingService))
		r.Get("/reviews", listReviews(reviewsService))
		r.Post("/checkout/prepare", prepareCheckout(checkoutService))
		r.Post("/checkout/confirm", confirmCheckout(checkoutService))
		r.Post("/checkout/cancel", cancelCheckout(checkoutService))
		r.Get("/orders/{token}", getOrderByToken(checkoutService))
		r.Post("/webhooks/ecshop", ecshopWebhookHandler(ecshopWebhook))
		r.Post("/complaints", createComplaint(complaintsClient))

		r.Route("/admin", func(r chi.Router) {
			r.Use(requireAdmin)
			r.Get("/dashboard", adminDashboard(adminService))
			r.Get("/inventory", adminInventory(adminService))
			r.Get("/orders", adminOrders(adminService))
			r.Post("/orders/{id}/retry-sync", adminRetrySync(checkoutService))
			r.Get("/sync", adminSync(adminService))
		})
	})

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Recurso no encontrado")
	})

	return r
}

func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hasAdminGroup(r.Header.Get("X-Cognito-Groups")) {
			writeError(w, http.StatusForbidden, "forbidden", "Acceso denegado")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func hasAdminGroup(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	raw = strings.Trim(raw, "[]")
	for _, group := range strings.Split(raw, ",") {
		if strings.TrimSpace(group) == "admin" {
			return true
		}
	}
	return false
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

func listReviews(service *reviews.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "reviews_unavailable", "Reseñas no disponibles")
			return
		}

		reviewType := strings.TrimSpace(r.URL.Query().Get("type"))
		if reviewType == "" {
			reviewType = "store"
		}

		switch reviewType {
		case "store":
			summary, err := service.StoreReviews(r.Context())
			if err != nil {
				writeError(w, http.StatusBadGateway, "reviews_unavailable", "No se pudieron cargar las reseñas")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"data": summary})
		case "product":
			productID, err := strconv.ParseInt(r.URL.Query().Get("productId"), 10, 64)
			if err != nil || productID <= 0 {
				writeError(w, http.StatusBadRequest, "invalid_product", "Solicitud inválida")
				return
			}
			summary, err := service.ProductReviews(r.Context(), productID)
			if err != nil {
				writeError(w, http.StatusBadGateway, "reviews_unavailable", "No se pudieron cargar las reseñas")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"data": summary})
		default:
			writeError(w, http.StatusBadRequest, "invalid_type", "Tipo de reseña inválido")
		}
	}
}

func listShippingAddresses(service *shipping.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "shipping_unavailable", "Envíos no disponibles")
			return
		}

		countries, err := service.Addresses(r.Context())
		if err != nil {
			writeError(w, http.StatusBadGateway, "shipping_unavailable", "No se pudo cargar las zonas de envío")
			return
		}

		w.Header().Set("Cache-Control", "public, max-age=3600")
		writeJSON(w, http.StatusOK, map[string]any{"data": countries})
	}
}

func prepareCheckout(service *checkout.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "checkout_unavailable", "Checkout no disponible")
			return
		}

		var input checkout.PrepareInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_body", "Cuerpo inválido")
			return
		}

		preparation, err := service.Prepare(r.Context(), input)
		if err != nil {
			writeCheckoutError(w, err)
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{"data": preparation})
	}
}

func confirmCheckout(service *checkout.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "checkout_unavailable", "Checkout no disponible")
			return
		}

		var input checkout.ConfirmInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_body", "Cuerpo inválido")
			return
		}

		confirmation, err := service.Confirm(r.Context(), input)
		if err != nil {
			writeCheckoutError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"data": confirmation})
	}
}

func cancelCheckout(service *checkout.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "checkout_unavailable", "Checkout no disponible")
			return
		}

		var input struct {
			OrderToken string `json:"orderToken"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_body", "Cuerpo inválido")
			return
		}

		if err := service.Cancel(r.Context(), input.OrderToken); err != nil {
			writeCheckoutError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"data": map[string]string{"status": "cancelled"},
		})
	}
}

func createComplaint(client *ecshop.ComplaintsClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if client == nil {
			writeError(w, http.StatusServiceUnavailable, "complaints_unavailable", "Libro de reclamaciones no disponible")
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_body", "Cuerpo inválido")
			return
		}

		var input ecshop.ComplaintRequest
		if err := json.Unmarshal(body, &input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_body", "Cuerpo inválido")
			return
		}

		if fields := validateComplaint(&input); len(fields) > 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": map[string]any{
					"code":    "validation_error",
					"message": "Revisa los datos del reclamo.",
					"details": map[string]any{"fields": fields},
				},
			})
			return
		}

		result, err := client.Create(r.Context(), input)
		if err != nil {
			var upstream *ecshop.UpstreamError
			switch {
			case errors.Is(err, ecshop.ErrComplaintsNotConfigured):
				writeError(w, http.StatusServiceUnavailable, "complaints_unavailable", "Libro de reclamaciones no configurado")
			case errors.As(err, &upstream) && upstream.Status == http.StatusUnprocessableEntity:
				writeError(w, http.StatusBadRequest, "invalid_input", "Revisa los datos del reclamo")
			default:
				writeError(w, http.StatusBadGateway, "complaints_upstream_error", "No pudimos registrar el reclamo")
			}
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{
			"data": map[string]string{
				"uuid":      result.UUID,
				"source":    result.Source,
				"claimType": result.ClaimType,
			},
		})
	}
}

func validateComplaint(input *ecshop.ComplaintRequest) map[string]string {
	trim := func(value *string) {
		*value = strings.TrimSpace(*value)
	}
	for _, field := range []*string{
		&input.CustomerName,
		&input.CustomerFatherLastName,
		&input.CustomerMotherLastName,
		&input.CustomerIdentificationType,
		&input.CustomerIdentificationNumber,
		&input.CustomerAddress,
		&input.CustomerEmail,
		&input.CustomerPhone,
		&input.ReclaimedAmount,
		&input.ContractedGoodType,
		&input.Description,
		&input.ClaimType,
		&input.ClaimDetail,
		&input.ClaimOrden,
	} {
		trim(field)
	}

	fields := make(map[string]string)
	if input.CustomerName == "" {
		fields["customerName"] = "Ingresa el nombre."
	}
	if input.CustomerFatherLastName == "" {
		fields["customerFatherLastName"] = "Ingresa el apellido paterno."
	}
	if input.CustomerMotherLastName == "" {
		fields["customerMotherLastName"] = "Ingresa el apellido materno."
	}
	switch input.CustomerIdentificationType {
	case "dni", "ce", "passport":
	default:
		fields["customerIdentificationType"] = "Selecciona el tipo de documento."
	}
	if !validDocumentNumber(input.CustomerIdentificationNumber) {
		fields["customerIdentificationNumber"] = "Ingresa un número de documento válido."
	}
	if input.CustomerAddress == "" {
		fields["customerAddress"] = "Ingresa la dirección."
	}
	if _, err := mail.ParseAddress(input.CustomerEmail); err != nil {
		fields["customerEmail"] = "Ingresa un correo válido."
	}
	if input.CustomerPhone == "" {
		fields["customerPhone"] = "Ingresa el teléfono."
	}
	if input.ReclaimedAmount == "" {
		fields["reclaimedAmount"] = "Ingresa el monto reclamado."
	}
	switch input.ContractedGoodType {
	case "product", "service":
	default:
		fields["contractedGoodType"] = "Selecciona el tipo de bien."
	}
	if length(input.Description) < 10 || length(input.Description) > 1000 {
		fields["description"] = "La descripción debe tener entre 10 y 1000 caracteres."
	}
	switch input.ClaimType {
	case "claim", "complaint":
	default:
		fields["claimType"] = "Selecciona el tipo de reclamo."
	}
	if length(input.ClaimDetail) < 10 || length(input.ClaimDetail) > 1000 {
		fields["claimDetail"] = "El detalle debe tener entre 10 y 1000 caracteres."
	}
	if length(input.ClaimOrden) < 10 || length(input.ClaimOrden) > 1000 {
		fields["claimOrden"] = "La solicitud debe tener entre 10 y 1000 caracteres."
	}

	return fields
}

func validDocumentNumber(value string) bool {
	if len(value) != 8 && len(value) != 11 {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func length(value string) int {
	return len([]rune(value))
}

func ecshopWebhookHandler(service *ecshop.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "webhook_unavailable", "Webhook no disponible")
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_body", "Cuerpo inválido")
			return
		}

		err = service.Handle(
			r.Context(),
			body,
			r.Header.Get("X-Afrodita-Timestamp"),
			r.Header.Get("X-Afrodita-Signature"),
		)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		case errors.Is(err, ecshop.ErrNotConfigured):
			writeError(w, http.StatusServiceUnavailable, "webhook_unavailable", "Webhook no configurado")
		case errors.Is(err, ecshop.ErrInvalidSignature):
			writeError(w, http.StatusUnauthorized, "invalid_signature", "Firma inválida")
		case errors.Is(err, ecshop.ErrInvalidPayload):
			writeError(w, http.StatusBadRequest, "invalid_payload", "Payload inválido")
		case errors.Is(err, orders.ErrNotFound):
			writeError(w, http.StatusNotFound, "order_not_found", "Orden no encontrada")
		default:
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
		}
	}
}

func getOrderByToken(service *checkout.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "checkout_unavailable", "Checkout no disponible")
			return
		}

		order, err := service.GetOrder(r.Context(), chi.URLParam(r, "token"))
		if errors.Is(err, orders.ErrNotFound) {
			writeError(w, http.StatusNotFound, "order_not_found", "Orden no encontrada")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"data": order})
	}
}

func writeCheckoutError(w http.ResponseWriter, err error) {
	var stock *checkout.StockError
	if errors.As(err, &stock) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": map[string]any{
				"code":    "stock_insufficient",
				"message": stock.Error(),
				"details": map[string]any{"items": []string{stock.Error()}},
			},
		})
		return
	}

	switch {
	case errors.Is(err, checkout.ErrNoItems), errors.Is(err, checkout.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, checkout.ErrInvalidProvince):
		writeError(w, http.StatusUnprocessableEntity, "invalid_province", err.Error())
	case errors.Is(err, checkout.ErrPaymentFailed):
		writeError(w, http.StatusPaymentRequired, "payment_failed", "No se pudo procesar el pago")
	case errors.Is(err, checkout.ErrInvalidStatus):
		writeError(w, http.StatusConflict, "invalid_status", "La orden no permite esta acción")
	case errors.Is(err, orders.ErrNotFound):
		writeError(w, http.StatusNotFound, "order_not_found", "Orden no encontrada")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
	}
}

func adminDashboard(service *admin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "admin_unavailable", "Admin no disponible")
			return
		}

		dashboard, err := service.Dashboard(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": dashboard})
	}
}

func adminInventory(service *admin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "admin_unavailable", "Admin no disponible")
			return
		}

		rows, next, err := service.Inventory(r.Context(), parseLimit(r), r.URL.Query().Get("cursor"))
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}

		writePage(w, rows, next)
	}
}

func adminOrders(service *admin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "admin_unavailable", "Admin no disponible")
			return
		}

		rows, next, err := service.Orders(
			r.Context(),
			parseLimit(r),
			r.URL.Query().Get("cursor"),
			strings.TrimSpace(r.URL.Query().Get("status")),
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}

		writePage(w, rows, next)
	}
}

func adminRetrySync(service *checkout.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "admin_unavailable", "Admin no disponible")
			return
		}

		err := service.RetrySync(r.Context(), chi.URLParam(r, "id"))
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]string{"status": "synced"})
		case errors.Is(err, orders.ErrNotFound):
			writeError(w, http.StatusNotFound, "order_not_found", "Orden no encontrada")
		case errors.Is(err, checkout.ErrInvalidStatus):
			writeError(w, http.StatusConflict, "invalid_status", "La orden no permite reintentar el sync")
		default:
			writeError(w, http.StatusBadGateway, "sync_retry_failed", "No se pudo reintentar el sync")
		}
	}
}

func adminSync(service *admin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeError(w, http.StatusServiceUnavailable, "admin_unavailable", "Admin no disponible")
			return
		}

		report, err := service.Sync(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Error interno")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": report})
	}
}

func parseLimit(r *http.Request) int32 {
	limit := int32(50)
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = int32(parsed)
		}
	}
	return limit
}

func writePage(w http.ResponseWriter, data any, next string) {
	var nextCursor any
	if next != "" {
		nextCursor = next
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": data,
		"meta": map[string]any{
			"next_cursor": nextCursor,
			"has_more":    next != "",
		},
	})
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
