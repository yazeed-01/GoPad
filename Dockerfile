# Build-only image for reproducible Linux binary.
# Run the app natively; do not use this to run GoPad in a container.
FROM golang:1.22-bookworm AS go
WORKDIR /app

# Install Node.js (LTS) for frontend build
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    nodejs \
    npm \
    && rm -rf /var/lib/apt/lists/*

# Copy project
COPY go.mod go.sum ./
COPY frontend/ ./frontend/
COPY internal/ ./internal/
COPY main.go wails.json ./

# Build frontend
RUN cd frontend && npm install && npm run build && cd ..

# Build Go binary (Wails build tags)
RUN go build -tags "desktop,production" -o GoPad .

# Output stage: binary is in /app; copy to /out when container runs (mount -v host/out:/out)
FROM debian:bookworm-slim
COPY --from=go /app/GoPad /app/GoPad
RUN mkdir -p /out
# When run with: docker run --rm -v "$(pwd)/out:/out" gopad-build
CMD ["cp", "/app/GoPad", "/out/GoPad"]
