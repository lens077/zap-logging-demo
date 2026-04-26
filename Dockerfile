FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go mod init app && go get go.uber.org/zap && go build -o myapp main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/myapp .
CMD ["./myapp"]
