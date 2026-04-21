FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-w -s" -trimpath -o /app/consumer ./cmd/main.go

FROM scratch

COPY --from=builder /app/consumer /consumer
USER 65534

ENTRYPOINT ["/consumer"]