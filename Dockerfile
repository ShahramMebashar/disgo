# Disgo image for the in-network performance bench (docs/adr/0006). Default
# build (no disgotest tag), CGO off.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/disgo .

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/disgo /app/disgo
EXPOSE 8000
ENTRYPOINT ["/app/disgo"]
