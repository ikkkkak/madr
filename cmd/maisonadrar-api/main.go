package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/maison-adrar/maison-adrar-server/internal/api"
	v1 "github.com/maison-adrar/maison-adrar-server/internal/api/v1"
	"github.com/maison-adrar/maison-adrar-server/internal/biz"
	"github.com/maison-adrar/maison-adrar-server/internal/config"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
	"github.com/maison-adrar/maison-adrar-server/internal/integrations/payments"
	"github.com/maison-adrar/maison-adrar-server/internal/integrations/payments/mock"
	"github.com/maison-adrar/maison-adrar-server/internal/pkg/appwrite"
	"github.com/maison-adrar/maison-adrar-server/internal/pkg/paymentsadapter"
)

func main() {
	config.LoadDotenv()
	cfg := config.Load()
	ctx := context.Background()

	database, err := db.NewDB(ctx, cfg.DBDSN)
	if err != nil {
		log.Printf("db init failed (continuing for /health): %v", err)
		database = nil
	}
	if database != nil {
		defer database.Close()
	}

	st := store.NewStore(database)
	shippingSvc := biz.NewShippingService(st, cfg.FreeShippingThresholdCents)

	awClient := appwrite.NewClient(
		cfg.AppwriteEndpoint,
		cfg.AppwriteProjectID,
		cfg.AppwriteAPIKey,
	)

	paymentRegistry := payments.NewRegistry("mock")
	paymentRegistry.Register("mock", &mock.MockProvider{})

	paymentAdapter := &paymentsadapter.Adapter{
		Registry: paymentRegistry,
	}

	orderSvc := biz.NewOrderService(st, shippingSvc, paymentAdapter)
	cartSvc := biz.NewCartService(st)

	srv := &api.Server{
		Auth: &v1.AuthHandler{
			Store:      st,
			JWTSecret:  cfg.JWTSecret,
			AccessTTL:  cfg.JWTAccessTTL,
			RefreshTTL: cfg.JWTRefreshTTL,
			Appwrite:   awClient,
		},
		Products: &v1.ProductsHandler{
			Store: st,
		},
		Cart: &v1.CartHandler{
			CartService: cartSvc,
		},
		Checkout: &v1.CheckoutHandler{
			OrderService: orderSvc,
		},
		Orders: &v1.OrdersHandler{
			Store: st,
		},
		Addresses: &v1.AddressesHandler{
			Store: st,
		},
		UsersMe: &v1.UsersMeHandler{
			Store: st,
		},
		PaymentMethods: &v1.PaymentMethodsHandler{
			Store: st,
		},
		Notifications: &v1.NotificationSubsHandler{
			Store: st,
		},
		Favorites: &v1.FavoritesHandler{
			Store: st,
		},
		Admin: &v1.AdminHandler{
			Store: st,
		},
		Content: &v1.ContentHandler{
			Store: st,
		},
		Uploads: &v1.UploadsHandler{
			CloudName: cfg.CloudinaryCloudName,
			APIKey:    cfg.CloudinaryAPIKey,
			APISecret: cfg.CloudinaryAPISecret,
			Folder:    cfg.CloudinaryFolder,
		},
		JWTSecret: cfg.JWTSecret,
		Appwrite:  awClient,
	}

	router := api.NewRouter(srv)

	// IMPORTANT FOR DOKPLOY
	port := os.Getenv("PORT")
	if port == "" {
		port = cfg.HTTPPort
	}
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)

	httpSrv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	if err := httpSrv.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown failed: %v", err)
	}
}