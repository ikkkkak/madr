package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/api/v1"
	"github.com/maison-adrar/maison-adrar-server/internal/pkg/appwrite"
)

type Server struct {
	Auth     *v1.AuthHandler
	Products *v1.ProductsHandler
	Cart     *v1.CartHandler
	Checkout *v1.CheckoutHandler
	Orders   *v1.OrdersHandler
	Addresses *v1.AddressesHandler
	UsersMe   *v1.UsersMeHandler
	PaymentMethods *v1.PaymentMethodsHandler
	Notifications  *v1.NotificationSubsHandler
	Favorites      *v1.FavoritesHandler
	Admin    *v1.AdminHandler
	Content  *v1.ContentHandler
	Uploads  *v1.UploadsHandler
	JWTSecret string
	Appwrite  *appwrite.Client
}

func NewRouter(s *Server) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	// CORS before rate limit so preflight and error responses (e.g. 429) still get CORS headers
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))
	// Higher limit (300/min) so admin product edit flows don't hit 429; OPTIONS preflight also counts
	r.Use(httprate.LimitByIP(300, time.Minute))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Route("/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/check-identifier", s.Auth.CheckIdentifier)
			r.Post("/register", s.Auth.Register)
			r.Post("/login", s.Auth.Login)
			r.Post("/refresh", s.Auth.Refresh)
			r.Post("/otp/request", s.Auth.OTPRequest)
			r.Post("/otp/verify", s.Auth.OTPVerify)
			r.Get("/devices/me", s.Auth.DeviceMe)

			// TEMPORARY: Admin password reset endpoint. Comment this line out after use!
			r.Post("/temp-reset-admin", s.Auth.TempResetAdmin)
		})

		// Alias (same handler as /v1/public/delivery-zones) — avoids 404 if clients omit /public/.
		r.Get("/delivery-zones", s.Content.GetDeliveryZonesPublic)

		r.Route("/products", func(r chi.Router) {
			r.Get("/", s.Products.List)
			r.Get("/new-drops", s.Products.ListNewDrops)
			r.Get("/best-sellers", s.Products.ListBestSellers)
			r.Get("/id/{id}", s.Products.GetByID)
			r.Get("/{slug}", s.Products.GetBySlug)
		})

		// Public, unauthenticated endpoints used by mobile / web storefronts.
		r.Route("/public", func(r chi.Router) {
			r.Get("/banners", s.Products.ListBannersPublic)
			r.Get("/gift-banners", s.Products.ListGiftBannersPublic)
			r.Get("/discounts", s.Products.ListActiveDiscountsPublic)
			r.Get("/product-types", s.Products.ListProductTypesPublic)
			r.Get("/our-story", s.Products.ListOurStorySectionsPublic)
			r.Get("/home-sections", s.Products.ListHomeSectionsPublic)
			r.Get("/orders/track", s.Orders.TrackByCode)
			r.Get("/pages/{slug}", s.Content.GetPagePublic)
			r.Get("/faqs", s.Content.ListFAQsPublic)
			r.Get("/settings/free-shipping-threshold", s.Content.GetFreeShippingThresholdPublic)
			r.Get("/delivery-zones", s.Content.GetDeliveryZonesPublic)
			r.Get("/delivery-zones/", s.Content.GetDeliveryZonesPublic)
		})

		// Cloudinary upload signature (used by mobile & admin apps)
		r.Post("/uploads", s.Uploads.CreateSignature)

		r.Route("/notification-subscriptions", func(r chi.Router) {
			// Use Appwrite JWT when present, but allow guests without token.
			r.Use(middleware.JWTOptional(s.JWTSecret))
			r.Get("/me", s.Notifications.GetMe)
			r.Post("/", s.Notifications.Upsert)
		})

		r.Group(func(r chi.Router) {
			// Authenticated customer APIs: use Appwrite JWT for auth.
			r.Use(middleware.AppwriteJWT(s.Auth.Store, s.Appwrite))
			r.Get("/me", s.UsersMe.GetMe)
			r.Patch("/me", s.UsersMe.PatchMe)
			r.Delete("/me", s.UsersMe.DeleteMe)
			// POST alias: same handler (some proxies/CDNs mishandle DELETE; mobile uses this).
			r.Post("/me/delete", s.UsersMe.DeleteMe)
			r.Get("/payment-methods", s.PaymentMethods.List)
			r.Route("/cart", func(r chi.Router) {
				r.Get("/", s.Cart.Get)
				r.Post("/items", s.Cart.AddItem)
				r.Put("/items/{id}", s.Cart.UpdateItem)
				r.Delete("/items/{id}", s.Cart.RemoveItem)
			})
			r.Route("/addresses", func(r chi.Router) {
				r.Get("/", s.Addresses.List)
				r.Post("/", s.Addresses.Create)
				r.Get("/{id}", s.Addresses.Get)
			})
			r.Post("/checkout", s.Checkout.Checkout)
			r.Route("/favorites", func(r chi.Router) {
				r.Get("/", s.Favorites.List)
				r.Post("/", s.Favorites.Add)
				r.Delete("/{product_id}", s.Favorites.Remove)
			})
			r.Route("/orders", func(r chi.Router) {
				r.Get("/", s.Orders.List)
				r.Get("/{id}", s.Orders.Get)
				r.Post("/{id}/ticket", s.Orders.UploadTicket)
			})
		})
	})

	// Admin routes (JWT + admin role)
	r.Route("/v1/admin", func(r chi.Router) {
		// Admin routes still rely on internal JWT + roles for now.
		r.Use(middleware.JWT(s.JWTSecret))
		r.Use(middleware.RequireAdmin)
		r.Get("/orders", s.Admin.ListOrders)
		r.Get("/orders/{id}", s.Admin.GetOrder)
		r.Put("/orders/{id}/validate", s.Admin.ValidateOrder)
			r.Put("/orders/{id}/status", s.Admin.UpdateOrderStatus)
		r.Post("/orders/{id}/ticket", s.Admin.UploadTicket)

		// Products & categories (full routes before {id} so /products/full matches)
		r.Get("/products", s.Admin.ListProductsAdmin)
		r.Post("/products/full", s.Admin.CreateProductFull)
		r.Get("/products/{id}", s.Admin.GetProductAdmin)
		r.Put("/products/{id}/full", s.Admin.UpdateProductFull)
		r.Post("/products", s.Admin.CreateProduct)
		r.Put("/products/{id}", s.Admin.UpdateProductAdmin)
		r.Delete("/products/{id}", s.Admin.DeleteProductAdmin)

		r.Get("/ingredients", s.Admin.ListIngredients)
		r.Post("/ingredients", s.Admin.CreateIngredient)

		r.Get("/product-types", s.Admin.ListProductTypes)
		r.Post("/product-types", s.Admin.CreateProductType)
		r.Put("/product-types/{id}", s.Admin.UpdateProductType)
		r.Delete("/product-types/{id}", s.Admin.DeleteProductType)

		r.Get("/discounts", s.Admin.ListDiscounts)
		r.Post("/discounts", s.Admin.CreateDiscount)
		r.Get("/users", s.Admin.ListUsers)
		r.Put("/users/{id}/role", s.Admin.UpdateUserRole)
		r.Put("/users/{id}/password", s.Admin.UpdateUserPassword)

		// Banners
		r.Get("/banners", s.Admin.ListBanners)
		r.Post("/banners", s.Admin.CreateBanner)
		r.Put("/banners/{id}", s.Admin.UpdateBanner)

		// Gift banners
		r.Get("/gift-banners", s.Admin.ListGiftBanners)
		r.Post("/gift-banners", s.Admin.CreateGiftBanner)
		r.Put("/gift-banners/{id}", s.Admin.UpdateGiftBanner)

		r.Get("/our-story", s.Admin.ListOurStorySections)
		r.Post("/our-story", s.Admin.CreateOurStorySection)
		r.Put("/our-story/{id}", s.Admin.UpdateOurStorySection)
		r.Delete("/our-story/{id}", s.Admin.DeleteOurStorySection)

		r.Get("/home-sections", s.Admin.ListHomeSections)
		r.Post("/home-sections", s.Admin.CreateHomeSection)
		r.Put("/home-sections/{id}", s.Admin.UpdateHomeSection)
		r.Delete("/home-sections/{id}", s.Admin.DeleteHomeSection)
		r.Put("/home-sections/{id}/products", s.Admin.SetHomeSectionProducts)

		// Payment methods
		r.Get("/payment-methods", s.PaymentMethods.AdminList)
		r.Post("/payment-methods", s.PaymentMethods.AdminCreate)

		// Content pages + FAQs + settings
		r.Get("/pages/{slug}", s.Content.GetPageAdmin)
		r.Put("/pages/{slug}", s.Content.UpsertPageAdmin)
		r.Get("/faqs", s.Content.ListFAQsAdmin)
		r.Post("/faqs", s.Content.CreateFAQAdmin)
		r.Put("/faqs/{id}", s.Content.UpdateFAQAdmin)
		r.Delete("/faqs/{id}", s.Content.DeleteFAQAdmin)
		r.Get("/settings/free-shipping-threshold", s.Content.GetFreeShippingThresholdAdmin)
		r.Put("/settings/free-shipping-threshold", s.Content.PutFreeShippingThresholdAdmin)

		r.Get("/delivery-cities", s.Admin.ListDeliveryCitiesAdmin)
		r.Post("/delivery-cities", s.Admin.CreateDeliveryCityAdmin)
		r.Put("/delivery-cities/{id}", s.Admin.UpdateDeliveryCityAdmin)
		r.Delete("/delivery-cities/{id}", s.Admin.DeleteDeliveryCityAdmin)
		r.Post("/delivery-cities/{cityId}/quartiers", s.Admin.CreateDeliveryQuartierAdmin)
		r.Put("/delivery-quartiers/{id}", s.Admin.UpdateDeliveryQuartierAdmin)
		r.Delete("/delivery-quartiers/{id}", s.Admin.DeleteDeliveryQuartierAdmin)
	})

	return r
}
