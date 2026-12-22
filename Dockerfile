FROM nixos/nix AS build

WORKDIR /src
COPY . .
RUN nix --extra-experimental-features "nix-command flakes" build .#default
RUN mkdir -p /out/lib /out/run && cp result/bin/app /out/headscale-aio

FROM scratch

COPY --from=build /etc/ssl/certs/ca-bundle.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build --chown=1000:1000 /out/lib /var/lib/headscale
COPY --from=build --chown=1000:1000 /out/run /var/run/headscale
COPY --from=build /out/headscale-aio /headscale-aio

ENV HS_CONFIG=/var/lib/headscale/config.hujson
ENV HS_ADDR=0.0.0.0:8080
USER 1000:1000

ENTRYPOINT ["/headscale-aio"]
