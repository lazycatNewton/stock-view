FROM golang:1.23-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/stock-view-api ./cmd/api

FROM alpine:3.21

RUN addgroup -S app && adduser -S -G app app

COPY --from=builder /out/stock-view-api /usr/local/bin/stock-view-api

USER app
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/stock-view-api"]
