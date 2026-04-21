FROM golang:1.24-alpine AS builder

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=1 GOOS=linux go build -o /server cmd/server/main.go

FROM alpine:latest
RUN apk add --no-cache ca-certificates sqlite-libs
COPY --from=builder /server /server
EXPOSE 8080
CMD ["/server"]
