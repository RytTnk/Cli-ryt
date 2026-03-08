FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go build -o mock-api .

FROM alpine:3.19
RUN apk add --no-cache wget
COPY --from=builder /app/mock-api /usr/local/bin/mock-api
EXPOSE 9200
CMD ["mock-api"]
