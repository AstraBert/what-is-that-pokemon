# Stage 1: Build Rust data processor and populate database
FROM rust:1 AS data-builder
WORKDIR /app
COPY ./data-processing ./data-processing
COPY ./data ./data
COPY ./migrations ./migrations
RUN cargo install sqlx-cli
ENV DATABASE_URL=sqlite:pokemon.db
RUN sqlx database create && sqlx migrate run
WORKDIR /app/data-processing
RUN cargo build --release
WORKDIR /app
RUN ./data-processing/target/release/data-processing \
    --jsonl data/pokemondb_data.jsonl \
    --db pokemon.db

# Stage 2: Build Go server
FROM golang:1.24-bookworm AS go-builder
WORKDIR /build
COPY --from=data-builder /app/migrations ./migrations
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN go build -tags netgo -ldflags '-s -w' -o server

# Stage 3: Final runtime image
FROM debian:bookworm-slim
WORKDIR /app

RUN apt-get update && \
    apt-get install -y ca-certificates sqlite3 && \
    rm -rf /var/lib/apt/lists/*

COPY --from=data-builder /app/pokemon.db /app/pokemon.db
COPY --from=data-builder /app/migrations /app/
COPY --from=go-builder /build/server /app/server
COPY ./static /app/static
COPY ./index.html /app/index.html

EXPOSE 4000
CMD ["./server"]