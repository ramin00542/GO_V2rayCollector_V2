# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/v2collector ./cmd/v2collector

FROM alpine:3.25
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 app
WORKDIR /app
COPY --from=build /out/v2collector /usr/local/bin/v2collector
COPY config ./config
COPY web ./web
RUN mkdir -p data output reports archive && chown -R app:app /app
USER app
EXPOSE 8080
# Inside a container the server must bind every interface, so it refuses
# to start without V2C_WEB_TOKEN; pass one at run time.
ENTRYPOINT ["v2collector", "-root", "/app"]
CMD ["web", "-host", "0.0.0.0", "-port", "8080"]
