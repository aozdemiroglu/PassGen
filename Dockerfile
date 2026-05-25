# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY backend/go.mod ./
COPY backend/main.go ./

RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o passgenv01 .

# Production stage
FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/passgenv01 .
COPY frontend/dist ./frontend/dist

EXPOSE 8080

CMD ["./passgenv01"]