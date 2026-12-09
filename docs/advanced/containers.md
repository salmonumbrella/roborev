---
title: Container Image
description: Run the Roborev daemon and browser UI from the release container image
---

Roborev releases include a container image, `ghcr.io/kenn-io/roborev`, for
`linux/amd64` and `linux/arm64`. It runs the daemon in the foreground and serves
the [browser UI](../web-ui.md) to a reverse proxy, such as the proxy container
of Docker Compose or Umbrel.

## What the Image Contains

- The `roborev` binary with the embedded browser application, built from the
    release tag.
- `git`, which the daemon runs for every review.
- No review agents. Codex, Claude Code, and the other
    [supported agents](../agents/index.md) are not installed. Build a derived
    image that adds the agents you use, or use the image only to browse an
    existing review history.

The image runs `roborev daemon run` as UID and GID `1000`. `HOME` and
`ROBOREV_DATA_DIR` are both `/data`, so the database, logs, and
`/data/config.toml` live there. `roborev update` refuses to replace the binary;
upgrade by pulling a newer image.

## Configure the Browser Listener

The daemon reads `/data/config.toml`. Without one, the browser listener binds
loopback inside the container and nothing outside can reach it. To serve the UI
to a proxy in another container, enable the
[proxy listener](../web-ui.md#reverse-proxy-in-another-container) and give it a
browser token:

```toml
[web]
enabled = true
listen = "0.0.0.0:7374"
proxy_listener = true
auth_token_file = "/run/secrets/roborev-web-token"
```

Generate the token with:

```bash
openssl rand -base64 32 | tr '+/' '-_' | tr -d '='
```

The token file must be readable by UID `1000`. The daemon refuses to start with
`proxy_listener` but no token, `auth_token_file`, or `auth_key`.

## Run the Container

Keep `/data` on a volume so reviews and settings survive restarts and upgrades:

```bash
docker run -d --name roborev \
  -v roborev-data:/data \
  -v "$PWD/config.toml:/data/config.toml" \
  -v "$PWD/web-token:/run/secrets/roborev-web-token:ro" \
  -p 127.0.0.1:7374:7374 \
  ghcr.io/kenn-io/roborev:<version>
```

Publish the browser port only to the proxy's network or to loopback, never to
the internet. The daemon's CLI API stays on loopback inside the container; run
CLI commands there:

```bash
docker exec roborev roborev status
```

Repositories to review must be mounted into the container at the paths the
daemon records for them.
