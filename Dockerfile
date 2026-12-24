FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=build /out/server /app/server
COPY config/docker.yaml /app/config/docker.yaml

ENV CONFIG_PATH=/app/config/docker.yaml

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/app/server"]
