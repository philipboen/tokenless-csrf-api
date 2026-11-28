FROM dhi.io/golang:1.27.4-alpine3.24@sha256:924f4689d70be1c12194a17194575396852d965e20aa06b379f4dd5ac0b572a4 AS builder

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
