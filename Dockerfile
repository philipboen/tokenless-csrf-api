FROM golang:1.25.10-alpine3.23 AS builder

ARG TagVersion=dev

WORKDIR /api

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \ 
    go build \ 
    -ldflags="-s -w -X main.TagVersion=${TagVersion}" \ 
    -o app .

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /api/app /app

USER nonroot:nonroot

ENTRYPOINT ["/app"]
