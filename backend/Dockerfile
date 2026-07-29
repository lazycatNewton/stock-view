FROM registry.lazycatnewton.online/stock-view/base/golang@sha256:a7ecaac5efda22510d8c903bdc6b19026543f1eac3317d47363680df22161bd8 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/stock-view-api ./cmd/api

FROM registry.lazycatnewton.online/stock-view/base/alpine@sha256:f27cad9117495d32d067133afff942cb2dc745dfe9163e949f6bfe8a6a245339

RUN addgroup -S app && adduser -S -G app app

COPY --from=builder /out/stock-view-api /usr/local/bin/stock-view-api

USER app
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/stock-view-api"]
