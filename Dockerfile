# Use the official Golang image as a build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum if they exist, then download dependencies
# Since we are creating a simple one-file app, we'll initialize modules here
RUN go mod init user-management-backend && go get github.com/lib/pq

COPY . .

RUN go build -o main .

# Use a minimal alpine image for the final stage
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]
