package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
	"golang.org/x/crypto/bcrypt"
)

type AdminHandler struct {
	Store *store.Store
}

type AdminUserDTO struct {
	ID        uuid.UUID `json:"id"`
	Email     *string   `json:"email,omitempty"`
	Phone     *string   `json:"phone,omitempty"`
	Role      *string   `json:"role,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *AdminHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}
	limit := int32(50)
	offset := int32(0)
	if s := r.URL.Query().Get("limit"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			limit = int32(i)
		}
	}
	if s := r.URL.Query().Get("offset"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			offset = int32(i)
		}
	}
	orders, err := h.Store.ListOrdersAdmin(r.Context(), statusPtr, limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"orders": orders})
}

// GetOrder returns a single order with its items for admin usage.
func (h *AdminHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	order, err := h.Store.GetOrderByID(r.Context(), orderID)
	if err != nil || order == nil {
		Err(w, http.StatusNotFound, "order not found")
		return
	}
	items, _ := h.Store.ListOrderItems(r.Context(), order.ID)

	// Enrich items with product / image info and engraving / gift info for admin UI.
	type itemDTO struct {
		ID                  uuid.UUID  `json:"id"`
		ProductVariantID    uuid.UUID  `json:"product_variant_id"`
		Quantity            int32      `json:"quantity"`
		UnitPriceCents      int32      `json:"unit_price_cents"`
		Metadata            []byte     `json:"metadata"`
		ProductName         *string    `json:"product_name,omitempty"`
		ProductMainImageURL *string    `json:"product_main_image_url,omitempty"`
		EngravingText       *string    `json:"engraving_text,omitempty"`
		EngravingStatus     *string    `json:"engraving_status,omitempty"`
		GiftWrapSelected    *bool      `json:"gift_wrap_selected,omitempty"`
		GiftOptionID        *uuid.UUID `json:"gift_option_id,omitempty"`
	}
	enriched := make([]itemDTO, 0, len(items))
	for _, it := range items {
		dto := itemDTO{
			ID:               it.ID,
			ProductVariantID: it.ProductVariantID,
			Quantity:         it.Quantity,
			UnitPriceCents:   it.UnitPriceCents,
			Metadata:         it.Metadata,
			GiftOptionID:     it.GiftOptionID,
		}
		// If there is an engraving_id, load the engraving request so we can show text + status.
		if it.EngravingID != nil {
			if eng, err := h.Store.GetEngravingRequestByID(r.Context(), *it.EngravingID); err == nil && eng != nil {
				dto.EngravingText = &eng.Text
				dto.EngravingStatus = &eng.Status
			}
		}
		// Also derive gift wrap flag from metadata if present.
		if len(it.Metadata) > 0 {
			var meta map[string]any
			if err := json.Unmarshal(it.Metadata, &meta); err == nil {
				if v, ok := meta["gift_wrap_selected"]; ok {
					if b, ok2 := v.(bool); ok2 {
						dto.GiftWrapSelected = &b
					}
				}
				if v, ok := meta["engraving_text"]; ok && dto.EngravingText == nil {
					if s, ok2 := v.(string); ok2 && s != "" {
						dto.EngravingText = &s
					}
				}
			}
		}
		variant, err := h.Store.GetProductVariantByID(r.Context(), it.ProductVariantID)
		if err == nil && variant != nil {
			if p, err := h.Store.GetProductByID(r.Context(), variant.ProductID); err == nil && p != nil {
				dto.ProductName = &p.Name
				if imgs, err := h.Store.ListProductImages(r.Context(), p.ID); err == nil && len(imgs) > 0 {
					dto.ProductMainImageURL = &imgs[0].URL
				}
			}
		}
		enriched = append(enriched, dto)
	}

	JSON(w, http.StatusOK, map[string]interface{}{"order": order, "items": enriched})
}

func (h *AdminHandler) ValidateOrder(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	order, err := h.Store.UpdateOrderStatus(r.Context(), orderID, "processing")
	if err != nil || order == nil {
		Err(w, http.StatusNotFound, "order not found")
		return
	}
	_ = h.Store.CreateOrderEvent(r.Context(), orderID, "validation", &actorID, nil)
	// Optional legacy path: keep ValidateOrder for backwards‑compat; notifications
	// will be handled by UpdateOrderStatus below for new flows.
	JSON(w, http.StatusOK, map[string]interface{}{"order": order})
}

// UpdateOrderStatus allows admins to move an order through its lifecycle
// (pending_payment -> processing -> shipped -> delivered / cancelled).
func (h *AdminHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Status == "" {
		Err(w, http.StatusBadRequest, "status required")
		return
	}
	switch req.Status {
	case "pending_payment", "processing", "shipped", "delivered", "cancelled":
	default:
		Err(w, http.StatusBadRequest, "invalid status")
		return
	}

	order, err := h.Store.UpdateOrderStatus(r.Context(), orderID, req.Status)
	if err != nil || order == nil {
		Err(w, http.StatusNotFound, "order not found")
		return
	}

	_ = h.Store.CreateOrderEvent(r.Context(), orderID, "status_"+req.Status, &actorID, nil)
	go func(o *db.Order, st string) {
		bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		h.sendOrderStatusNotification(bgCtx, o, st)
	}(order, req.Status)
	JSON(w, http.StatusOK, map[string]interface{}{"order": order})
}

// sendOrderStatusNotification looks up active notification_subscriptions for the user
// and sends a French push notification via Expo for each device.
func (h *AdminHandler) sendOrderStatusNotification(ctx context.Context, order *db.Order, status string) {
	if order == nil {
		return
	}
	userID := order.UserID
	subs, err := h.Store.ListActiveSubscriptionsByUserID(ctx, userID)
	if err != nil {
		log.Printf("[push] list subs failed user_id=%s err=%v", userID.String(), err)
		return
	}
	if len(subs) == 0 {
		// Fallback to legacy users.expo_push_token if available
		if u, err := h.Store.GetUserByID(ctx, userID); err == nil && u != nil && u.ExpoPushToken != nil && *u.ExpoPushToken != "" {
			subs = append(subs, db.NotificationSubscription{PushToken: *u.ExpoPushToken})
		} else {
			log.Printf("[push] no subscriptions user_id=%s", userID.String())
			return
		}
	}

	title := ""
	body := ""
	switch status {
	case "processing":
		title = "Commande confirmée"
		body = "Votre commande a été confirmée et est en cours de préparation."
	case "shipped":
		title = "Commande expédiée"
		body = "Votre commande est en route. Elle sera bientôt livrée."
	case "delivered":
		title = "Commande livrée"
		body = "Votre commande a été livrée. Merci pour votre achat."
	case "cancelled":
		title = "Commande annulée"
		body = "Votre commande a été annulée. Si vous avez des questions, contactez-nous."
	default:
		title = "Mise à jour de commande"
		body = "Le statut de votre commande a été mis à jour."
	}

	for _, sub := range subs {
		if sub.PushToken == "" {
			continue
		}

		// Create notification record as "pending"
		n := &db.Notification{
			UserID:          &userID,
			SubscriptionID:  &sub.ID,
			PushToken:       sub.PushToken,
			Title:           title,
			Message:         body,
			Type:            "order_update",
			DataPayloadJson: []byte(`{"order_id":"` + order.ID.String() + `","order_number":"` + order.OrderNumber + `","status":"` + status + `"}`),
			Status:          "pending",
		}
		created, err := h.Store.CreateNotificationRecord(ctx, n)
		if err != nil {
			continue
		}

		payload := map[string]any{
			"to":    sub.PushToken,
			"title": title,
			"body":  body,
			"data": map[string]any{
				"order_id":     order.ID.String(),
				"order_number": order.OrderNumber,
				"status":       status,
			},
		}
		buf, err := json.Marshal(payload)
		if err != nil {
			_ = h.Store.MarkNotificationFailed(ctx, created.ID, "marshal payload failed")
			continue
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://exp.host/--/api/v2/push/send", bytes.NewReader(buf))
		if err != nil {
			_ = h.Store.MarkNotificationFailed(ctx, created.ID, "build request failed")
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			_ = h.Store.MarkNotificationFailed(ctx, created.ID, err.Error())
			log.Printf("[push] send failed token=%s err=%v", sub.PushToken, err)
			continue
		}
		defer resp.Body.Close()

		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			_ = h.Store.MarkNotificationFailed(ctx, created.ID, "expo push http "+resp.Status+" body "+string(b))
			log.Printf("[push] expo http error status=%s body=%s", resp.Status, string(b))
			continue
		}

		// Expo returns 200 even when token is invalid; inspect body
		var expoResp struct {
			Data []struct {
				Status  string `json:"status"`
				ID      string `json:"id"`
				Message string `json:"message"`
				Details any    `json:"details"`
			} `json:"data"`
			Errors any `json:"errors"`
		}
		if err := json.Unmarshal(b, &expoResp); err != nil {
			_ = h.Store.MarkNotificationFailed(ctx, created.ID, "expo response unmarshal failed: "+err.Error())
			log.Printf("[push] expo unmarshal failed body=%s err=%v", string(b), err)
			continue
		}
		if len(expoResp.Data) > 0 && expoResp.Data[0].Status == "ok" {
			_ = h.Store.MarkNotificationSent(ctx, created.ID)
			log.Printf("[push] sent ok token=%s id=%s", sub.PushToken, expoResp.Data[0].ID)
		} else {
			msg := "expo rejected"
			if len(expoResp.Data) > 0 && expoResp.Data[0].Message != "" {
				msg = expoResp.Data[0].Message
			}
			_ = h.Store.MarkNotificationFailed(ctx, created.ID, msg)
			log.Printf("[push] expo rejected token=%s body=%s", sub.PushToken, string(b))
		}
	}
}

func (h *AdminHandler) UploadTicket(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		TicketURL string `json:"ticket_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TicketURL == "" {
		Err(w, http.StatusBadRequest, "ticket_url required")
		return
	}
	meta := []byte(`{"ticket_url":"` + req.TicketURL + `"}`)
	order, err := h.Store.UpdateOrderDeliveryMetadata(r.Context(), orderID, meta)
	if err != nil || order == nil {
		Err(w, http.StatusNotFound, "order not found")
		return
	}
	_ = h.Store.CreateOrderEvent(r.Context(), orderID, "ticket_uploaded", &actorID, nil)
	JSON(w, http.StatusOK, map[string]interface{}{"order": order})
}

func (h *AdminHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var p db.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if p.Name == "" || p.Slug == "" || p.BasePriceCents <= 0 {
		Err(w, http.StatusBadRequest, "name, slug, base_price_cents required")
		return
	}
	if p.Currency == "" {
		p.Currency = "MRU"
	}
	created, err := h.Store.CreateProduct(r.Context(), &p)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"product": created})
}

// ListIngredients returns all ingredients for admin (e.g. product form dropdown).
func (h *AdminHandler) ListIngredients(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListIngredients(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"ingredients": list})
}

// CreateIngredient creates an ingredient (name, image_url, color_hex, description).
func (h *AdminHandler) CreateIngredient(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string  `json:"name"`
		ImageURL    *string `json:"image_url"`
		ColorHex    *string `json:"color_hex"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		Err(w, http.StatusBadRequest, "name required")
		return
	}
	ing, err := h.Store.CreateIngredient(r.Context(), req.Name, req.ImageURL, req.ColorHex, req.Description)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"ingredient": ing})
}

// ListBanners lists all banners for the admin dashboard.
func (h *AdminHandler) ListBanners(w http.ResponseWriter, r *http.Request) {
	limit := int32(50)
	offset := int32(0)
	if s := r.URL.Query().Get("limit"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil && i > 0 {
			limit = int32(i)
		}
	}
	if s := r.URL.Query().Get("offset"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil && i >= 0 {
			offset = int32(i)
		}
	}
	list, err := h.Store.ListBannersAdmin(r.Context(), limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"banners": list})
}

// CreateBanner creates a new banner (image + optional title/link/position/active).
func (h *AdminHandler) CreateBanner(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title    *string `json:"title"`
		ImageURL string  `json:"image_url"`
		LinkURL  *string `json:"link_url"`
		Position *int32  `json:"position"`
		Active   *bool   `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ImageURL == "" {
		Err(w, http.StatusBadRequest, "image_url required")
		return
	}
	pos := int32(0)
	if req.Position != nil {
		pos = *req.Position
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	b, err := h.Store.CreateBanner(r.Context(), req.Title, req.ImageURL, req.LinkURL, pos, active)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"banner": b})
}

// UpdateBanner updates an existing banner by ID.
func (h *AdminHandler) UpdateBanner(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Title    *string `json:"title"`
		ImageURL *string `json:"image_url"`
		LinkURL  *string `json:"link_url"`
		Position *int32  `json:"position"`
		Active   *bool   `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	b, err := h.Store.UpdateBanner(r.Context(), id, req.Title, req.ImageURL, req.LinkURL, req.Position, req.Active)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"banner": b})
}

// ListGiftBanners lists all gift banners for the admin dashboard.
func (h *AdminHandler) ListGiftBanners(w http.ResponseWriter, r *http.Request) {
	limit := int32(50)
	offset := int32(0)
	if s := r.URL.Query().Get("limit"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil && i > 0 {
			limit = int32(i)
		}
	}
	if s := r.URL.Query().Get("offset"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil && i >= 0 {
			offset = int32(i)
		}
	}
	list, err := h.Store.ListGiftBannersAdmin(r.Context(), limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"gift_banners": list})
}

// CreateGiftBanner creates a new gift banner.
func (h *AdminHandler) CreateGiftBanner(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title        *string `json:"title"`
		Subtitle     *string `json:"subtitle"`
		ImageURL     string  `json:"image_url"`
		Gender       *string `json:"gender"`
		ProductTypeID *string `json:"product_type_id"`
		Position     *int32  `json:"position"`
		Active       *bool   `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ImageURL == "" {
		Err(w, http.StatusBadRequest, "image_url required")
		return
	}
	pos := int32(0)
	if req.Position != nil {
		pos = *req.Position
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	var productTypeID *uuid.UUID
	if req.ProductTypeID != nil && *req.ProductTypeID != "" {
		if id, err := uuid.Parse(*req.ProductTypeID); err == nil {
			productTypeID = &id
		}
	}
	b, err := h.Store.CreateGiftBanner(r.Context(), req.Title, req.Subtitle, req.ImageURL, req.Gender, productTypeID, pos, active)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"gift_banner": b})
}

// UpdateGiftBanner updates an existing gift banner.
func (h *AdminHandler) UpdateGiftBanner(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Title        *string `json:"title"`
		Subtitle     *string `json:"subtitle"`
		ImageURL     *string `json:"image_url"`
		Gender       *string `json:"gender"`
		ProductTypeID *string `json:"product_type_id"`
		Position     *int32  `json:"position"`
		Active       *bool   `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	var ptID *uuid.UUID
	if req.ProductTypeID != nil && *req.ProductTypeID != "" {
		if parsed, err := uuid.Parse(*req.ProductTypeID); err == nil {
			ptID = &parsed
		}
	}
	b, err := h.Store.UpdateGiftBanner(r.Context(), id, req.Title, req.Subtitle, req.ImageURL, req.Gender, ptID, req.Position, req.Active)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"gift_banner": b})
}

// ListProductsAdmin returns all non-deleted products for admin.
func (h *AdminHandler) ListProductsAdmin(w http.ResponseWriter, r *http.Request) {
	limit := int32(50)
	offset := int32(0)
	if s := r.URL.Query().Get("limit"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			limit = int32(i)
		}
	}
	if s := r.URL.Query().Get("offset"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			offset = int32(i)
		}
	}
	products, err := h.Store.ListAllProductsAdmin(r.Context(), limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"products": products})
}

// ProductImageInput for create/update
type ProductImageInput struct {
	URL      string `json:"url"`
	Position int    `json:"position"`
	Type     string `json:"type"`
}

// ProductVariantInput for create/update
type ProductVariantInput struct {
	Name         string  `json:"name"`
	PriceCents   int32   `json:"price_cents"`
	SKU          *string `json:"sku"`
	AvailableQty *int32  `json:"available_qty"`
}

// ProductIngredientInput for create/update
type ProductIngredientInput struct {
	IngredientID string   `json:"ingredient_id"`
	Percent      *float64 `json:"percent"`
	Note         *string  `json:"note"`
}

// CreateProductFullRequest for full product create (product + images + variants + ingredients)
type CreateProductFullRequest struct {
	Product     db.Product               `json:"product"`
	Images      []ProductImageInput      `json:"images"`
	Variants    []ProductVariantInput    `json:"variants"`
	Ingredients []ProductIngredientInput `json:"ingredients"`
}

// GetProductAdmin returns a single product by ID with images, variants, and ingredients.
func (h *AdminHandler) GetProductAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	p, err := h.Store.GetProductByID(r.Context(), id)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if p == nil {
		Err(w, http.StatusNotFound, "product not found")
		return
	}
	images, _ := h.Store.ListProductImages(r.Context(), id)
	variants, _ := h.Store.ListProductVariantsByProductID(r.Context(), id)
	ingredientsWithDetails, _ := h.Store.ListProductIngredientsWithDetails(r.Context(), id)
	ingredientsResponse := make([]map[string]interface{}, 0, len(ingredientsWithDetails))
	for _, r := range ingredientsWithDetails {
		ingredientsResponse = append(ingredientsResponse, map[string]interface{}{
			"ingredient_id":   r.IngredientID,
			"ingredient_name": r.IngredientName,
			"image_url":       r.ImageURL,
			"color_hex":       r.ColorHex,
			"percent":         r.Percent,
			"note":            r.Note,
		})
	}
	JSON(w, http.StatusOK, map[string]interface{}{
		"product":     p,
		"images":      images,
		"variants":    variants,
		"ingredients": ingredientsResponse,
	})
}

// CreateProductFull creates product with images, variants, and ingredients.
func (h *AdminHandler) CreateProductFull(w http.ResponseWriter, r *http.Request) {
	var req CreateProductFullRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	p := &req.Product
	if p.Name == "" || p.Slug == "" || p.BasePriceCents <= 0 {
		Err(w, http.StatusBadRequest, "product.name, product.slug, product.base_price_cents required")
		return
	}
	if p.Currency == "" {
		p.Currency = "MRU"
	}
	created, err := h.Store.CreateProduct(r.Context(), p)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i, img := range req.Images {
		pos := int32(i)
		if img.Position > 0 {
			pos = int32(img.Position)
		}
		typ := "gallery"
		if img.Type != "" {
			typ = img.Type
		}
		_, _ = h.Store.AddProductImage(r.Context(), created.ID, img.URL, pos, typ)
	}
	for _, v := range req.Variants {
		_, _ = h.Store.CreateProductVariant(r.Context(), created.ID, v.Name, v.PriceCents, v.SKU, v.AvailableQty)
	}
	for _, ing := range req.Ingredients {
		ingID, err := uuid.Parse(ing.IngredientID)
		if err != nil {
			continue
		}
		_ = h.Store.SetProductIngredient(r.Context(), created.ID, ingID, ing.Percent, ing.Note)
	}
	JSON(w, http.StatusOK, map[string]interface{}{"product": created, "id": created.ID})
}

// UpdateProductFull updates product and replaces images, variants, ingredients.
func (h *AdminHandler) UpdateProductFull(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req CreateProductFullRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	p, err := h.Store.GetProductByID(r.Context(), id)
	if err != nil || p == nil {
		Err(w, http.StatusNotFound, "product not found")
		return
	}
	req.Product.ID = id
	updated, err := h.Store.UpdateProductAdmin(r.Context(), &req.Product)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if updated == nil {
		Err(w, http.StatusNotFound, "product not found")
		return
	}
	_ = h.Store.DeleteProductImagesByProductID(r.Context(), id)
	for i, img := range req.Images {
		pos := int32(i)
		if img.Position > 0 {
			pos = int32(img.Position)
		}
		typ := "gallery"
		if img.Type != "" {
			typ = img.Type
		}
		_, _ = h.Store.AddProductImage(r.Context(), id, img.URL, pos, typ)
	}
	_ = h.Store.DeleteProductVariantsByProductID(r.Context(), id)
	for _, v := range req.Variants {
		_, _ = h.Store.CreateProductVariant(r.Context(), id, v.Name, v.PriceCents, v.SKU, v.AvailableQty)
	}
	_ = h.Store.DeleteProductIngredientsByProductID(r.Context(), id)
	for _, ing := range req.Ingredients {
		ingID, err := uuid.Parse(ing.IngredientID)
		if err != nil {
			continue
		}
		_ = h.Store.SetProductIngredient(r.Context(), id, ingID, ing.Percent, ing.Note)
	}
	JSON(w, http.StatusOK, map[string]interface{}{"product": updated})
}

// UpdateProductAdmin updates product fields for admin.
func (h *AdminHandler) UpdateProductAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body db.Product
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	body.ID = id
	updated, err := h.Store.UpdateProductAdmin(r.Context(), &body)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if updated == nil {
		Err(w, http.StatusNotFound, "product not found")
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"product": updated})
}

// DeleteProductAdmin soft-deletes a product.
func (h *AdminHandler) DeleteProductAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.SoftDeleteProduct(r.Context(), id); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AdminHandler) CreateDiscount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code          string `json:"code"`
		Type          string `json:"type"`
		Value         int32  `json:"value"`
		MinOrderCents *int32 `json:"min_order_cents"`
		MaxUses       *int32 `json:"max_uses"`
		ValidFrom     string `json:"valid_from"`
		ValidTo       string `json:"valid_to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.Code == "" || req.Type == "" || req.Value <= 0 || req.ValidFrom == "" || req.ValidTo == "" {
		Err(w, http.StatusBadRequest, "code, type, value, valid_from, valid_to required")
		return
	}
	validFrom, err := time.Parse(time.RFC3339, req.ValidFrom)
	if err != nil {
		Err(w, http.StatusBadRequest, "valid_from must be RFC3339")
		return
	}
	validTo, err := time.Parse(time.RFC3339, req.ValidTo)
	if err != nil {
		Err(w, http.StatusBadRequest, "valid_to must be RFC3339")
		return
	}
	dc := &db.DiscountCode{
		Code:          req.Code,
		Type:          req.Type,
		Value:         req.Value,
		MinOrderCents: req.MinOrderCents,
		MaxUses:       req.MaxUses,
		ValidFrom:     validFrom,
		ValidTo:       validTo,
	}
	created, err := h.Store.CreateDiscountCode(r.Context(), dc)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"discount": created})
}

// ListDiscounts returns discount codes for admin.
func (h *AdminHandler) ListDiscounts(w http.ResponseWriter, r *http.Request) {
	limit := int32(50)
	offset := int32(0)
	if s := r.URL.Query().Get("limit"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			limit = int32(i)
		}
	}
	if s := r.URL.Query().Get("offset"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			offset = int32(i)
		}
	}
	list, err := h.Store.ListDiscountCodes(r.Context(), limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"discounts": list})
}

// Product types (categories)

func (h *AdminHandler) ListProductTypes(w http.ResponseWriter, r *http.Request) {
	types, err := h.Store.ListProductTypes(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"product_types": types})
}

func (h *AdminHandler) CreateProductType(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name           string  `json:"name"`
		NameEn         *string `json:"name_en"`
		NameFr         *string `json:"name_fr"`
		NameAr         *string `json:"name_ar"`
		Label          *string `json:"label"`
		LabelEn        *string `json:"label_en"`
		LabelFr        *string `json:"label_fr"`
		LabelAr        *string `json:"label_ar"`
		BannerImageURL *string `json:"banner_image_url"`
		ImageURL       *string `json:"image_url"`
		Description    *string `json:"description"`
		DescriptionEn  *string `json:"description_en"`
		DescriptionFr  *string `json:"description_fr"`
		DescriptionAr  *string `json:"description_ar"`
		Gender         *string `json:"gender"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		Err(w, http.StatusBadRequest, "name required")
		return
	}
	t, err := h.Store.CreateProductType(r.Context(), &db.ProductType{
		Name:           req.Name,
		NameEn:         req.NameEn,
		NameFr:         req.NameFr,
		NameAr:         req.NameAr,
		Label:          req.Label,
		LabelEn:        req.LabelEn,
		LabelFr:        req.LabelFr,
		LabelAr:        req.LabelAr,
		BannerImageURL: req.BannerImageURL,
		ImageURL:       req.ImageURL,
		Description:    req.Description,
		DescriptionEn:  req.DescriptionEn,
		DescriptionFr:  req.DescriptionFr,
		DescriptionAr:  req.DescriptionAr,
		Gender:         req.Gender,
	})
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"product_type": t})
}

func (h *AdminHandler) UpdateProductType(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Name           *string `json:"name"`
		NameEn         *string `json:"name_en"`
		NameFr         *string `json:"name_fr"`
		NameAr         *string `json:"name_ar"`
		Label          *string `json:"label"`
		LabelEn        *string `json:"label_en"`
		LabelFr        *string `json:"label_fr"`
		LabelAr        *string `json:"label_ar"`
		BannerImageURL *string `json:"banner_image_url"`
		ImageURL       *string `json:"image_url"`
		Description    *string `json:"description"`
		DescriptionEn  *string `json:"description_en"`
		DescriptionFr  *string `json:"description_fr"`
		DescriptionAr  *string `json:"description_ar"`
		Gender         *string `json:"gender"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	existing, _ := h.Store.GetProductTypeByID(r.Context(), id)
	if existing == nil {
		Err(w, http.StatusNotFound, "product type not found")
		return
	}
	p := &db.ProductType{ID: id, Name: existing.Name}
	if req.Name != nil && *req.Name != "" {
		p.Name = *req.Name
	}
	p.NameEn = req.NameEn
	p.NameFr = req.NameFr
	p.NameAr = req.NameAr
	p.Label = req.Label
	p.LabelEn = req.LabelEn
	p.LabelFr = req.LabelFr
	p.LabelAr = req.LabelAr
	p.BannerImageURL = req.BannerImageURL
	p.ImageURL = req.ImageURL
	p.Description = req.Description
	p.DescriptionEn = req.DescriptionEn
	p.DescriptionFr = req.DescriptionFr
	p.DescriptionAr = req.DescriptionAr
	p.Gender = req.Gender
	t, err := h.Store.UpdateProductType(r.Context(), p)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if t == nil {
		Err(w, http.StatusNotFound, "product type not found")
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"product_type": t})
}

func (h *AdminHandler) DeleteProductType(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.DeleteProductType(r.Context(), id); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Our Story sections

func (h *AdminHandler) ListOurStorySections(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListOurStorySections(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"sections": list})
}

func (h *AdminHandler) CreateOurStorySection(w http.ResponseWriter, r *http.Request) {
	var s db.OurStorySection
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if s.Order == 0 {
		s.Order = 1
	}
	out, err := h.Store.CreateOurStorySection(r.Context(), &s)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, map[string]interface{}{"section": out})
}

func (h *AdminHandler) UpdateOurStorySection(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var s db.OurStorySection
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	s.ID = id
	out, err := h.Store.UpdateOurStorySection(r.Context(), &s)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if out == nil {
		Err(w, http.StatusNotFound, "section not found")
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"section": out})
}

func (h *AdminHandler) DeleteOurStorySection(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.DeleteOurStorySection(r.Context(), id); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Home sections

func (h *AdminHandler) ListHomeSections(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListHomeSections(r.Context(), true)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	// include linked product ids
	type sectionOut struct {
		db.HomeSection
		ProductIDs []string                 `json:"product_ids"`
		Products   []db.HomeSectionProductCard `json:"products"`
	}
	out := make([]sectionOut, 0, len(list))
	for _, s := range list {
		links, err := h.Store.ListHomeSectionProducts(r.Context(), s.ID)
		if err != nil {
			Err(w, http.StatusInternalServerError, err.Error())
			return
		}
		ids := make([]string, 0, len(links))
		for _, l := range links {
			ids = append(ids, l.ProductID.String())
		}
		cards, err := h.Store.ListHomeSectionProductCards(r.Context(), s.ID)
		if err != nil {
			Err(w, http.StatusInternalServerError, err.Error())
			return
		}
		out = append(out, sectionOut{HomeSection: s, ProductIDs: ids, Products: cards})
	}
	JSON(w, http.StatusOK, map[string]interface{}{"sections": out})
}

func (h *AdminHandler) CreateHomeSection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TitleEn        *string `json:"title_en"`
		TitleFr        *string `json:"title_fr"`
		TitleAr        *string `json:"title_ar"`
		DescriptionEn  *string `json:"description_en"`
		DescriptionFr  *string `json:"description_fr"`
		DescriptionAr  *string `json:"description_ar"`
		BannerImageURL *string `json:"banner_image_url"`
		Order          *int32  `json:"order"`
		IsActive       *bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	order := int32(1)
	if req.Order != nil && *req.Order > 0 {
		order = *req.Order
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	out, err := h.Store.CreateHomeSection(r.Context(), &db.HomeSection{
		TitleEn:        req.TitleEn,
		TitleFr:        req.TitleFr,
		TitleAr:        req.TitleAr,
		DescriptionEn:  req.DescriptionEn,
		DescriptionFr:  req.DescriptionFr,
		DescriptionAr:  req.DescriptionAr,
		BannerImageURL: req.BannerImageURL,
		Order:          order,
		IsActive:       active,
	})
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, map[string]interface{}{"section": out})
}

func (h *AdminHandler) UpdateHomeSection(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		TitleEn        *string `json:"title_en"`
		TitleFr        *string `json:"title_fr"`
		TitleAr        *string `json:"title_ar"`
		DescriptionEn  *string `json:"description_en"`
		DescriptionFr  *string `json:"description_fr"`
		DescriptionAr  *string `json:"description_ar"`
		BannerImageURL *string `json:"banner_image_url"`
		Order          *int32  `json:"order"`
		IsActive       *bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	existing, err := h.Store.GetHomeSectionByID(r.Context(), id)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		Err(w, http.StatusNotFound, "section not found")
		return
	}
	final := *existing
	if req.TitleEn != nil {
		final.TitleEn = req.TitleEn
	}
	if req.TitleFr != nil {
		final.TitleFr = req.TitleFr
	}
	if req.TitleAr != nil {
		final.TitleAr = req.TitleAr
	}
	if req.DescriptionEn != nil {
		final.DescriptionEn = req.DescriptionEn
	}
	if req.DescriptionFr != nil {
		final.DescriptionFr = req.DescriptionFr
	}
	if req.DescriptionAr != nil {
		final.DescriptionAr = req.DescriptionAr
	}
	if req.BannerImageURL != nil {
		final.BannerImageURL = req.BannerImageURL
	}
	if req.Order != nil && *req.Order > 0 {
		final.Order = *req.Order
	}
	if req.IsActive != nil {
		final.IsActive = *req.IsActive
	}

	out, err := h.Store.UpdateHomeSection(r.Context(), &final)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if out == nil {
		Err(w, http.StatusNotFound, "section not found")
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"section": out})
}

func (h *AdminHandler) DeleteHomeSection(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.DeleteHomeSection(r.Context(), id); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AdminHandler) SetHomeSectionProducts(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	sectionID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		ProductIDs []string `json:"product_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	productIDs := make([]uuid.UUID, 0, len(req.ProductIDs))
	for _, s := range req.ProductIDs {
		id, err := uuid.Parse(s)
		if err != nil {
			Err(w, http.StatusBadRequest, "invalid product id")
			return
		}
		productIDs = append(productIDs, id)
	}
	if err := h.Store.SetHomeSectionProducts(r.Context(), sectionID, productIDs); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ListUsers returns users with their roles for admin role management.
func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit := int32(50)
	offset := int32(0)
	if s := r.URL.Query().Get("limit"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			limit = int32(i)
		}
	}
	if s := r.URL.Query().Get("offset"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			offset = int32(i)
		}
	}
	users, err := h.Store.ListUsers(r.Context(), limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	dtos := make([]AdminUserDTO, 0, len(users))
	for _, u := range users {
		var roleName *string
		if u.RoleID != nil {
			if role, _ := h.Store.GetRoleByID(r.Context(), *u.RoleID); role != nil {
				roleName = &role.Name
			}
		}
		dtos = append(dtos, AdminUserDTO{
			ID:        u.ID,
			Email:     u.Email,
			Phone:     u.Phone,
			Role:      roleName,
			CreatedAt: u.CreatedAt,
		})
	}
	JSON(w, http.StatusOK, map[string]interface{}{"users": dtos})
}

// UpdateUserRole sets a user's role by role name (customer, admin, fulfillment, support).
func (h *AdminHandler) UpdateUserRole(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	userID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Role == "" {
		Err(w, http.StatusBadRequest, "role required")
		return
	}
	role, err := h.Store.GetRoleByName(r.Context(), req.Role)
	if err != nil || role == nil {
		Err(w, http.StatusBadRequest, "invalid role")
		return
	}
	if err := h.Store.UpdateUserRole(r.Context(), userID, role.ID); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// UpdateUserPassword updates a user's password hash from the admin panel.
func (h *AdminHandler) UpdateUserPassword(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	userID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Password == "" {
		Err(w, http.StatusBadRequest, "password required")
		return
	}
	if len(req.Password) < 8 {
		Err(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		Err(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	if err := h.Store.UpdateUserPassword(r.Context(), userID, string(hash)); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

