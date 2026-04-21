FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-w -s" -trimpath -o /app/server ./cmd/main.go

FROM scratch

WORKDIR /
COPY --from=builder /app/server /server
COPY --from=builder /app/config.yaml /config.yaml
USER 65534

ENTRYPOINT ["/server"]