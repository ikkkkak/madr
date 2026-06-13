package v1

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
)

type ContentHandler struct {
	Store *store.Store
}

func pickLang(lang string) string {
	switch lang {
	case "en", "fr", "ar":
		return lang
	default:
		return "fr"
	}
}

// Public: GET /v1/public/pages/{slug}?lang=fr
func (h *ContentHandler) GetPagePublic(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		Err(w, http.StatusBadRequest, "slug required")
		return
	}
	lang := pickLang(r.URL.Query().Get("lang"))
	p, err := h.Store.GetContentPageBySlug(r.Context(), slug)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if p == nil {
		Err(w, http.StatusNotFound, "not found")
		return
	}
	title := ""
	body := ""
	switch lang {
	case "en":
		if p.TitleEn != nil {
			title = *p.TitleEn
		}
		if p.BodyEn != nil {
			body = *p.BodyEn
		}
	case "ar":
		if p.TitleAr != nil {
			title = *p.TitleAr
		}
		if p.BodyAr != nil {
			body = *p.BodyAr
		}
	default:
		if p.TitleFr != nil {
			title = *p.TitleFr
		}
		if p.BodyFr != nil {
			body = *p.BodyFr
		}
	}
	JSON(w, http.StatusOK, map[string]any{
		"slug":       p.Slug,
		"title":      title,
		"body":       body,
		"updated_at": p.UpdatedAt,
	})
}

// Public: GET /v1/public/faqs?lang=fr
func (h *ContentHandler) ListFAQsPublic(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(r.URL.Query().Get("lang"))
	faqs, err := h.Store.ListFAQs(r.Context(), false)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	type dto struct {
		ID       uuid.UUID `json:"id"`
		Order    int32     `json:"order"`
		Question string    `json:"question"`
		Answer   string    `json:"answer"`
	}
	out := make([]dto, 0, len(faqs))
	for _, f := range faqs {
		q := ""
		a := ""
		switch lang {
		case "en":
			if f.QuestionEn != nil {
				q = *f.QuestionEn
			}
			if f.AnswerEn != nil {
				a = *f.AnswerEn
			}
		case "ar":
			if f.QuestionAr != nil {
				q = *f.QuestionAr
			}
			if f.AnswerAr != nil {
				a = *f.AnswerAr
			}
		default:
			if f.QuestionFr != nil {
				q = *f.QuestionFr
			}
			if f.AnswerFr != nil {
				a = *f.AnswerFr
			}
		}
		// Skip empty Q/A in requested language.
		if q == "" && a == "" {
			continue
		}
		out = append(out, dto{ID: f.ID, Order: f.Order, Question: q, Answer: a})
	}
	JSON(w, http.StatusOK, map[string]any{"faqs": out})
}

// Public: GET /v1/public/settings/free-shipping-threshold
func (h *ContentHandler) GetFreeShippingThresholdPublic(w http.ResponseWriter, r *http.Request) {
	v, err := h.Store.GetSettingInt(r.Context(), "free_shipping_threshold_cents")
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	val := int32(500000)
	if v != nil && *v > 0 {
		val = *v
	}
	JSON(w, http.StatusOK, map[string]any{"free_shipping_threshold_cents": val})
}

// Admin: GET /v1/admin/pages/{slug}
func (h *ContentHandler) GetPageAdmin(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		Err(w, http.StatusBadRequest, "slug required")
		return
	}
	p, err := h.Store.GetContentPageBySlug(r.Context(), slug)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if p == nil {
		Err(w, http.StatusNotFound, "not found")
		return
	}
	JSON(w, http.StatusOK, map[string]any{"page": p})
}

// Admin: PUT /v1/admin/pages/{slug}
func (h *ContentHandler) UpsertPageAdmin(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		Err(w, http.StatusBadRequest, "slug required")
		return
	}
	var req struct {
		TitleEn *string `json:"title_en"`
		TitleFr *string `json:"title_fr"`
		TitleAr *string `json:"title_ar"`
		BodyEn  *string `json:"body_en"`
		BodyFr  *string `json:"body_fr"`
		BodyAr  *string `json:"body_ar"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid json")
		return
	}
	p, err := h.Store.UpsertContentPage(r.Context(), slug, req.TitleEn, req.TitleFr, req.TitleAr, req.BodyEn, req.BodyFr, req.BodyAr)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"page": p})
}

// Admin: GET /v1/admin/faqs
func (h *ContentHandler) ListFAQsAdmin(w http.ResponseWriter, r *http.Request) {
	faqs, err := h.Store.ListFAQs(r.Context(), true)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"faqs": faqs})
}

// Admin: POST /v1/admin/faqs
func (h *ContentHandler) CreateFAQAdmin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Order      int32   `json:"order"`
		IsActive   bool    `json:"is_active"`
		QuestionEn *string `json:"question_en"`
		QuestionFr *string `json:"question_fr"`
		QuestionAr *string `json:"question_ar"`
		AnswerEn   *string `json:"answer_en"`
		AnswerFr   *string `json:"answer_fr"`
		AnswerAr   *string `json:"answer_ar"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Order <= 0 {
		req.Order = 1
	}
	f, err := h.Store.CreateFAQ(r.Context(), req.Order, req.IsActive, req.QuestionEn, req.QuestionFr, req.QuestionAr, req.AnswerEn, req.AnswerFr, req.AnswerAr)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"faq": f})
}

// Admin: PUT /v1/admin/faqs/{id}
func (h *ContentHandler) UpdateFAQAdmin(w http.ResponseWriter, r *http.Request) {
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
		Order      int32   `json:"order"`
		IsActive   bool    `json:"is_active"`
		QuestionEn *string `json:"question_en"`
		QuestionFr *string `json:"question_fr"`
		QuestionAr *string `json:"question_ar"`
		AnswerEn   *string `json:"answer_en"`
		AnswerFr   *string `json:"answer_fr"`
		AnswerAr   *string `json:"answer_ar"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Order <= 0 {
		req.Order = 1
	}
	f, err := h.Store.UpdateFAQ(r.Context(), id, req.Order, req.IsActive, req.QuestionEn, req.QuestionFr, req.QuestionAr, req.AnswerEn, req.AnswerFr, req.AnswerAr)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"faq": f})
}

// Admin: DELETE /v1/admin/faqs/{id}
func (h *ContentHandler) DeleteFAQAdmin(w http.ResponseWriter, r *http.Request) {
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
	if err := h.Store.DeleteFAQ(r.Context(), id); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

// Admin: GET/PUT free shipping threshold
func (h *ContentHandler) GetFreeShippingThresholdAdmin(w http.ResponseWriter, r *http.Request) {
	v, err := h.Store.GetSettingInt(r.Context(), "free_shipping_threshold_cents")
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	val := int32(500000)
	if v != nil && *v > 0 {
		val = *v
	}
	JSON(w, http.StatusOK, map[string]any{"free_shipping_threshold_cents": val})
}

func (h *ContentHandler) PutFreeShippingThresholdAdmin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FreeShippingThresholdCents int32 `json:"free_shipping_threshold_cents"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.FreeShippingThresholdCents < 0 {
		req.FreeShippingThresholdCents = 0
	}
	if err := h.Store.UpsertSettingInt(r.Context(), "free_shipping_threshold_cents", req.FreeShippingThresholdCents); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

// Public: GET /v1/public/delivery-zones — Mauritanian cities with quartiers and fees (for address/checkout).
func (h *ContentHandler) GetDeliveryZonesPublic(w http.ResponseWriter, r *http.Request) {
	cities, err := h.Store.ListCityZonesCities(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	type qOut struct {
		ID                 string `json:"id"`
		Name               string `json:"name"`
		DeliveryFeeCents   int32  `json:"delivery_fee_cents"`
		SortOrder          int32  `json:"sort_order"`
	}
	type cOut struct {
		ID                      string  `json:"id"`
		Name                    string  `json:"name"`
		DefaultShippingFeeCents int32   `json:"default_shipping_fee_cents"`
		Quartiers               []qOut  `json:"quartiers"`
	}
	out := make([]cOut, 0, len(cities))
	for _, c := range cities {
		qs, err := h.Store.ListDeliveryQuartiersByCityZoneID(r.Context(), c.ID)
		if err != nil {
			if !store.IsUndefinedTable(err) {
				Err(w, http.StatusInternalServerError, err.Error())
				return
			}
			qs = nil
		}
		qlist := make([]qOut, 0, len(qs))
		for _, q := range qs {
			qlist = append(qlist, qOut{
				ID:               q.ID.String(),
				Name:             q.Name,
				DeliveryFeeCents: q.DeliveryFeeCents,
				SortOrder:        q.SortOrder,
			})
		}
		out = append(out, cOut{
			ID:                      c.ID.String(),
			Name:                    c.Name,
			DefaultShippingFeeCents: c.DefaultShippingFeeCents,
			Quartiers:               qlist,
		})
	}
	JSON(w, http.StatusOK, map[string]any{"cities": out})
}

