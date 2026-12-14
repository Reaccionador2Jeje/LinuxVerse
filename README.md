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

## Requirements

- Go 1.23 or newer

## Build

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

## CLI

```sh
linuxverse version
linuxverse help
linuxverse env list
linuxverse env add --name dev --provider incus --reference my-container
linuxverse env inspect dev
```

## Registry location

- Linux: `$XDG_CONFIG_HOME/linuxverse/registry.json`, or `~/.config/linuxverse/registry.json`
- Other platforms: the equivalent user config directory returned by Go's `os.UserConfigDir`.

## Development

Run checks with:

```sh
gofmt -w ./cmd ./internal
go test ./...
go vet ./...
```

## License

Apache-2.0. See [LICENSE](LICENSE).
