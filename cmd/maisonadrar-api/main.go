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
		// Cloud Run should still start and expose /health even if DB isn't reachable yet.
		// Other endpoints will return errors (or may fail) until the DB is fixed.
		log.Printf("db init failed (continuing for /health): %v", err)
		database = nil
	}
	if database != nil {
		defer database.Close()
	}

	st := store.NewStore(database)
	shippingSvc := biz.NewShippingService(st, cfg.FreeShippingThresholdCents)

	awClient := appwrite.NewClient(cfg.AppwriteEndpoint, cfg.AppwriteProjectID, cfg.AppwriteAPIKey)
	if cfg.AppwriteProjectID == "" {
		log.Printf("CRITICAL: APPWRITE_PROJECT_ID is empty — set it in .env or environment; Appwrite auth will fail")
	} else {
		pid := cfg.AppwriteProjectID
		preview := pid
		if len(pid) > 8 {
			preview = pid[:4] + "…" + pid[len(pid)-4:]
		}
		log.Printf("Appwrite configured: endpoint=%s project=%s", cfg.AppwriteEndpoint, preview)
	}

	paymentRegistry := payments.NewRegistry("mock")
	paymentRegistry.Register("mock", &mock.MockProvider{})

	paymentAdapter := &paymentsadapter.Adapter{Registry: paymentRegistry}
	orderSvc := biz.NewOrderService(st, shippingSvc, paymentAdapter)
	cartSvc := biz.NewCartService(st)

	srv := &api.Server{
		Auth: &v1.AuthHandler{
			Store:       st,
			JWTSecret:   cfg.JWTSecret,
			AccessTTL:   cfg.JWTAccessTTL,
			RefreshTTL:  cfg.JWTRefreshTTL,
			Appwrite:    awClient,
		},
		Products: &v1.ProductsHandler{Store: st},
		Cart:     &v1.CartHandler{CartService: cartSvc},
		Checkout: &v1.CheckoutHandler{OrderService: orderSvc},
		Orders:   &v1.OrdersHandler{Store: st},
		Addresses: &v1.AddressesHandler{Store: st},
		UsersMe:   &v1.UsersMeHandler{Store: st},
		PaymentMethods: &v1.PaymentMethodsHandler{Store: st},
		Notifications:  &v1.NotificationSubsHandler{Store: st},
		Favorites:      &v1.FavoritesHandler{Store: st},
		Admin:    &v1.AdminHandler{Store: st},
		Content:  &v1.ContentHandler{Store: st},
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
	httpSrv := &http.Server{Addr: ":" + cfg.HTTPPort, Handler: router}

	go func() {
		log.Printf("listening on :%s", cfg.HTTPPort)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")
	if err := httpSrv.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}
}
