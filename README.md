# headscale-aio (W.I.P)

A distribution of [headscale](https://github.com/juanfont/headscale) with an insanely lightweight web UI.

The goal is a simple and functional web UI for headscale with close to 1-click deployment, without the headaches of setting one up.

## Deployment

It runs basically anywhere, so pick your favorite runtime and deploy.

Prebuilt container images are available for amd64 and arm64.

The setup token is printed in the logs, use it for the initial login.

On Fly.io:

```sh
fly launch --from https://github.com/ChickenIQ/headscale-aio
```

Podman:

```sh
podman run -d -p 8080:8080 -v headscale:/var/lib/headscale ghcr.io/chickeniq/headscale-aio
```

## Contributing

headscale-aio is open source and community contributions are welcome. Please read the [guidelines](CONTRIBUTING.md) first.

## License

[MIT](LICENSE). Includes [headscale](https://github.com/juanfont/headscale) (BSD-3-Clause). Not affiliated with the headscale project or Tailscale Inc.
