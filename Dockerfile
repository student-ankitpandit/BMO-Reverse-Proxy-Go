FROM golang:1.27.0-alpine AS build

WORKDIR /src

COPY go.mod ./go.mod
COPY go.sum ./go.sum

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api ./cmd/api

FROM alpine:3.24

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=build /app/api ./api

ENV PORT=8080
EXPOSE 8080

CMD ["./reverse-proxy"]