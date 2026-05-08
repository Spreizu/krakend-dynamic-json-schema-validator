FROM golang:1.25.3 AS builder

# Clone KrakenD CE and pin lura v2.14.1
WORKDIR /krakend-src
RUN git clone --depth 1 https://github.com/krakendio/krakend-ce.git . && \
    go mod edit -replace github.com/luraproject/lura/v2=github.com/luraproject/lura/v2@v2.14.1 && \
    go mod tidy

# Add plugin-specific dependency into the same module
RUN go get github.com/santhosh-tekuri/jsonschema/v6@v6.0.2 && go mod tidy

# Build KrakenD CE
RUN CGO_ENABLED=1 go build -o /out/krakend ./cmd/krakend-ce

# Build the plugin against the exact same dependency tree
COPY main.go fetcher.go cache.go validator.go ./plugin-validator/
RUN CGO_ENABLED=1 go build -buildmode=plugin -o /out/krakend-json-schema-validator.so ./plugin-validator/

# Runtime
FROM debian:bookworm-slim
RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/*
COPY --from=builder /out/krakend-json-schema-validator.so /app/
COPY --from=builder /out/krakend /usr/local/bin/
WORKDIR /app
EXPOSE 8080
CMD ["krakend", "run", "-d", "-c", "krakend.docker.json"]
