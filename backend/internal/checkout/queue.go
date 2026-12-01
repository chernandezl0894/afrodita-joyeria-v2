package checkout

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// PaymentConfirmationMessage is queued after a successful charge so the main
// store confirmation can be retried independently of the customer request.
type PaymentConfirmationMessage struct {
	OrderID    string `json:"orderId"`
	OrderToken string `json:"orderToken"`
	ChargeID   string `json:"chargeId"`
	PaidAt     string `json:"paidAt"`
}

// Queue enqueues post-payment work.
type Queue interface {
	EnqueuePaymentConfirmation(ctx context.Context, message PaymentConfirmationMessage) error
}

// SQSQueue is the production implementation of Queue.
type SQSQueue struct {
	client   *sqs.Client
	queueURL string
}

// NewSQSQueue creates an SQS-backed queue.
func NewSQSQueue(client *sqs.Client, queueURL string) *SQSQueue {
	return &SQSQueue{client: client, queueURL: queueURL}
}

// EnqueuePaymentConfirmation publishes a payment confirmation message.
func (q *SQSQueue) EnqueuePaymentConfirmation(ctx context.Context, message PaymentConfirmationMessage) error {
	if q == nil || q.client == nil || q.queueURL == "" {
		return fmt.Errorf("checkout: queue is not configured")
	}

	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("checkout: encode queue message: %w", err)
	}

	_, err = q.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(q.queueURL),
		MessageBody: aws.String(string(body)),
	})
	if err != nil {
		return fmt.Errorf("checkout: send queue message: %w", err)
	}
	return nil
}
