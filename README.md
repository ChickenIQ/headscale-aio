# headscale-aio (W.I.P)

A distribution of [headscale](https://github.com/juanfont/headscale) with an insanely lightweight web UI.

The goal is a simple and functional web UI for headscale with close to 1-click deployment, without the headaches of setting one up.

## Deployment

It runs basically anywhere, so pick your favorite runtime and deploy.

Prebuilt binaries and container images for amd64 and arm64 are published with every [release](https://github.com/ChickenIQ/headscale-aio/releases). Use the `unstable` image tag for unstable builds.

The setup token is printed in the logs, use it for the initial login.

On Fly.io:

```sh
fly launch --copy-config --into "$(mktemp -d)" --from https://github.com/ChickenIQ/headscale-aio --name <name>
```

Docker, with HTTPS from Caddy:

```sh
curl -O https://raw.githubusercontent.com/ChickenIQ/headscale-aio/main/compose.yaml
echo DOMAIN=headscale.example.com > .env
docker compose up -d
```

## Updating

On Fly.io:

```sh
fly deploy -a <name> --image ghcr.io/chickeniq/headscale-aio
```

Docker:

```sh
docker compose pull && docker compose up -d
```

## Contributing

headscale-aio is open source and community contributions are welcome. Please read the [guidelines](CONTRIBUTING.md) first.

## License

[MIT](LICENSE). Includes [headscale](https://github.com/juanfont/headscale) (BSD-3-Clause). Not affiliated with the headscale project or Tailscale Inc.
