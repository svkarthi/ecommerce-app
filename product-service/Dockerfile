FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o product-service ./cmd

FROM gcr.io/distroless/static-debian12
COPY --from=builder /app/product-service /product-service
ENTRYPOINT ["/product-service"]
