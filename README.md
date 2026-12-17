# LinuxVerse

**A Linux runtime ecosystem for coordinating independent Linux execution providers.**

LinuxVerse is a provider-agnostic control plane. It discovers and organizes environments managed by existing systems; it does not replace Incus, OpenNebula, a hypervisor, or a Linux distribution.

## Project status

LinuxVerse is under active development. The current source includes:

- LinuxVerse Core coordination engine, provider contract, and unified Provider Manager.
- Incus and OpenNebula discovery, inspection, and capability-gated lifecycle adapters.
- Local JSON environment registry shared by the CLI and LinuxVerse Home.
- LinuxVerse Home local dashboard.
- Verse Node Agent host inspection, secure enrollment, and heartbeat reporting.
- Cloudflare Worker API and Durable Object node registry source.

Provider discovery is read-only. Incus and OpenNebula lifecycle actions are implemented through explicit provider capabilities. Remote shell access, Verse Bridge, VerseFS, and the Applications catalog are not implemented yet. The Worker pairing source also requires its Durable Object migration and enrollment secret to be deployed before public node pairing can work.

## Components

- **LinuxVerse Core** — provider contract, Provider Manager, and coordination logic.
- **LinuxVerse CLI** — command-line interface for technical users.
- **LinuxVerse Home** — local graphical dashboard.
- **Verse Nodes** — host agents that enroll and report health.
- **Verse Bridge** — planned communication layer between services and environments.
- **VerseFS** — planned shared-file abstraction.
- **Verse Registry** — local metadata registry and cloud node identity registry.
- **Providers** — adapters for existing execution backends.

## Install the CLI

Install Go 1.23 or newer, then run:

```sh
go install github.com/Reaccionador2Jeje/LinuxVerse/cmd/linuxverse@latest
```

This installs the latest tagged CLI release into Go's binary directory. Features on the repository's `main` branch may be newer than the latest published release.

Add Go's binary directory to PATH on Linux/macOS:

```sh
export PATH="$(go env GOPATH)/bin:$PATH"
```

Add that line to your shell profile (for example, `~/.profile` or `~/.bashrc`). On Windows PowerShell, run `go env GOPATH`, add its `bin` directory to your user PATH, then reopen PowerShell.

Verify:

```sh
linuxverse version
linuxverse help
```

## Build from source

Requirements: Go 1.23 or newer.

```sh
git clone https://github.com/Reaccionador2Jeje/LinuxVerse.git
cd LinuxVerse
go test ./...
go build -o bin/linuxverse ./cmd/linuxverse
```

## Provider Manager

The Core Provider Manager is the common entry point for all provider adapters. It normalizes provider IDs, rejects duplicate registrations, sorts provider listings, checks availability, and routes discovery and inspection through the same interface.

Current adapters:

| Provider | Purpose | Discovery | Lifecycle actions |
|---|---|---|---|
| Incus | System containers and virtual machines | Discover and inspect | Start, stop, restart |
| OpenNebula | Cloud and virtual machines | Discover and inspect | Resume, shutdown, reboot |

Check provider availability:

```sh
linuxverse provider list
```

Discover environments:

```sh
linuxverse env discover --provider incus
linuxverse env discover --provider opennebula
linuxverse env sync --provider incus
linuxverse env sync --provider opennebula
```

Inspect a provider-owned environment directly:

```sh
linuxverse provider inspect incus CONTAINER_NAME
linuxverse provider inspect opennebula VM_ID
```

OpenNebula uses the official `onevm` CLI in JSON mode. Configure `ONE_XMLRPC` and `ONE_AUTH` (or the normal OpenNebula client configuration) before using its adapter. Keep the authentication file private and do not commit credentials to this repository.

Discovery does not modify machines. Use `env sync` to import discovered references into the local registry. Synchronization is idempotent for an already registered provider/reference pair, preserves metadata, and changes local registry metadata only.

Inspect declared operations:

```sh
linuxverse provider capabilities incus
linuxverse provider capabilities opennebula
```

Lifecycle operations resolve an environment by its registered local name or ID, verify that the provider declares the requested capability, check provider availability, and validate the provider-side reference before dispatch. Available commands:

```sh
# Incus
linuxverse env start dev-container
linuxverse env stop --yes dev-container
linuxverse env restart --yes dev-container

# OpenNebula
linuxverse env resume test-vm
linuxverse env shutdown --yes test-vm
linuxverse env reboot --yes test-vm
```

The `--yes` flag is mandatory for stop, restart, shutdown, and reboot because these operations can interrupt workloads. LinuxVerse does not expose VM deletion or arbitrary remote command execution. A successful CLI response means the provider accepted the request; check the provider's actual status to verify completion.

## LinuxVerse Home

Start the local graphical dashboard:

```sh
linuxverse home
```

Open **http://127.0.0.1:8787**. The server binds to localhost by default and does not expose the dashboard to your local network.

Use another local port:

```sh
linuxverse home --addr 127.0.0.1:9000
```

Home and the CLI share the local environment registry. Home can check provider availability and synchronize existing Incus/OpenNebula environments into that registry. Synchronization is idempotent and changes local metadata only; it does not create, start, stop, or modify a provider-owned machine. The local Home server only binds to loopback addresses. It displays provider-specific lifecycle buttons; disruptive actions require an additional confirmation.

## Verse Nodes

Verse Nodes are agents that identify a host and report basic system and provider capabilities. The agent is read-only: it does not execute remote commands or change host configuration.

Inspect the current host:

```sh
linuxverse node info
```

Start the local read-only HTTP agent:

```sh
linuxverse node serve
```

It listens on `127.0.0.1:8789` by default:

- `GET /healthz` — agent health.
- `GET /v1/node` — node identity, operating system, kernel, architecture, agent version, and detected Incus/OpenNebula client availability.

To bind to a network interface, provide a private bearer token:

```sh
export LINUXVERSE_NODE_TOKEN="$(openssl rand -hex 32)"
linuxverse node serve --addr 0.0.0.0:8789
```

Requests must include `Authorization: Bearer <token>`. Keep the token private and restrict network access with your firewall.

### Pair a node with LinuxVerse API

The Worker source uses a Cloudflare Durable Object for node identities and heartbeats. Before pairing, deploy the Worker with its Durable Object migration and configure its enrollment secret:

```sh
cd worker
npx wrangler secret put NODE_ENROLLMENT_TOKEN
npx wrangler deploy
```

When prompted, provide a long random secret. Do not commit it or paste it into public issues.

On each Linux host, pair the agent:

```sh
export LINUXVERSE_NODE_ENROLLMENT_TOKEN="your-enrollment-secret"
linuxverse node connect
```

The agent exchanges the enrollment secret for a per-node credential and stores it in the user's config directory with owner-only file permissions. It sends a heartbeat every 30 seconds. The API considers a node online when its last heartbeat is less than 90 seconds old.

The public status API exposes aggregate node counts and counts of online nodes reporting each installed provider; it does not expose hostnames, operating-system details, node credentials, or individual host records. LinuxVerse Home displays this aggregate inventory when the Worker API is deployed. The enrollment secret is only needed for the first pairing; the saved per-node credential is used for subsequent heartbeats. Each heartbeat reports the host's detected Incus/OpenNebula client availability.

## CLI reference

```sh
linuxverse version
linuxverse help
linuxverse provider list
linuxverse provider inspect incus CONTAINER_NAME
linuxverse env list
linuxverse env discover --provider incus
linuxverse env discover --provider opennebula
linuxverse env sync --provider incus
linuxverse env sync --provider opennebula
linuxverse env add --name dev --provider incus --reference my-container
linuxverse env inspect dev
linuxverse node info
linuxverse node connect
linuxverse node serve
linuxverse home
```

## Registry location

- Linux: `$XDG_CONFIG_HOME/linuxverse/registry.json`, or `~/.config/linuxverse/registry.json`.
- Other platforms: the equivalent user config directory returned by Go's `os.UserConfigDir`.
- Verse Node credentials: `<user-config-dir>/linuxverse/node.json`, created with owner-only permissions.

## Official web platform

The public interface is deployed on Cloudflare Pages:

- Website: https://linuxverse.pages.dev
- Home: https://linuxverse.pages.dev/home
- Preview deployment: https://822b529e.linuxverse.pages.dev

The independent Cloudflare Worker API is deployed at https://linuxverse-api.cristopheriguaran-7.workers.dev. Source endpoints include:

- `GET /api/health`
- `GET /api/status`
- `GET /api/providers`
- `POST /api/nodes/enroll`
- `POST /api/nodes/heartbeat`
- `GET /api/nodes/stats`

The node endpoints require the configured enrollment secret or a per-node credential. The production Worker must be updated with the Durable Object migration and `NODE_ENROLLMENT_TOKEN` secret before pairing is available.

## Development

```sh
gofmt -w ./cmd ./internal
go test ./...
go vet ./...
```

## Roadmap

1. Complete Core provider management and reliable environment import/synchronization.
2. Add safe, capability-gated lifecycle operations for supported providers.
3. Connect Verse Node inventory and provider discovery to LinuxVerse Home.
4. Design Verse Bridge authentication and service communication.
5. Implement VerseFS and the Applications catalog.

Lifecycle operations must remain disabled until each provider implements and tests its own explicit capabilities. LinuxVerse must never imply that a provider supports an operation it cannot safely perform.

## License

Apache-2.0. See [LICENSE](LICENSE).


## Living Distro Entities (LDE)

Living Distro Entities represent Linux distributions as persistent technical and social entities. LDE includes a capability registry and collaborative project workflow so entities can be assigned research, design, development, testing and optimization tasks.

The first implementation provides a persistent local entity registry, project creation, task planning, deterministic capability matching and an event log. It records plans and assignments only: it does not execute code, access credentials, modify repositories, or deploy infrastructure.

See [the LDE specification](docs/lde/SPECIFICATION.md) and [collaborative engineering model](docs/lde/COLLABORATIVE_ENGINEERING.md).

Quick start:

```sh
linuxverse lde entity list
linuxverse lde project create --name VerseStorage --goal "Build a storage service"
linuxverse lde project list
linuxverse lde project plan PROJECT_ID
linuxverse lde project assign PROJECT_ID
linuxverse lde world status
```


Contribution workflow:

```sh
linuxverse lde contribution list
linuxverse lde contribution submit --project PROJECT_ID --task TASK_ID --author ENTITY_ID --title "API proposal" --kind design --body "Proposed service contract."
linuxverse lde contribution review --reviewer debian --decision approve --comment "Reviewed against project requirements." CONTRIBUTION_ID
```

Contribution artifacts and reviews are persisted locally. They are not executed or merged automatically. See [contribution and review workflow](docs/lde/CONTRIBUTIONS_AND_REVIEWS.md).

### LDE GitHub export

Accepted contribution artifacts can be exported to a review-only GitHub pull request. See [the export guide](docs/lde/GITHUB_EXPORT.md). Set a fine-grained `GITHUB_TOKEN` scoped to repository contents and pull requests; exported artifacts are Markdown snapshots and are never executed or merged automatically.
