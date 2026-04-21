package sqs

import (
	"context"
	"encoding/json"
	"fmt"
	"test-unigroup-products/internal/domain"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/google/uuid"
)

type publisher struct {
	client   *sqs.Client
	queueURL string
}

type sqsMessage struct {
	EventType string    `json:"eventType"`
	ProductID uuid.UUID `json:"productId"`
	Name      string    `json:"name"`
	Timestamp time.Time `json:"timestamp"`
}

func NewPublisher(client *sqs.Client, queueURL string) domain.Publisher {
	return &publisher{client: client, queueURL: queueURL}
}

func (p *publisher) Publish(ctx context.Context, event *domain.Event) error {
	msg := sqsMessage{
		EventType: string(event.EventType),
		ProductID: event.ProductID,
		Name:      event.Name,
		Timestamp: event.CreatedAt,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	_, err = p.client.SendMessage(ctx, &sqs.SendMessageInput{
		MessageBody:            aws.String(string(body)),
		QueueUrl:               aws.String(p.queueURL),
		MessageGroupId:         aws.String(string(event.EventType)),
		MessageDeduplicationId: aws.String(event.ID.String()),
	})
	if err != nil {
		return fmt.Errorf("send sqs message: %w", err)
	}
	return nil
}
