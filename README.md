<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://www.wiredoor.net/images/wiredoor-large-dark.svg">
    <img src="https://www.wiredoor.net/images/wiredoor-large-light.svg" alt="Wiredoor logo" height="80" />
  </picture>
</p>

<p align="center">
  <strong>Expose private services securely through reverse VPN tunnel powered by WireGuard and NGINX.</strong>
</p>

<h4 align="center">
  <a href="https://www.wiredoor.net/docs">Documentation</a>
  <span> • </span>
  <a href="https://github.com/wiredoor/wiredoor">Wiredoor Server</a>
  <span> • </span>
  <a href="https://charts.wiredoor.net">Helm Charts</a>
</h4>


<div align="center">

  [![CI Status](https://github.com/wiredoor/wiredoor-cli/actions/workflows/release.yml/badge.svg)](https://github.com/wiredoor/wiredoor-cli/actions)
  [![Server Release](https://img.shields.io/github/v/release/wiredoor/wiredoor?label=Wiredoor)](https://github.com/wiredoor/wiredoor/releases)
  [![Docker](https://img.shields.io/docker/pulls/wiredoor/wiredoor-cli?label=Docker+Pulls&color=blue)](https://hub.docker.com/r/wiredoor/wiredoor-cli)
  [![License](https://img.shields.io/github/license/wiredoor/wiredoor-cli?label=Lic)](https://raw.githubusercontent.com/wiredoor/wiredoor-cli/main/LICENSE)

</div>

---

# Wiredoor CLI Command Reference

[Wiredoor CLI](https://github.com/wiredoor/wiredoor-cli)  is the command-line interface for interacting with the Wiredoor platform. 
It provides a simple and secure way to register nodes, expose services, and manage connectivity directly from the terminal.

It allows you to:

- Easily connect to new node in Wiredoor using admin credentials.
- Quickly connect a private machine to the Wiredoor network without complex configuration.
- Expose HTTP or TCP services running on your local/private network with just one command.
- Enable or disable services on the fly
- Check VPN status and connection logs
- Automate service exposure on boot
- Authenticate via token-based access

This CLI is especially useful for nodes running in headless environments (e.g., servers, containers, Raspberry Pi, etc.).

## Installation

You can use the auto-installer:

```bash
curl -s https://www.wiredoor.net/install-wiredoor-cli.sh | sh
```

Or download a package from [GitHub Releases](https://github.com/wiredoor/wiredoor-cli/releases).

## Server certificate verification

Wiredoor requires a direct HTTPS URL and verifies the certificate and hostname
using the system trust store by default. API redirects are rejected.

If your server uses a self-signed certificate, run `wiredoor login` or
`wiredoor connect` as usual in a terminal. Before sending credentials, Wiredoor
asks whether you trust the certificate (Trust On First Use, or TOFU). Verify
the displayed SHA-256 fingerprint with your server administrator before accepting.
Wiredoor remembers one certificate, bound to its host and port. Accepting a
self-signed certificate for another server replaces the previous one.

If the saved certificate changes, automatic connections stop. Run
`wiredoor connect` in a terminal and verify the change before accepting.

For unattended setup, use `wiredoor connect --insecure` or set
`WIREDOOR_INSECURE=true` in Docker. This accepts the first self-signed
certificate without prompting. Use it only on a trusted network because an
impostor could receive your token on first contact. Persist `/etc/wiredoor`
across container replacements to keep the saved fingerprint.

## Command reference

### Login and Create Node

The fastest way to onboard a new system as a node. Authenticate with a Wiredoor server using admin credentials and register this node via interactive prompts.

```bash
wiredoor login --url https://your-wiredoor-instance-or-ip
```

- Prompts for your admin credentials (email/password)
- Prompts you to assign a name to the node. Defaults to the machine’s hostname.
- Prompts you if you want to make this a gateway.
- Network configuration for gateway and traffic.

This command retrieves and saves the node’s token to `/etc/wiredoor/config.ini` and connect to wiredoor server.

### Connect to Wiredoor Node

Establish a VPN connection using saved or provided credentials.

```bash
wiredoor connect
wiredoor connect --url=https://wiredoor.example.com --token=ABC123
```

- Uses `/etc/wiredoor/config.ini` by default
- Optionally override `--url` and `--token`

### Wiredoor config

Write the server URL and token to the config file without connecting.

```bash
wiredoor config --url=https://wiredoor.example.com --token=ABC123
```

- Saves config to `/etc/wiredoor/config.ini`
- Does **not** start the connection

### Wiredoor Expose HTTP Service

Expose a local HTTP service via Wiredoor.

```bash
wiredoor http my-website --domain website.com --port 3000
```

Optional flags:

- `--path /ui` (default: /)
- `--proto https` (default: http)
- `--backendHost` (useful if acting as a gateway)
- `--allow` / `--block` for IP access control

### Wiredoor Expose TCP Service

Expose a generic TCP/UDP service via wiredoor available port.

```bash
wiredoor tcp ssh-access --port 22
wiredoor tcp redis --port 6379 --ssl --allowedIps 192.168.0.0/24
```

Optional flags:

- `--proto tcp|udp` (default: `tcp`)
- `--ssl` wrap in TLS
- `--backendHost` (useful if acting as a gateway)
- `--allow` / `--block` for IP access control

### Wiredoor Status

View current VPN and service status.

```bash
wiredoor status
wiredoor status --health
wiredoor status --watch --interval 10
```

Flags:

- `--health`: Health check (exit 0/1)
- `--watch`: Continuous monitoring
- `--interval`: Poll interval (default: 5s)

### Wiredoor disable

Temporarily disable an exposed service by name.

```bash
wiredoor disable http my-website
wiredoor disable tcp db-access
```

- Blocks public access
- Use `wiredoor enable` to restore

### Wiredoor enable

Re-enable a previously disabled service.

```bash
wiredoor enable http my-website
wiredoor enable tcp db-access
```

- Restores service availability
- Requires existing configuration

### Wiredoor disconnect

Stop the active VPN tunnel and disable all services (temporarily).

```bash
wiredoor disconnect
```

- Does **not** delete the node configuration
- Use before maintenance or to restart

## Systemd service

If installed via package, Wiredoor includes a `systemd` service that runs a health-check in background to ensure persistent connectivity:

- Reconnects automatically if connection drops
- Verifies service exposure health every 15 seconds
- Ideal for long-running nodes and production servers

To run wiredoor service start and enable `wiredoor.service`:

Systemd based systems:

```bash
sudo systemctl enable wiredoor
sudo systemctl start wiredoor
```

OpenRC based systems (Alpine Linux):

```bash
chmod +x /etc/init.d/wiredoor
rc-update add wiredoor
rc-service wiredoor start
```

**This keeps the node online across reboots and network changes.**
