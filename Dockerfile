FROM golang:1.27.1-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG SERVICE

RUN test -n "$SERVICE" && \
    CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/service "./cmd/${SERVICE}"

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /out/service /app/service
COPY --from=builder /src/docs /app/docs

EXPOSE 8080 8081 8082 50051

ENTRYPOINT ["/app/service"]
