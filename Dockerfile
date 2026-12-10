# syntax=docker/dockerfile:1.7
FROM golang:1.22-alpine AS build
WORKDIR /src

# Cache deps
COPY go.mod go.sum* ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_DATE=unknown
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w \
      -X github.com/jackyng88/nkp-go-dashboard/internal/version.Version=${VERSION} \
      -X github.com/jackyng88/nkp-go-dashboard/internal/version.Commit=${COMMIT} \
      -X github.com/jackyng88/nkp-go-dashboard/internal/version.Date=${BUILD_DATE}" \
      -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/server /app/server
ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/server"]
