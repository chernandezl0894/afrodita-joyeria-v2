package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/admin"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/catalog"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/checkout"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/dynamo"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/integrations/ecshop"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/payments"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/platform/config"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/platform/lambdahttp"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/platform/router"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/reviews"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/shipping"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	ctx := context.Background()
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.AWSRegion))
	if err != nil {
		logger.Error("load aws config", "error", err)
		os.Exit(1)
	}

	db := dynamodb.NewFromConfig(awsCfg)
	catalogService := catalog.NewService(dynamo.NewCatalogRepository(db, cfg.CatalogTable))
	adminService := admin.NewService(dynamo.NewAdminRepository(db, cfg.CatalogTable, cfg.OrdersTable, cfg.SyncTable))
	ordersRepo := dynamo.NewOrdersRepository(db, cfg.OrdersTable)

	mainStoreToken, err := resolveMainStoreToken(ctx, cfg, awsCfg)
	if err != nil {
		logger.Error("resolve main store token", "error", err)
		os.Exit(1)
	}

	culqiSecret, err := resolveCulqiSecret(ctx, cfg, awsCfg)
	if err != nil {
		logger.Error("resolve culqi secret", "error", err)
		os.Exit(1)
	}

	store := mainstore.New(cfg.MainStoreBaseURL, mainStoreToken)
	culqi := payments.NewCulqi(cfg.CulqiBaseURL, culqiSecret, cfg.CulqiFake)
	checkoutService := checkout.NewService(store, catalogService, ordersRepo, culqi, cfg.CheckoutDryRun, logger)
	if cfg.PaymentQueueURL != "" {
		checkoutService.SetQueue(checkout.NewSQSQueue(sqs.NewFromConfig(awsCfg), cfg.PaymentQueueURL))
	}
	shippingService := shipping.NewService(store)
	reviewsService := reviews.NewService(store)

	ecshopSecret, err := resolveEcshopWebhookSecret(ctx, cfg, awsCfg)
	if err != nil {
		logger.Warn("resolve ecshop webhook secret", "error", err)
	}
	ecshopWebhook := ecshop.NewService(ordersRepo, ecshopSecret, logger)

	complaintsToken, err := resolveEcshopComplaintsToken(ctx, cfg, awsCfg)
	if err != nil {
		logger.Warn("resolve ecshop complaints token", "error", err)
	}
	complaintsClient := ecshop.NewComplaintsClient(cfg.EcshopComplaintsURL, complaintsToken, nil)

	handler := router.New(catalogService, adminService, checkoutService, shippingService, reviewsService, ecshopWebhook, complaintsClient, cfg.AllowedOrigins)

	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		logger.Info("starting in lambda mode", "env", cfg.Env)
		lambda.Start(lambdahttp.Proxy(handler))
		return
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("starting http server", "env", cfg.Env, "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
	logger.Info("stopped")
}

func resolveMainStoreToken(ctx context.Context, cfg config.Config, awsCfg aws.Config) (string, error) {
	if cfg.MainStoreToken != "" {
		return cfg.MainStoreToken, nil
	}

	client := ssm.NewFromConfig(awsCfg)
	out, err := client.GetParameter(ctx, &ssm.GetParameterInput{
		Name:           aws.String(cfg.MainStoreTokenParam),
		WithDecryption: aws.Bool(true),
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(out.Parameter.Value), nil
}

func resolveEcshopComplaintsToken(ctx context.Context, cfg config.Config, awsCfg aws.Config) (string, error) {
	if cfg.EcshopComplaintsToken != "" {
		return cfg.EcshopComplaintsToken, nil
	}

	client := ssm.NewFromConfig(awsCfg)
	out, err := client.GetParameter(ctx, &ssm.GetParameterInput{
		Name:           aws.String(cfg.EcshopComplaintsTokenParam),
		WithDecryption: aws.Bool(true),
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(out.Parameter.Value), nil
}

func resolveEcshopWebhookSecret(ctx context.Context, cfg config.Config, awsCfg aws.Config) (string, error) {
	if cfg.EcshopWebhookSecret != "" {
		return cfg.EcshopWebhookSecret, nil
	}

	client := ssm.NewFromConfig(awsCfg)
	out, err := client.GetParameter(ctx, &ssm.GetParameterInput{
		Name:           aws.String(cfg.EcshopWebhookSecretParam),
		WithDecryption: aws.Bool(true),
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(out.Parameter.Value), nil
}

func resolveCulqiSecret(ctx context.Context, cfg config.Config, awsCfg aws.Config) (string, error) {
	if cfg.CulqiFake {
		return "", nil
	}
	if cfg.CulqiSecretKey != "" {
		return cfg.CulqiSecretKey, nil
	}

	client := ssm.NewFromConfig(awsCfg)
	out, err := client.GetParameter(ctx, &ssm.GetParameterInput{
		Name:           aws.String(cfg.CulqiSecretKeyParam),
		WithDecryption: aws.Bool(true),
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(out.Parameter.Value), nil
}
