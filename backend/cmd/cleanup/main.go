package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/cleanup"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/dynamo"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/platform/config"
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

	token, err := resolveMainStoreToken(ctx, cfg, awsCfg)
	if err != nil {
		logger.Error("resolve main store token", "error", err)
		os.Exit(1)
	}

	repo := dynamo.NewOrdersRepository(dynamodb.NewFromConfig(awsCfg), cfg.OrdersTable)
	store := mainstore.New(cfg.MainStoreBaseURL, token)
	service := cleanup.NewService(
		repo,
		store,
		logger,
		time.Duration(cfg.CleanupPendingAfterHours)*time.Hour,
		time.Duration(cfg.CleanupReservedAfterHours)*time.Hour,
	)

	run := func(runCtx context.Context) error { return service.Run(runCtx) }
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		lambda.Start(run)
		return
	}

	if err := run(ctx); err != nil {
		logger.Error("cleanup failed", "error", err)
		os.Exit(1)
	}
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
