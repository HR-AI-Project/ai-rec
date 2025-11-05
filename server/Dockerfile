FROM golang:1.21 AS builder

WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o auth ./cmd/server

FROM alpine:3.19

RUN addgroup -S auth && adduser -S auth -G auth

WORKDIR /home/auth

COPY --from=builder /workspace/auth /usr/local/bin/auth

EXPOSE 8080

USER auth

ENTRYPOINT ["/usr/local/bin/auth"]
