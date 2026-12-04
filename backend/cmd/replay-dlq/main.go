package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/platform/config"
)

func main() {
	queueURL := flag.String("queue", os.Getenv("PAYMENT_QUEUE_URL"), "destination SQS queue URL")
	dlqURL := flag.String("dlq", os.Getenv("PAYMENT_DLQ_URL"), "source DLQ URL")
	limit := flag.Int("limit", 100, "maximum messages to replay")
	dryRun := flag.Bool("dry-run", false, "list messages without moving them")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if *queueURL == "" || *dlqURL == "" {
		logger.Error("missing queue urls", "queue", *queueURL != "", "dlq", *dlqURL != "")
		os.Exit(1)
	}

	cfg := config.Load()
	ctx := context.Background()
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.AWSRegion))
	if err != nil {
		logger.Error("load aws config", "error", err)
		os.Exit(1)
	}

	client := sqs.NewFromConfig(awsCfg)
	replayed := 0

	for replayed < *limit {
		out, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:              dlqURL,
			MaxNumberOfMessages:   10,
			VisibilityTimeout:     30,
			WaitTimeSeconds:       0,
			MessageAttributeNames: []string{"All"},
		})
		if err != nil {
			logger.Error("receive dlq message", "error", err)
			os.Exit(1)
		}
		if len(out.Messages) == 0 {
			break
		}

		for _, message := range out.Messages {
			if replayed >= *limit {
				break
			}
			body := aws.ToString(message.Body)
			logger.Info("replay.message", "message_id", aws.ToString(message.MessageId), "dry_run", *dryRun, "body", body)
			if *dryRun {
				replayed++
				continue
			}

			if _, err := client.SendMessage(ctx, &sqs.SendMessageInput{
				QueueUrl:          queueURL,
				MessageBody:       message.Body,
				MessageAttributes: message.MessageAttributes,
			}); err != nil {
				logger.Error("send message", "message_id", aws.ToString(message.MessageId), "error", err)
				continue
			}

			if _, err := client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
				QueueUrl:      dlqURL,
				ReceiptHandle: message.ReceiptHandle,
			}); err != nil {
				logger.Error("delete dlq message", "message_id", aws.ToString(message.MessageId), "error", err)
				continue
			}
			replayed++
		}
	}

	logger.Info("replay.completed", "replayed", replayed, "dry_run", *dryRun)
}
