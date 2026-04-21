package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"test-unigroup-notifications/config"
	"test-unigroup-notifications/internal/consumer"
	"test-unigroup-notifications/pkg/sqs"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	sqsClient, err := sqs.NewSQSClient(sqs.Config{
		AWSRegion:          cfg.SQS.AWSRegion,
		AWSAccessKeyID:     cfg.SQS.AWSAccessKeyID,
		AWSSecretAccessKey: cfg.SQS.AWSSecretAccessKey,
		AWSEndpoint:        cfg.SQS.AWSEndpoint,
	})
	if err != nil {
		log.Fatal(err)
	}

	queueURL, err := sqs.GetQueueUrl(context.Background(), sqsClient, cfg.SQS.SQSQueueName)
	if err != nil {
		log.Fatal(err)
	}

	c := consumer.NewConsumer(sqsClient, queueURL)

	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		c.Run(ctx)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	cancel()
	wg.Wait()
}
