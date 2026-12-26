# syntax=docker/dockerfile:1

# ---- Stage 1: build the static Go binary ----
FROM golang:1.27-alpine AS build
WORKDIR /src

# Download dependencies first so this layer is reused until module files change
COPY go.mod go.sum* ./
RUN go mod download

# Copy the source and build a static, stripped binary.
# CGO_ENABLED=0 avoids dynamic linking against musl, so the binary runs on a
# bare Alpine image without any Go runtime or libc dependencies.
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/fluenx-server .

# ---- Stage 2: minimal Alpine runtime ----
# Only the compiled binary ends up in the final image: no Go toolchain,
# no source code, no module cache.
FROM alpine
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S app -G app
USER app
WORKDIR /app
COPY --from=build /out/fluenx-server /app/fluenx-server
# HTTP port the server listens on (config "port", defaults to 8090).
# The config file is NOT baked into the image at build time; mount it at
# runtime, e.g.:
#   docker run -v ./config.yaml:/etc/fluenx/config.yaml:ro -p 8090:8090 <image>
EXPOSE 8090
ENTRYPOINT ["/app/fluenx-server"]