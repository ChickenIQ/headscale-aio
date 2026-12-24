FROM scratch
ARG TARGETARCH

COPY rootfs/etc /etc
COPY --chown=1000:1000 --chmod=755 rootfs/var /var
COPY dist/headscale-aio_linux_$TARGETARCH /headscale-aio

ENV AIO_CONFIG=/var/lib/headscale/config.hujson
ENV AIO_ADDR=0.0.0.0:8080
USER 1000:1000

ENTRYPOINT ["/headscale-aio"]
