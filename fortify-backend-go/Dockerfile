# Fortify Go backend — multi-stage build.
# modernc.org/sqlite is pure Go, so CGO can stay off and the final image is a
# single static binary on distroless (no libc, tiny, nothing to exploit).
FROM golang:1.27 AS build
WORKDIR /src

# Cache deps separately from source so code edits don't re-download modules.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /fortify ./cmd/server

FROM gcr.io/distroless/static-debian12
COPY --from=build /fortify /fortify
# DB lives in a mounted dir (named volume in compose), same as the Python image.
ENV FORTIFY_DB_PATH=/app/data/fortify.db
EXPOSE 8500
ENTRYPOINT ["/fortify"]
