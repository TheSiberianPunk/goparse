FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE
RUN go build -o /bin/svc ./cmd/${SERVICE}

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /bin/svc /app/svc
COPY api/swagger /app/api/swagger
ENTRYPOINT ["/app/svc"]