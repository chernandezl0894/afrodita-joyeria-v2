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
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/admin"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/catalog"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/dynamo"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/platform/config"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/platform/lambdahttp"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/platform/router"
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
	handler := router.New(catalogService, adminService)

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
