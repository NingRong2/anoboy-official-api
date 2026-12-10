FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 1001 apiuser
WORKDIR /app
COPY --from=builder /out/server /app/server
COPY openapi.yaml /app/openapi.yaml
USER apiuser
EXPOSE 8085
ENTRYPOINT ["/app/server"]