FROM golang:1.27.3-alpine AS build
WORKDIR /src/control-plane-server
COPY evaluation-engine/go.mod evaluation-engine/go.sum ../evaluation-engine/
COPY shared/go.mod shared/go.sum ../shared/
COPY control-plane-server/go.mod control-plane-server/go.sum ./
RUN go mod download
COPY evaluation-engine ../evaluation-engine
COPY shared ../shared
COPY control-plane-server ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd

FROM alpine:3.24
RUN apk add shadow
RUN adduser -D -H beacon
RUN usermod -a -G 1000 beacon
WORKDIR /app
COPY --from=build /out/server ./
COPY control-plane-server/config-*.yaml ./
USER beacon
ENV API_SERVER_ADDR=0.0.0.0
EXPOSE 9090
CMD ["/app/server"]
