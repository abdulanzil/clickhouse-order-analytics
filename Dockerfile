FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/api ./cmd/api
RUN CGO_ENABLED=0 go build -o /bin/bootstrap ./cmd/bootstrap

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /bin/api /bin/api
COPY --from=builder /bin/bootstrap /bin/bootstrap
COPY migrations ./migrations
CMD ["/bin/api"]
