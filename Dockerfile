FROM golang:1.27.4-alpine AS build

RUN apk add --no-cache ca-certificates
ENV CGO_ENABLED=0
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go run github.com/a-h/templ/cmd/templ@$(go list -m -f '{{.Version}}' github.com/a-h/templ) generate
RUN go build -trimpath -ldflags="-s -w" -o /out/headscale-aio ./cmd/app
RUN mkdir -p /out/lib /out/run

FROM scratch

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/headscale-aio /headscale-aio
COPY --from=build --chown=1000:1000 /out/lib /var/lib/headscale
COPY --from=build --chown=1000:1000 /out/run /var/run/headscale

USER 1000:1000
ENV HS_CONFIG=/var/lib/headscale/config.hujson
ENV HS_ADDR=0.0.0.0:8080

ENTRYPOINT ["/headscale-aio"]
