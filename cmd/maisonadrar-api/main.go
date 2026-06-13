package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	log.Println("====================================")
	log.Println("Maison Adrar API Starting")
	log.Println("====================================")

	database, err := db.NewDB(ctx, cfg.DBDSN)
	if err != nil {
		log.Printf("DB initialization failed (continuing): %v", err)
		database = nil
	}

	if database != nil {
		defer database.Close()
	}

	st := store.NewStore(database)

	shippingSvc := biz.NewShippingService(
		st,
		cfg.FreeShippingThresholdCents,
	)

	awClient := appwrite.NewClient(
		cfg.AppwriteEndpoint,
		cfg.AppwriteProjectID,
		cfg.AppwriteAPIKey,
	)

	if cfg.AppwriteProjectID == "" {
		log.Println("WARNING: APPWRITE_PROJECT_ID is empty")
	}

	paymentRegistry := payments.NewRegistry("mock")
	paymentRegistry.Register("mock", &mock.MockProvider{})

	paymentAdapter := &paymentsadapter.Adapter{
		Registry: paymentRegistry,
	}

	orderSvc := biz.NewOrderService(
		st,
		shippingSvc,
		paymentAdapter,
	)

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

	// Dokploy / Railway / Render / Local support
	port := os.Getenv("PORT")

	if port == "" {
		port = cfg.HTTPPort
	}

	if port == "" {
		port = "4000"
	}

	log.Printf("PORT=%s", port)
	log.Printf("DB Configured=%v", cfg.DBDSN != "")
	log.Printf("JWT Configured=%v", cfg.JWTSecret != "")
	log.Printf("Appwrite Configured=%v", cfg.AppwriteProjectID != "")

	httpSrv := &http.Server{
		Addr:    "0.0.0.0:" + port,
		Handler: router,
	}

	go func() {
		log.Printf("Listening on 0.0.0.0:%s", port)

		if err := httpSrv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Fatalf("HTTP server crashed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-quit

	log.Println("Shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Shutdown failed: %v", err)
	}

	log.Println("Server stopped successfully")
}