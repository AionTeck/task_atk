FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o service ./cmd/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/service .
RUN chmod +x ./service
ARG TASK_SERVICE_HTTP_PORT
EXPOSE ${TASK_SERVICE_HTTP_PORT}
CMD ["./service"]