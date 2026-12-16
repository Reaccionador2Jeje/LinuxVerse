# LinuxVerse

**A Linux runtime ecosystem for collaborating platforms and services.**

LinuxVerse coordinates independent Linux environments and lets applications and services discover them through one consistent interface. It is designed to work with execution backends instead of replacing virtualization or container engines.

## Project status

LinuxVerse is in early development. The Core includes a local environment registry, a provider contract, and **LinuxVerse Home**, an initial graphical dashboard. Provider execution and machine lifecycle operations are not implemented yet.

## Components

- **LinuxVerse Core** — coordinates environments and provider integrations.
- **LinuxVerse Home** — local graphical dashboard for people who do not want to use a terminal.
- **LinuxVerse CLI** — command-line interface for technical users.
- **Verse Nodes** — represent execution hosts (planned).
- **Verse Bridge** — service and environment communication (planned).
- **VerseFS** — shared-file abstraction (planned).
- **Verse Registry** — local metadata registry.
- **Providers** — adapters for external execution backends.

## Install the CLI

LinuxVerse CLI is distributed as a Go-installable command. Install Go 1.23 or newer, then run:

```sh
go install github.com/Reaccionador2Jeje/LinuxVerse/cmd/linuxverse@latest
```

This installs the `linuxverse` executable into Go's binary directory.

### Add Go's binary directory to PATH

On Linux:

```sh
export PATH="$(go env GOPATH)/bin:$PATH"
```

Add that line to your shell profile (for example, `~/.profile` or `~/.bashrc`) to keep it after restarting the terminal.

On macOS, use the same command in your shell profile.

On Windows PowerShell, find the Go binary directory with:

```powershell
go env GOPATH
```

Add the returned `bin` directory to your user PATH through Windows Environment Variables, then reopen PowerShell.

Verify the installation:

```sh
linuxverse version
linuxverse help
```

## Build from source

Requirements: Go 1.23 or newer.

```sh
go build -o bin/linuxverse ./cmd/linuxverse
```

## LinuxVerse Home

Start the graphical dashboard:

```sh
linuxverse home
```

Then open **http://127.0.0.1:8787** in your browser. The server binds to localhost by default and does not expose the dashboard to your local network.

To use another local port:

```sh
linuxverse home --addr 127.0.0.1:9000
```

Home currently lets you view and register environment references through a graphical interface. The registry is shared with the CLI. Registering an environment stores metadata only; it does not create, start, stop, or modify a machine.

## Provider discovery

LinuxVerse currently includes two initial read-only adapters:

- **Incus** — discovers local containers and virtual machines.
- **OpenNebula** — discovers virtual machines through the official `onevm` CLI in JSON mode.

OpenNebula uses the standard client configuration already understood by its CLI. Configure `ONE_XMLRPC` and `ONE_AUTH` (or the normal OpenNebula client configuration) before using its adapter. Keep the authentication file private and do not commit credentials to this repository.

Check detected providers and discover existing environments:

```sh
linuxverse provider list
linuxverse node info
linuxverse node connect
linuxverse node serve
linuxverse env discover --provider incus
linuxverse env discover --provider opennebula
```

Discovery does not create, start, stop, delete, or modify machines. Discovered environments are not automatically imported into the LinuxVerse registry. Use `linuxverse env add` to register a reference after reviewing it.

## Verse Nodes

Verse Nodes are LinuxVerse agents that identify a host and report its basic system and provider capabilities. The first agent release is read-only: it does not execute remote commands or change host configuration.

Inspect the current host:

```sh
linuxverse node info
```

Start the local node agent:

```sh
linuxverse node serve
```

The agent listens on `127.0.0.1:8789` by default and provides:

- `GET /healthz` — agent health.
- `GET /v1/node` — node identity, operating system, kernel, architecture, agent version, and detected Incus/OpenNebula client availability.

To expose the agent on a network interface, provide a private bearer token:

```sh
export LINUXVERSE_NODE_TOKEN="replace-with-a-long-random-token"
linuxverse node serve --addr 0.0.0.0:8789
```

Requests to the agent must then include `Authorization: Bearer <token>`. Keep the token private and restrict network access with your firewall. This initial agent reports node information only; pairing with LinuxVerse Home/Core and remote lifecycle operations are subsequent milestones.

## Verse Node pairing

The LinuxVerse API stores enrolled node identities in a Cloudflare Durable Object. Configure the API's one-time enrollment secret before pairing any host:

```sh
cd worker
npx wrangler secret put NODE_ENROLLMENT_TOKEN
```

Use a long random value when prompted. Keep it private; it authorizes new node enrollments. The agent exchanges it once for a per-node credential, stored in the user's LinuxVerse config directory with owner-only permissions.

On a Linux host, build or install the LinuxVerse CLI, then pair the node:

```sh
export LINUXVERSE_NODE_ENROLLMENT_TOKEN="your-enrollment-secret"
linuxverse node connect
```

The agent sends a heartbeat every 30 seconds. The Home API reports a node as online when its last heartbeat is less than 90 seconds old. After the first successful pairing, the saved per-node credential is reused; the enrollment secret is no longer needed.

The public Home status exposes aggregate node counts only. Node credentials are never returned by the registry API. Use HTTPS for API communication. Do not share enrollment secrets or the generated per-node credential.

## CLI commands

```sh
linuxverse version
linuxverse help
linuxverse provider list
linuxverse env list
linuxverse env discover --provider incus
linuxverse env discover --provider opennebula
linuxverse env add --name dev --provider incus --reference my-container
linuxverse env add --name cloud-dev --provider opennebula --reference 42
linuxverse env inspect dev
linuxverse home
```

## Registry location

- Linux: `$XDG_CONFIG_HOME/linuxverse/registry.json`, or `~/.config/linuxverse/registry.json`
- Other platforms: the equivalent user config directory returned by Go's `os.UserConfigDir`.

## Development

```sh
gofmt -w ./cmd ./internal
go test ./...
go vet ./...
```

## License

Apache-2.0. See [LICENSE](LICENSE).


## Official web platform

The Base44-designed web interface is maintained in `web/` and deployed to Cloudflare Pages.

- Website: https://822b529e.linuxverse.pages.dev/
- LinuxVerse Home: https://822b529e.linuxverse.pages.dev/home
- Static build: `cd web && npm install && npm run build`
- Build output: `web/dist`

The independent Cloudflare Worker API lives in `worker/` and is deployed as `linuxverse-api.cristopheriguaran-7.workers.dev`. It currently exposes read-only catalog and health endpoints:

- `GET /api/health`
- `GET /api/status`
- `GET /api/providers`

Set `VITE_LINUXVERSE_API_URL` in the Pages build environment to the deployed API Worker origin. Provider connections, node pairing, and lifecycle operations are not enabled yet.
