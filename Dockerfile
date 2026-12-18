FROM golang:1.27.5-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
COPY internal/ ./internal/

RUN CGO_ENABLED=0 go build -trimpath -o /out/freeagent-mcp . \
    && mkdir -p /out/cache

FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=build /out/freeagent-mcp /usr/local/bin/freeagent-mcp
COPY --from=build --chown=10001:10001 /out/cache /cache

ENV MCP_HTTP_ADDR=:8080
ENV XDG_CACHE_HOME=/cache

EXPOSE 8080

USER 10001:10001

ENTRYPOINT ["/usr/local/bin/freeagent-mcp"]