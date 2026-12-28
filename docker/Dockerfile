FROM golang:1.27.5-alpine AS builder
RUN apk upgrade --no-cache
WORKDIR /app
COPY go.* .
RUN go mod download
COPY . .
RUN go build -o main .
 
FROM alpine:latest
RUN apk upgrade --no-cache
RUN addgroup -S -g 10001 app_user && adduser -S -D -H -u 10001 -G app_user app_user
WORKDIR /app
COPY --from=builder /app/main .
EXPOSE 8080
USER 10001:10001
 
CMD ["./main"]
