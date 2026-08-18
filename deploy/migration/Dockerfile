FROM golang:1.26-alpine
RUN go install github.com/pressly/goose/v3/cmd/goose@latest
WORKDIR /migrations
ENTRYPOINT ["goose"]