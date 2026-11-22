# syntax=docker/dockerfile:1

FROM golang:1.26 AS build
WORKDIR /src
COPY . .
# No separate "go mod download" layer: it would also fetch the golangci-lint
# tool tree. The cache mounts keep repeat builds fast instead.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/halufka ./cmd/halufka

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/halufka /halufka
EXPOSE 8080
# No HEALTHCHECK: distroless has no shell, so compose runs
# ["CMD", "/halufka", "healthcheck"].
ENTRYPOINT ["/halufka"]
CMD ["serve"]
