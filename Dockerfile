FROM golang:1.25-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /ordersystem ./cmd/ordersystem

FROM alpine:3.20

WORKDIR /app

COPY --from=build /ordersystem ./ordersystem
COPY migrations ./migrations

EXPOSE 8000 50051 8080

ENTRYPOINT ["./ordersystem"]
