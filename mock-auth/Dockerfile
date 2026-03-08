FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go build -o mock-auth .

FROM alpine:3.19
RUN apk add --no-cache wget
COPY --from=builder /app/mock-auth /usr/local/bin/mock-auth
EXPOSE 9100
CMD ["mock-auth"]
