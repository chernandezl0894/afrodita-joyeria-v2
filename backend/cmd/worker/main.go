package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/checkout"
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

	db := dynamodb.NewFromConfig(awsCfg)
	repo := dynamo.NewOrdersRepository(db, cfg.OrdersTable)
	store := mainstore.New(cfg.MainStoreBaseURL, token)
	worker := checkout.NewPaymentWorker(store, repo, logger, cfg.PaymentMaxAttempts)

	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		logger.Info("checkout worker only runs in lambda mode")
		return
	}

	logger.Info("starting checkout worker", "env", cfg.Env)
	lambda.Start(worker.HandleSQS)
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
