package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"test-unigroup-products/config"
	"test-unigroup-products/internal/application"
	"test-unigroup-products/internal/infrastructure/outbox"
	productpostgres "test-unigroup-products/internal/infrastructure/postgres"
	productsqs "test-unigroup-products/internal/infrastructure/sqs"
	producthttp "test-unigroup-products/internal/transport/http"
	"test-unigroup-products/pkg/postgres"
	"test-unigroup-products/pkg/sqs"
	"time"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := postgres.NewPostgresDB(postgres.Config{
		Host:            cfg.Postgres.Host,
		Port:            cfg.Postgres.Port,
		Username:        cfg.Postgres.Username,
		Password:        cfg.Postgres.Password,
		Database:        cfg.Postgres.DBName,
		SSLMode:         cfg.Postgres.SSLMode,
		MaxOpenConns:    cfg.Postgres.MaxOpenConns,
		MaxIdleConns:    cfg.Postgres.MaxIdleConns,
		ConnMaxLifetime: cfg.Postgres.ConnMaxLifetime,
		ConnMaxIdleTime: cfg.Postgres.ConnMaxIdleTime,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	sqsClient, err := sqs.NewSQSClient(sqs.Config{
		AWSRegion:          cfg.SQS.AWSRegion,
		AWSAccessKeyID:     cfg.SQS.AWSAccessKeyID,
		AWSSecretAccessKey: cfg.SQS.AWSSecretAccessKey,
		AWSEndpoint:        cfg.SQS.AWSEndpoint,
	})
	if err != nil {
		log.Fatal(err)
	}

	queueUrl, err := sqs.GetQueueUrl(context.Background(), sqsClient, cfg.SQS.SQSQueueName)
	if err != nil {
		log.Fatal(err)
	}

	uow := postgres.NewUOW(db)
	prodRepo := productpostgres.NewProductRepo(db)
	eventRepo := productpostgres.NewEventRepo(db)
	publisher := productsqs.NewPublisher(sqsClient, queueUrl)
	poller := outbox.NewPoller(eventRepo, publisher, uow, cfg.Server.EventPollInterval, cfg.Server.EventPollBatchSize)
	service := application.NewService(prodRepo, eventRepo, uow)
	service = application.NewMetricsService(service)
	handler := producthttp.NewHandler(service)
	router := producthttp.NewRouter(handler)

	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		poller.Run(ctx)
	}()

	srv := http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown: %v", err)
	}

	cancel()
	wg.Wait()
}
