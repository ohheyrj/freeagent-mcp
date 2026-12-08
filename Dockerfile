FROM golang:1.27.4-alpine AS build
WORKDIR /app
COPY go.mod /app/
COPY go.sum /app/
RUN go mod download
COPY *.go ./
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -o /out/freeagent-mcp .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates \
    && mkdir -p /cache \
    && chown 10001:10001 /cache

COPY --from=build /out/freeagent-mcp /usr/local/bin/freeagent-mcp

ENV MCP_HTTP_ADDR=:8080
ENV XDG_CACHE_HOME=/cache
EXPOSE 8080

USER 10001:10001
ENTRYPOINT ["/usr/local/bin/freeagent-mcp"]
