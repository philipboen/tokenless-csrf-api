FROM dhi.io/golang:1.25.12-alpine3.24@sha256:36ee59ff35c73990722828b411c54dce6b6791e098f7aa1d8ded2387d3e7bcb5 AS builder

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
