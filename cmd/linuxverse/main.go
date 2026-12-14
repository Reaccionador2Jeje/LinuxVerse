package main

import (
	"flag"
	"context"
	"time"
	"fmt"
	"os"
	"strings"

	"github.com/Reaccionador2Jeje/LinuxVerse/internal/home"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/registry"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/provider"
)

const version = "0.2.0-dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "linuxverse:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printHelp()
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		printHelp()
		return nil
	case "version", "--version", "-v":
		fmt.Println("LinuxVerse", version)
		return nil
	case "env", "environment":
		return runEnv(args[1:])
	case "home":
		return runHome(args[1:])
	case "provider":
		return runProvider(args[1:])
	default:
		return fmt.Errorf("unknown command %q (run 'linuxverse help')", args[0])
	}
}

func runHome(args []string) error {
	fs := flag.NewFlagSet("home", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8787", "Local address for LinuxVerse Home")
	if err := fs.Parse(args); err != nil {
		return err
	}
	fmt.Printf("LinuxVerse Home is available at http://%s\n", *addr)
	fmt.Println("Press Ctrl+C to stop. This local server does not expose itself to your network.")
	return home.ListenAndServe(*addr)
}

func runProvider(args []string) error {
	if len(args) == 0 || args[0] == "list" {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		incus := provider.Incus{}
		if err := incus.Available(ctx); err != nil {
			fmt.Println("incus: unavailable -", err)
			return nil
		}
		fmt.Println("incus: available")
		return nil
	}
	return fmt.Errorf("unknown provider subcommand %q (available: list)", args[0])
}

func runEnvDiscover(args []string) error {
	fs := flag.NewFlagSet("env discover", flag.ContinueOnError)
	name := fs.String("provider", "incus", "Provider to discover (incus)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *name != "incus" {
		return fmt.Errorf("provider %q does not support discovery yet (supported: incus)", *name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	items, err := (provider.Incus{}).List(ctx)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		fmt.Println("Incus is available, but it has no instances.")
		return nil
	}
	fmt.Printf("%-24s %-14s %s\\n", "NAME", "STATUS", "ID")
	for _, item := range items {
		fmt.Printf("%-24s %-14s %s\\n", item.Name, item.Status, item.ID)
	}
	return nil
}

func runEnv(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("expected env subcommand: list, add, inspect")
	}
	path, err := registry.DefaultPath()
	if err != nil {
		return err
	}
	store, err := registry.Open(path)
	if err != nil {
		return err
	}

	switch args[0] {
	case "discover":
		return runEnvDiscover(args[1:])
	case "list", "ls":
		items, err := store.List()
		if err != nil {
			return err
		}
		if len(items) == 0 {
			fmt.Println("No environments registered.")
			return nil
		}
		fmt.Printf("%-18s %-16s %-18s %s\n", "NAME", "PROVIDER", "ID", "REFERENCE")
		for _, item := range items {
			fmt.Printf("%-18s %-16s %-18s %s\n", item.Name, item.Provider, item.ID, item.Reference)
		}
		return nil
	case "add", "register":
		fs := flag.NewFlagSet("env add", flag.ContinueOnError)
		name := fs.String("name", "", "Environment display name")
		provider := fs.String("provider", "", "Provider identifier (for example: incus)")
		reference := fs.String("reference", "", "Provider-side environment identifier")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*name) == "" || strings.TrimSpace(*provider) == "" || strings.TrimSpace(*reference) == "" {
			return fmt.Errorf("usage: linuxverse env add --name NAME --provider PROVIDER --reference ID")
		}
		if err := store.Add(registry.Environment{Name: *name, Provider: *provider, Reference: *reference}); err != nil {
			return err
		}
		fmt.Printf("Registered %q. This stores metadata only; it does not create or start a Linux environment.\n", *name)
		return nil
	case "inspect", "show":
		if len(args) < 2 {
			return fmt.Errorf("usage: linuxverse env inspect NAME")
		}
		items, err := store.List()
		if err != nil {
			return err
		}
		for _, item := range items {
			if strings.EqualFold(item.Name, args[1]) || item.ID == args[1] {
				fmt.Printf("Name:      %s\nProvider:  %s\nID:        %s\nReference: %s\nCreated:   %s\n",
					item.Name, item.Provider, item.ID, item.Reference, item.CreatedAt.Format("2006-01-02 15:04:05 UTC"))
				return nil
			}
		}
		return fmt.Errorf("environment %q was not found", args[1])
	default:
		return fmt.Errorf("unknown env subcommand %q", args[0])
	}
}

func printHelp() {
	fmt.Printf(`LinuxVerse %s
An interconnected Linux execution ecosystem.

Usage:
  linuxverse version
  linuxverse help
  linuxverse home [--addr 127.0.0.1:8787]
  linuxverse provider list
  linuxverse env list
  linuxverse env discover [--provider incus]
  linuxverse env add --name NAME --provider PROVIDER --reference ID
  linuxverse env inspect NAME

Home is a local graphical dashboard. Incus discovery is read-only. Environment registration stores metadata only;
provider execution and machine lifecycle controls are not implemented yet.
`, version)
}
