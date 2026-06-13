package v1

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
)

type ProductsHandler struct {
	Store *store.Store
}

func (h *ProductsHandler) List(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(r.URL.Query().Get("lang"))
	var productTypeID *uuid.UUID
	if s := r.URL.Query().Get("product_type_id"); s != "" {
		if id, err := uuid.Parse(s); err == nil {
			productTypeID = &id
		}
	}
	var gender *string
	if s := r.URL.Query().Get("gender"); s != "" {
		gender = &s
	}
	var minPrice, maxPrice *int32
	if s := r.URL.Query().Get("min_price"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			v := int32(i)
			minPrice = &v
		}
	}
	if s := r.URL.Query().Get("max_price"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			v := int32(i)
			maxPrice = &v
		}
	}
	var query *string
	if s := r.URL.Query().Get("q"); s != "" {
		query = &s
	}
	limit := int32(20)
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
	list, err := h.Store.ListProductsWithMainImage(r.Context(), productTypeID, gender, minPrice, maxPrice, query, limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	// Localize public fields by requested language, while keeping full record fields.
	for i := range list {
		p := &list[i]
		switch lang {
		case "en":
			if p.NameEn != nil && *p.NameEn != "" {
				p.Name = *p.NameEn
			}
			if p.DescriptionEn != nil {
				p.Description = p.DescriptionEn
			}
		case "ar":
			if p.NameAr != nil && *p.NameAr != "" {
				p.Name = *p.NameAr
			}
			if p.DescriptionAr != nil {
				p.Description = p.DescriptionAr
			}
		default:
			if p.NameFr != nil && *p.NameFr != "" {
				p.Name = *p.NameFr
			}
			if p.DescriptionFr != nil {
				p.Description = p.DescriptionFr
			}
		}
	}
	JSON(w, http.StatusOK, map[string]interface{}{"products": list, "total": len(list)})
}

// ListNewDrops returns the latest active products with a main image URL.
func (h *ProductsHandler) ListNewDrops(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(r.URL.Query().Get("lang"))
	limit := int32(10)
	if s := r.URL.Query().Get("limit"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil && i > 0 {
			limit = int32(i)
		}
	}
	list, err := h.Store.ListNewDropsWithMainImage(r.Context(), limit)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range list {
		p := &list[i]
		switch lang {
		case "en":
			if p.NameEn != nil && *p.NameEn != "" {
				p.Name = *p.NameEn
			}
			if p.DescriptionEn != nil {
				p.Description = p.DescriptionEn
			}
		case "ar":
			if p.NameAr != nil && *p.NameAr != "" {
				p.Name = *p.NameAr
			}
			if p.DescriptionAr != nil {
				p.Description = p.DescriptionAr
			}
		default:
			if p.NameFr != nil && *p.NameFr != "" {
				p.Name = *p.NameFr
			}
			if p.DescriptionFr != nil {
				p.Description = p.DescriptionFr
			}
		}
	}
	JSON(w, http.StatusOK, map[string]interface{}{"products": list, "total": len(list)})
}

// ListBestSellers returns best-seller products with a main image URL.
func (h *ProductsHandler) ListBestSellers(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(r.URL.Query().Get("lang"))
	limit := int32(10)
	if s := r.URL.Query().Get("limit"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil && i > 0 {
			limit = int32(i)
		}
	}
	list, err := h.Store.ListBestSellersWithMainImage(r.Context(), limit)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range list {
		p := &list[i]
		switch lang {
		case "en":
			if p.NameEn != nil && *p.NameEn != "" {
				p.Name = *p.NameEn
			}
			if p.DescriptionEn != nil {
				p.Description = p.DescriptionEn
			}
		case "ar":
			if p.NameAr != nil && *p.NameAr != "" {
				p.Name = *p.NameAr
			}
			if p.DescriptionAr != nil {
				p.Description = p.DescriptionAr
			}
		default:
			if p.NameFr != nil && *p.NameFr != "" {
				p.Name = *p.NameFr
			}
			if p.DescriptionFr != nil {
				p.Description = p.DescriptionFr
			}
		}
	}
	JSON(w, http.StatusOK, map[string]interface{}{"products": list, "total": len(list)})
}

func (h *ProductsHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(r.URL.Query().Get("lang"))
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		Err(w, http.StatusBadRequest, "slug required")
		return
	}
	product, err := h.Store.GetProductBySlug(r.Context(), slug)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if product == nil {
		Err(w, http.StatusNotFound, "product not found")
		return
	}
	switch lang {
	case "en":
		if product.NameEn != nil && *product.NameEn != "" {
			product.Name = *product.NameEn
		}
		if product.DescriptionEn != nil {
			product.Description = product.DescriptionEn
		}
	case "ar":
		if product.NameAr != nil && *product.NameAr != "" {
			product.Name = *product.NameAr
		}
		if product.DescriptionAr != nil {
			product.Description = product.DescriptionAr
		}
	default:
		if product.NameFr != nil && *product.NameFr != "" {
			product.Name = *product.NameFr
		}
		if product.DescriptionFr != nil {
			product.Description = product.DescriptionFr
		}
	}
	variants, _ := h.Store.ListProductVariantsByProductID(r.Context(), product.ID)
	JSON(w, http.StatusOK, map[string]interface{}{"product": product, "variants": variants})
}

// GetByID returns a single product with images and ingredient details for public clients.
func (h *ProductsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(r.URL.Query().Get("lang"))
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
	if p == nil || p.DeletedAt != nil || !p.IsActive {
		Err(w, http.StatusNotFound, "product not found")
		return
	}
	switch lang {
	case "en":
		if p.NameEn != nil && *p.NameEn != "" {
			p.Name = *p.NameEn
		}
		if p.DescriptionEn != nil {
			p.Description = p.DescriptionEn
		}
	case "ar":
		if p.NameAr != nil && *p.NameAr != "" {
			p.Name = *p.NameAr
		}
		if p.DescriptionAr != nil {
			p.Description = p.DescriptionAr
		}
	default:
		if p.NameFr != nil && *p.NameFr != "" {
			p.Name = *p.NameFr
		}
		if p.DescriptionFr != nil {
			p.Description = p.DescriptionFr
		}
	}
	images, _ := h.Store.ListProductImages(r.Context(), id)
	ingredientsWithDetails, _ := h.Store.ListProductIngredientsWithDetails(r.Context(), id)
	ingredientsResponse := make([]map[string]interface{}, 0, len(ingredientsWithDetails))
	for _, r := range ingredientsWithDetails {
		ingredientsResponse = append(ingredientsResponse, map[string]interface{}{
			"ingredient_id":   r.IngredientID,
			"ingredient_name": r.IngredientName,
			"image_url":       r.ImageURL,
			"color_hex":       r.ColorHex,
			"description":     r.Description,
			"percent":         r.Percent,
			"note":            r.Note,
		})
	}
	JSON(w, http.StatusOK, map[string]interface{}{
		"product":     p,
		"images":      images,
		"ingredients": ingredientsResponse,
	})
}

// ListBannersPublic returns active banners for mobile / web clients.
func (h *ProductsHandler) ListBannersPublic(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListActiveBanners(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	// Mobile app expects a plain array of banners.
	JSON(w, http.StatusOK, list)
}

// ListGiftBannersPublic returns active gift banners for "Sélection de cadeaux".
func (h *ProductsHandler) ListGiftBannersPublic(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListActiveGiftBanners(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, list)
}

// ListActiveDiscountsPublic returns currently active discount codes.
func (h *ProductsHandler) ListActiveDiscountsPublic(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListActiveDiscountCodes(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"discounts": list})
}

// productTypePublic is the JSON shape for public product types.
type productTypePublic struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Label           *string `json:"label,omitempty"`
	BannerImageURL  *string `json:"banner_image_url,omitempty"`
	ImageURL        *string `json:"image_url,omitempty"`
	Description     *string `json:"description,omitempty"`
	Gender          *string `json:"gender,omitempty"`
}

// ListProductTypesPublic returns product types for mobile / web (e.g. filter chips).
// Always returns 200 with a "product_types" array; if the DB has none, returns default types.
func (h *ProductsHandler) ListProductTypesPublic(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(r.URL.Query().Get("lang"))
	list, err := h.Store.ListProductTypes(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	var out []productTypePublic
	if len(list) == 0 {
		// Hand out default types so the app always has chips when DB is empty
		out = []productTypePublic{
			{ID: "perfume", Name: "Parfum"},
			{ID: "coffret", Name: "Coffret"},
		}
	} else {
		out = make([]productTypePublic, 0, len(list))
		for _, t := range list {
			name := t.Name
			var label *string
			var desc *string
			switch lang {
			case "en":
				if t.NameEn != nil && *t.NameEn != "" {
					name = *t.NameEn
				}
				if t.LabelEn != nil && *t.LabelEn != "" {
					label = t.LabelEn
				} else if t.Label != nil && *t.Label != "" {
					label = t.Label
				}
				if t.DescriptionEn != nil {
					desc = t.DescriptionEn
				} else {
					desc = t.Description
				}
			case "ar":
				if t.NameAr != nil && *t.NameAr != "" {
					name = *t.NameAr
				}
				if t.LabelAr != nil && *t.LabelAr != "" {
					label = t.LabelAr
				} else if t.Label != nil && *t.Label != "" {
					label = t.Label
				}
				if t.DescriptionAr != nil {
					desc = t.DescriptionAr
				} else {
					desc = t.Description
				}
			default:
				if t.NameFr != nil && *t.NameFr != "" {
					name = *t.NameFr
				}
				if t.LabelFr != nil && *t.LabelFr != "" {
					label = t.LabelFr
				} else if t.Label != nil && *t.Label != "" {
					label = t.Label
				}
				if t.DescriptionFr != nil {
					desc = t.DescriptionFr
				} else {
					desc = t.Description
				}
			}
			out = append(out, productTypePublic{
				ID:             t.ID.String(),
				Name:           name,
				Label:          label,
				BannerImageURL: t.BannerImageURL,
				ImageURL:       t.ImageURL,
				Description:    desc,
				Gender:         t.Gender,
			})
		}
	}
	JSON(w, http.StatusOK, map[string]interface{}{"product_types": out})
}

// ListOurStorySectionsPublic returns "Our Story" sections for mobile / web.
func (h *ProductsHandler) ListOurStorySectionsPublic(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(r.URL.Query().Get("lang"))
	list, err := h.Store.ListOurStorySections(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	type outRow struct {
		db.OurStorySection
		Title       string `json:"title"`
		Subtitle    string `json:"subtitle"`
		Description string `json:"description"`
	}
	out := make([]outRow, 0, len(list))
	for _, s := range list {
		title := ""
		sub := ""
		desc := ""
		switch lang {
		case "en":
			if s.TitleEn != nil {
				title = *s.TitleEn
			}
			if s.SubtitleEn != nil {
				sub = *s.SubtitleEn
			}
			if s.DescriptionEn != nil {
				desc = *s.DescriptionEn
			}
		case "ar":
			if s.TitleAr != nil {
				title = *s.TitleAr
			}
			if s.SubtitleAr != nil {
				sub = *s.SubtitleAr
			}
			if s.DescriptionAr != nil {
				desc = *s.DescriptionAr
			}
		default:
			if s.TitleFr != nil {
				title = *s.TitleFr
			}
			if s.SubtitleFr != nil {
				sub = *s.SubtitleFr
			}
			if s.DescriptionFr != nil {
				desc = *s.DescriptionFr
			}
		}

		if title == "" {
			if s.TitleFr != nil && *s.TitleFr != "" {
				title = *s.TitleFr
			} else if s.TitleEn != nil && *s.TitleEn != "" {
				title = *s.TitleEn
			} else if s.TitleAr != nil && *s.TitleAr != "" {
				title = *s.TitleAr
			}
		}
		if sub == "" {
			if s.SubtitleFr != nil && *s.SubtitleFr != "" {
				sub = *s.SubtitleFr
			} else if s.SubtitleEn != nil && *s.SubtitleEn != "" {
				sub = *s.SubtitleEn
			} else if s.SubtitleAr != nil && *s.SubtitleAr != "" {
				sub = *s.SubtitleAr
			}
		}
		if desc == "" {
			if s.DescriptionFr != nil && *s.DescriptionFr != "" {
				desc = *s.DescriptionFr
			} else if s.DescriptionEn != nil && *s.DescriptionEn != "" {
				desc = *s.DescriptionEn
			} else if s.DescriptionAr != nil && *s.DescriptionAr != "" {
				desc = *s.DescriptionAr
			}
		}

		out = append(out, outRow{OurStorySection: s, Title: title, Subtitle: sub, Description: desc})
	}
	JSON(w, http.StatusOK, map[string]interface{}{"sections": out})
}

// ListHomeSectionsPublic returns curated home sections (active only), with linked product ids.
func (h *ProductsHandler) ListHomeSectionsPublic(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(r.URL.Query().Get("lang"))
	sections, err := h.Store.ListHomeSections(r.Context(), false)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	type sectionOut struct {
		db.HomeSection
		Products []db.HomeSectionProductCard `json:"products"`
		Title    string                     `json:"title"`
		Desc     string                     `json:"description"`
	}
	out := make([]sectionOut, 0, len(sections))
	for _, s := range sections {
		cards, err := h.Store.ListHomeSectionProductCards(r.Context(), s.ID)
		if err != nil {
			Err(w, http.StatusInternalServerError, err.Error())
			return
		}
		title := ""
		desc := ""
		switch lang {
		case "en":
			if s.TitleEn != nil {
				title = *s.TitleEn
			}
			if s.DescriptionEn != nil {
				desc = *s.DescriptionEn
			}
		case "ar":
			if s.TitleAr != nil {
				title = *s.TitleAr
			}
			if s.DescriptionAr != nil {
				desc = *s.DescriptionAr
			}
		default:
			if s.TitleFr != nil {
				title = *s.TitleFr
			}
			if s.DescriptionFr != nil {
				desc = *s.DescriptionFr
			}
		}
		if title == "" {
			if s.TitleFr != nil && *s.TitleFr != "" {
				title = *s.TitleFr
			} else if s.TitleEn != nil && *s.TitleEn != "" {
				title = *s.TitleEn
			} else if s.TitleAr != nil && *s.TitleAr != "" {
				title = *s.TitleAr
			}
		}
		if desc == "" {
			if s.DescriptionFr != nil && *s.DescriptionFr != "" {
				desc = *s.DescriptionFr
			} else if s.DescriptionEn != nil && *s.DescriptionEn != "" {
				desc = *s.DescriptionEn
			} else if s.DescriptionAr != nil && *s.DescriptionAr != "" {
				desc = *s.DescriptionAr
			}
		}
		out = append(out, sectionOut{HomeSection: s, Products: cards, Title: title, Desc: desc})
	}
	JSON(w, http.StatusOK, map[string]interface{}{"sections": out})
}