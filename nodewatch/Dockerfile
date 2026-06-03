# ---- build stage ----
FROM golang:1.22-alpine AS build
WORKDIR /src

# Cache dependencies first for faster rebuilds.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bin/nodewatch ./cmd/nodewatch

# ---- runtime stage ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /bin/nodewatch /usr/local/bin/nodewatch
COPY config.example.yaml /etc/nodewatch/config.yaml
EXPOSE 2112
ENTRYPOINT ["nodewatch", "-config", "/etc/nodewatch/config.yaml"]
