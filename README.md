# LinuxVerse

**A Linux runtime ecosystem for collaborating platforms and services.**

LinuxVerse coordinates independent Linux environments and lets applications and services discover them through one consistent interface. It is designed to work with execution backends instead of replacing virtualization or container engines.

## Project status

LinuxVerse is in early development. The first milestone establishes the Core, a local environment registry, and the provider contract. It does **not** yet launch Linux environments.

## Initial architecture

- **LinuxVerse Core** — coordinates environments and provider integrations.
- **Verse Nodes** — represent execution hosts (planned).
- **Verse Bridge** — service and environment communication (planned).
- **VerseFS** — shared-file abstraction (planned).
- **Verse Registry** — local metadata registry, implemented in the first milestone.
- **Providers** — adapters for external execution backends.

## Requirements

- Go 1.23 or newer

## Build

```sh
go build -o bin/linuxverse ./cmd/linuxverse
```

## Usage

```sh
linuxverse version
linuxverse help
linuxverse env list
linuxverse env add --name dev --provider incus --reference my-container
linuxverse env inspect dev
```

The `env add` command registers metadata only. It does not create or start a container. Provider execution will be added through the provider interface in a later milestone.

## State

The registry is stored at:

- Linux: `$XDG_CONFIG_HOME/linuxverse/registry.json`, or `~/.config/linuxverse/registry.json`
- Other platforms: the equivalent user config directory returned by Go's `os.UserConfigDir`.

## Development

LinuxVerse is written in Go. Run checks with:

```sh
go test ./...
go vet ./...
```

## License

Apache-2.0. See [LICENSE](LICENSE).
