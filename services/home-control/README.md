# Home Control

A one-tap YouTube on/off switch for non-technical family members, backed by
[AdGuard Home](https://github.com/AdguardTeam/AdGuardHome). Written in Go using
only the standard library.

AdGuard Home can already block YouTube per client on a schedule. This app answers
the other question: "can we turn it off right now?" without giving anyone access
to the admin dashboard.

> **No authentication.** Anyone who can reach port 8080 can block or unblock
> devices and add new ones. Run it on a trusted LAN only. Do not expose it to the
> internet.

## How it works

```mermaid
flowchart LR
    Phone[Phone browser] -->|HTTP :8080| App[Home Control]
    App -->|Basic auth, /control/clients| AG[AdGuard Home]
    App --> State[(data/devices.json)]
```

On each tap the app reads the client from AdGuard, adds or removes `youtube` in
its blocked services, sends the **whole client object** back, and only then saves
the local state.

## Quick start

You need AdGuard Home with at least one persistent client (Settings, Client
settings), and Docker with Compose.

```bash
cp .env.example .env
```

Set `ADGUARD_URL`, `ADGUARD_USERNAME` and `ADGUARD_PASSWORD` in `.env`, then:

```bash
docker compose up -d --build
```

Open `http://<host>:8080` and add a device from the list of AdGuard clients.

To run without Docker:

```bash
set -a; source .env; set +a; go run .
```

## API

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/devices` | Devices managed by the app |
| GET | `/api/devices/available` | AdGuard clients that can be added |
| POST | `/api/devices` | Add a client: `{"id": "<AdGuard client name>"}` |
| POST | `/api/devices/{id}/youtube/{block\|unblock}` | Toggle YouTube |

A failed AdGuard call returns `502`, and the local state is left unchanged.

## Gotchas

- `POST /control/clients/update` replaces the client, so send every field back.
  Fields missing from the structs in `models.go` can be reset.
- Toggling sets `use_global_blocked_services=false`, so that client **stops
  inheriting your global blocked-services list**.
- The device ID is the AdGuard client name. Renaming a client in AdGuard breaks
  the link.

## Known limitations

- No login.
- AdGuard requests use `http.DefaultClient`, which has no timeout.
- Two simultaneous taps can race on the read-modify-write.
- `devices.json` can drift if you change the client in AdGuard directly, and it
  is not written atomically.
- The container runs as root on an unpinned `alpine:latest`.
