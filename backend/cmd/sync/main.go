package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/dynamo"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/platform/config"
	syncjob "github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/sync"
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
	repo := dynamo.NewRepository(db, cfg.CatalogTable, cfg.SyncTable)

	token, brandID, err := resolveCredentials(ctx, cfg, awsCfg)
	if err != nil {
		logger.Error("resolve main store credentials", "error", err)
		os.Exit(1)
	}

	logger.Info("sync configured", "brand_id", brandID, "base_url", cfg.MainStoreBaseURL)
	store := mainstore.New(cfg.MainStoreBaseURL, token)
	service := syncjob.NewService(store, repo, logger)
	metrics := cloudwatch.NewFromConfig(awsCfg)

	run := func(runCtx context.Context) error {
		if err := service.Run(runCtx); err != nil {
			return err
		}
		if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
			_, metricErr := metrics.PutMetricData(runCtx, &cloudwatch.PutMetricDataInput{
				Namespace: aws.String("Afrodita/Sync"),
				MetricData: []types.MetricDatum{{
					MetricName: aws.String("SyncSuccess"),
					Value:      aws.Float64(1),
					Unit:       types.StandardUnitCount,
					Timestamp:  aws.Time(time.Now().UTC()),
				}},
			})
			if metricErr != nil {
				logger.Warn("sync metric publish failed", "error", metricErr)
			}
		}
		return nil
	}

	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		lambda.Start(run)
		return
	}

	if err := run(ctx); err != nil {
		logger.Error("sync failed", "error", err)
		os.Exit(1)
	}
}

func resolveCredentials(ctx context.Context, cfg config.Config, awsCfg aws.Config) (string, string, error) {
	token := cfg.MainStoreToken
	brandID := cfg.MainStoreBrandID
	if token != "" && brandID != "" {
		return token, brandID, nil
	}

	client := ssm.NewFromConfig(awsCfg)

	if token == "" {
		out, err := client.GetParameter(ctx, &ssm.GetParameterInput{
			Name:           aws.String(cfg.MainStoreTokenParam),
			WithDecryption: aws.Bool(true),
		})
		if err != nil {
			return "", "", err
		}
		token = aws.ToString(out.Parameter.Value)
	}

	if brandID == "" {
		out, err := client.GetParameter(ctx, &ssm.GetParameterInput{
			Name:           aws.String(cfg.MainStoreBrandIDParam),
			WithDecryption: aws.Bool(false),
		})
		if err != nil {
			return "", "", err
		}
		brandID = aws.ToString(out.Parameter.Value)
	}

	return token, brandID, nil
}
