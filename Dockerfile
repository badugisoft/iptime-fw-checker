FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/iptime-fw-checker ./cmd/server

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/iptime-fw-checker /app/iptime-fw-checker
RUN mkdir -p /app/data

EXPOSE 8765

CMD ["/app/iptime-fw-checker"]
