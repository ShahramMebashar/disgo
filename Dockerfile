# Disgo image for the in-network performance bench (docs/adr/0006). Default
# build (no disgotest tag), CGO off. TAGS=disgotest builds the test build for
# `cmd/bench -db-time` profiling runs only; the gate refuses that image.
# Base images are pinned by digest. To update: `docker pull golang:1.27`, then
# `docker inspect --format '{{index .RepoDigests 0}}' golang:1.27` (same for the
# distroless static:nonroot image) and paste the new digest.
FROM golang:1.27@sha256:6c84d962396dfb090cedb41e7ec9e9f979888641bb159a317a2bcb11c4f99bd5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG DISGO_COMMIT
ARG TAGS=""
RUN test -n "$DISGO_COMMIT" && CGO_ENABLED=0 go build -trimpath -tags "$TAGS" -ldflags "-X app/buildinfo.Commit=$DISGO_COMMIT" -o /out/disgo .

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
# The bench refuses an image whose revision differs from the commit it records.
ARG DISGO_COMMIT=unknown
ARG TAGS=""
LABEL org.opencontainers.image.revision=$DISGO_COMMIT
LABEL app.disgo.tags=$TAGS
WORKDIR /app
COPY --from=build /out/disgo /app/disgo
EXPOSE 8000
ENTRYPOINT ["/app/disgo"]
