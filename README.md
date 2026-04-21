# test-unigroup

Products and Notifications microservices connected via SQS (LocalStack).

## Services

| Service       | Port | Description                      |
|---------------|------|----------------------------------|
| products | 8080 | REST API for product management |
| notifications | — | SQS consumer, logs product events |
| postgres | 5432 | Database for products |
| localstack | 4566 | Local AWS (SQS) |
| prometheus | 9090 | Metrics |

## Setup

```bash
make init   # copy .env.example to .env
make up     # start all services
```

## API

**Create product**
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"name": "product name", "price": 9.99}'
```

**List products**
```bash
curl http://localhost:8080/api/v1/products
```

**Delete product**
```bash
curl -X DELETE http://localhost:8080/api/v1/products/{id}
```

**Metrics**
```bash
curl http://localhost:8080/metrics
```

## Other commands

```bash
make down              # stop all services
make migrations-up     # run migrations
make migrations-down   # rollback last migration
```