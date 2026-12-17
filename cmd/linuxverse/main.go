package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Reaccionador2Jeje/LinuxVerse/internal/core"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/home"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/lde"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/nodeagent"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/provider"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/registry"
)

const version = "0.2.1-dev"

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
	case "node":
		return runNode(args[1:])
	case "lde":
		return runLDE(args[1:])
	default:
		return fmt.Errorf("unknown command %q (run 'linuxverse help')", args[0])
	}
}

func providerManager() (*provider.Manager, error) {
	return provider.NewManager(provider.Incus{}, provider.OpenNebula{})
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

func runNode(args []string) error {
	if len(args) == 0 || args[0] == "info" {
		info := nodeagent.Inspect()
		data, err := json.MarshalIndent(info, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}
	if args[0] == "connect" {
		fs := flag.NewFlagSet("node connect", flag.ContinueOnError)
		api := fs.String("api", "https://linuxverse-api.cristopheriguaran-7.workers.dev", "LinuxVerse API base URL")
		enrollment := fs.String("enrollment-token", os.Getenv("LINUXVERSE_NODE_ENROLLMENT_TOKEN"), "One-time enrollment token (or set LINUXVERSE_NODE_ENROLLMENT_TOKEN)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return nodeagent.Connect(ctx, *api, *enrollment)
	}
	if args[0] == "serve" {
		fs := flag.NewFlagSet("node serve", flag.ContinueOnError)
		addr := fs.String("addr", "127.0.0.1:8789", "Verse Node listen address")
		token := fs.String("token", os.Getenv("LINUXVERSE_NODE_TOKEN"), "Bearer token (or set LINUXVERSE_NODE_TOKEN)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		fmt.Printf("Verse Node Agent listening at http://%s\n", *addr)
		fmt.Println("Endpoints: GET /healthz, GET /v1/node")
		if *token != "" {
			fmt.Println("Bearer-token authentication: enabled")
		}
		if !nodeagent.IsLoopbackAddress(*addr) {
			fmt.Println("Warning: network interface exposed; keep the bearer token private.")
		}
		return nodeagent.ListenAndServe(*addr, *token)
	}
	return fmt.Errorf("unknown node subcommand %q (available: info, connect, serve)", args[0])
}

func runProviderCapabilities(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: linuxverse provider capabilities PROVIDER")
	}
	manager, err := providerManager()
	if err != nil {
		return err
	}
	caps, err := manager.Capabilities(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Provider: %s\nActions:  ", caps.Provider)
	if len(caps.Actions) == 0 {
		fmt.Println("read-only")
		return nil
	}
	for i, action := range caps.Actions {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(action)
	}
	fmt.Println()
	return nil
}

func runProvider(args []string) error {
	manager, err := providerManager()
	if err != nil {
		return err
	}
	if len(args) == 0 || args[0] == "list" {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		fmt.Printf("%-16s %-14s %s\n", "PROVIDER", "STATUS", "DETAIL")
		for _, status := range manager.Status(ctx) {
			detail := status.Error
			if status.Available {
				detail = "actions: " + strings.Join(actionStrings(status.Actions), ", ")
			}
			fmt.Printf("%-16s %-14s %s\n", status.ID, map[bool]string{true:"AVAILABLE", false:"UNAVAILABLE"}[status.Available], detail)
		}
		return nil
	}
	if args[0] == "capabilities" {
		return runProviderCapabilities(args[1:])
	}
	if args[0] == "inspect" {
		if len(args) < 3 {
			return fmt.Errorf("usage: linuxverse provider inspect PROVIDER ENVIRONMENT_ID")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		item, err := manager.Inspect(ctx, args[1], args[2])
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(item, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}
	return fmt.Errorf("unknown provider subcommand %q (available: list, inspect, capabilities)", args[0])
}

func actionStrings(actions []provider.Action) []string {
	result := make([]string, len(actions))
	for i, action := range actions {
		result[i] = string(action)
	}
	return result
}

func runEnvDiscover(args []string) error {
	fs := flag.NewFlagSet("env discover", flag.ContinueOnError)
	name := fs.String("provider", "incus", "Provider to discover (incus or opennebula)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	manager, err := providerManager()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	items, err := manager.Discover(ctx, *name)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		fmt.Printf("%s is available, but it has no virtual machines or instances.\n", *name)
		return nil
	}
	fmt.Printf("%-24s %-16s %s\n", "NAME", "STATUS", "ID")
	for _, item := range items {
		fmt.Printf("%-24s %-16s %s\n", item.Name, item.Status, item.ID)
	}
	return nil
}

func runEnvSync(store *registry.Store, args []string) error {
	fs := flag.NewFlagSet("env sync", flag.ContinueOnError)
	name := fs.String("provider", "incus", "Provider to synchronize (incus or opennebula)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	manager, err := providerManager()
	if err != nil {
		return err
	}
	engine, err := core.New(manager, store)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := engine.Sync(ctx, *name)
	if err != nil {
		return err
	}
	fmt.Printf("Synchronization complete for %s: %d imported, %d already registered.\n", result.Provider, result.Imported, result.Skipped)
	fmt.Println("Only local metadata was changed; provider environments were not modified.")
	return nil
}

func runEnvAction(action provider.Action, args []string) error {
	fs := flag.NewFlagSet("env "+string(action), flag.ContinueOnError)
	yes := fs.Bool("yes", false, "Confirm an operation that may interrupt the environment")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: linuxverse env %s [--yes] ENVIRONMENT_NAME", action)
	}
	switch action {
	case provider.ActionStop, provider.ActionRestart, provider.ActionShutdown, provider.ActionReboot:
		if !*yes {
			return fmt.Errorf("%s may interrupt workloads; repeat with --yes to confirm", action)
		}
	}
	path, err := registry.DefaultPath()
	if err != nil {
		return err
	}
	store, err := registry.Open(path)
	if err != nil {
		return err
	}
	manager, err := providerManager()
	if err != nil {
		return err
	}
	engine, err := core.New(manager, store)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	item, err := engine.Perform(ctx, action, fs.Arg(0))
	if err != nil {
		return err
	}
	fmt.Printf("%s requested for %s (%s/%s).\n", action, item.Name, item.Provider, item.Reference)
	fmt.Println("The provider accepted the operation; check environment status to confirm its final state.")
	return nil
}

func runEnv(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("expected env subcommand: list, discover, sync, add, inspect, lifecycle actions")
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
	case "sync", "import":
		return runEnvSync(store, args[1:])
	case "start":
		return runEnvAction(provider.ActionStart, args[1:])
	case "stop":
		return runEnvAction(provider.ActionStop, args[1:])
	case "restart":
		return runEnvAction(provider.ActionRestart, args[1:])
	case "resume":
		return runEnvAction(provider.ActionResume, args[1:])
	case "shutdown":
		return runEnvAction(provider.ActionShutdown, args[1:])
	case "reboot":
		return runEnvAction(provider.ActionReboot, args[1:])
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
		providerName := fs.String("provider", "", "Provider identifier (for example: incus or opennebula)")
		reference := fs.String("reference", "", "Provider-side environment identifier")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*name) == "" || strings.TrimSpace(*providerName) == "" || strings.TrimSpace(*reference) == "" {
			return fmt.Errorf("usage: linuxverse env add --name NAME --provider PROVIDER --reference ID")
		}
		if err := store.Add(registry.Environment{Name: *name, Provider: *providerName, Reference: *reference}); err != nil {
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

func runLDE(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: linuxverse lde entity|project|events|world")
	}
	path, err := lde.DefaultPath()
	if err != nil { return err }
	store, err := lde.Open(path)
	if err != nil { return err }

	switch args[0] {
	case "entity", "entities":
		if len(args) < 2 || args[1] == "list" {
			entities := store.Entities()
			fmt.Printf("%-12s %-18s %-12s %s\n", "ID", "NAME", "FAMILY", "CAPABILITIES")
			for _, e := range entities {
				caps := make([]string, len(e.Capabilities))
				for i, cap := range e.Capabilities { caps[i] = string(cap) }
				fmt.Printf("%-12s %-18s %-12s %s\n", e.ID, e.Name, e.Family, strings.Join(caps, ", "))
			}
			return nil
		}
		if args[1] == "inspect" && len(args) == 3 {
			entity, err := store.Entity(args[2]); if err != nil { return err }
			data, err := json.MarshalIndent(entity, "", "  "); if err != nil { return err }
			fmt.Println(string(data)); return nil
		}
		return fmt.Errorf("usage: linuxverse lde entity list | inspect ENTITY_ID")
	case "project", "projects":
		if len(args) < 2 || args[1] == "list" {
			projects := store.Projects()
			if len(projects) == 0 { fmt.Println("No collaborative projects."); return nil }
			for _, p := range projects {
				fmt.Printf("%s  %-12s  %s  (%d tasks)\n", p.ID, p.Status, p.Name, len(p.Tasks))
			}
			return nil
		}
		switch args[1] {
		case "create":
			fs := flag.NewFlagSet("lde project create", flag.ContinueOnError)
			name := fs.String("name", "", "Project name")
			goal := fs.String("goal", "", "Project goal")
			if err := fs.Parse(args[2:]); err != nil { return err }
			p, err := store.CreateProject(*name, *goal); if err != nil { return err }
			fmt.Printf("Created project %s: %s\n", p.ID, p.Name)
			return nil
		case "plan":
			if len(args) != 3 { return fmt.Errorf("usage: linuxverse lde project plan PROJECT_ID") }
			tasks := []lde.Task{
				{Title:"Research architecture",Description:"Compare suitable open technologies and document trade-offs.",Capability:lde.CapabilityResearch},
				{Title:"Design service contract",Description:"Define service boundaries, interfaces and data contracts.",Capability:lde.CapabilityDesign},
				{Title:"Develop service components",Description:"Prepare implementation tasks and code contributions for review.",Capability:lde.CapabilityDevelopment},
				{Title:"Validate integration",Description:"Prepare compatibility and integration test coverage.",Capability:lde.CapabilityTesting},
				{Title:"Review efficiency",Description:"Identify resource and operational optimizations.",Capability:lde.CapabilityOptimization},
			}
			p, err := store.PlanProject(args[2], tasks); if err != nil { return err }
			fmt.Printf("Created %d proposed tasks for %s. No code was executed.\n", len(p.Tasks), p.Name)
			return nil
		case "assign":
			if len(args) != 3 { return fmt.Errorf("usage: linuxverse lde project assign PROJECT_ID") }
			p, err := store.AssignTasks(args[2]); if err != nil { return err }
			for _, task := range p.Tasks { fmt.Printf("%-10s %-14s %-16s %s\n", task.ID, task.Status, task.Assignee, task.Title) }
			fmt.Println("Assignments are simulated metadata; no commands or deployments were run.")
			return nil
		default:
			return fmt.Errorf("unknown project command %q (available: list, create, plan, assign)", args[1])
		}
	case "contribution", "contributions":
		if len(args) < 2 || args[1] == "list" {
			projectID := ""
			if len(args) > 2 { projectID = args[2] }
			items := store.Contributions(projectID)
			if len(items) == 0 { fmt.Println("No contributions recorded."); return nil }
			for _, item := range items {
				fmt.Printf("%s  %-18s %-14s %-10s %s\n", item.ID, item.Status, item.Author, item.Kind, item.Title)
			}
			return nil
		}
		switch args[1] {
		case "submit":
			fs := flag.NewFlagSet("lde contribution submit", flag.ContinueOnError)
			projectID := fs.String("project", "", "Project ID")
			taskID := fs.String("task", "", "Assigned task ID")
			author := fs.String("author", "", "Assigned entity ID")
			title := fs.String("title", "", "Contribution title")
			kind := fs.String("kind", "design", "Artifact kind: design, patch, test-plan or research")
			body := fs.String("body", "", "Contribution content (max 64 KiB)")
			if err := fs.Parse(args[2:]); err != nil { return err }
			item, err := store.SubmitContribution(*projectID,*taskID,*author,*title,*kind,*body)
			if err != nil { return err }
			fmt.Printf("Submitted %s (%s). Awaiting independent review.\n", item.ID,item.Status)
			return nil
		case "revise":
			fs := flag.NewFlagSet("lde contribution revise", flag.ContinueOnError)
			author := fs.String("author", "", "Original author entity ID")
			title := fs.String("title", "", "Revised contribution title")
			body := fs.String("body", "", "Revised contribution content")
			if err := fs.Parse(args[2:]); err != nil { return err }
			if fs.NArg()!=1 { return fmt.Errorf("usage: linuxverse lde contribution revise --author ENTITY --title TITLE --body TEXT CONTRIBUTION_ID") }
			item, err := store.ReviseContribution(fs.Arg(0),*author,*title,*body)
			if err != nil { return err }
			fmt.Printf("Contribution %s revised and resubmitted.\n",item.ID)
			return nil
		case "export":
			fs := flag.NewFlagSet("lde contribution export", flag.ContinueOnError)
			repo := fs.String("repo", "", "GitHub repository in OWNER/NAME format")
			base := fs.String("base", "main", "Target base branch")
			if err := fs.Parse(args[2:]); err != nil { return err }
			if fs.NArg() != 1 { return fmt.Errorf("usage: linuxverse lde contribution export --repo OWNER/NAME [--base BRANCH] CONTRIBUTION_ID") }
			var selected *lde.Contribution
			for _, item := range store.Contributions("") { if item.ID == fs.Arg(0) { copy := item; selected = &copy; break } }
			if selected == nil { return fmt.Errorf("contribution %q not found", fs.Arg(0)) }
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second); defer cancel()
			result, err := lde.ExportAcceptedContribution(ctx, lde.GitHubTokenFromEnvironment(), *repo, *base, *selected)
			if err != nil { return err }
			fmt.Printf("Opened PR #%d: %s\nBranch: %s\nArtifact: %s\n", result.PullRequestNumber, result.PullRequestURL, result.Branch, result.Path)
			fmt.Println("The artifact is awaiting human review; no submitted code was executed or applied.")
			return nil
		case "review":
			fs := flag.NewFlagSet("lde contribution review", flag.ContinueOnError)
			reviewer := fs.String("reviewer", "", "Reviewing entity ID")
			decision := fs.String("decision", "", "approve, request-changes or reject")
			comment := fs.String("comment", "", "Review rationale")
			if err := fs.Parse(args[2:]); err != nil { return err }
			if fs.NArg()!=1 { return fmt.Errorf("usage: linuxverse lde contribution review --reviewer ENTITY --decision DECISION --comment TEXT CONTRIBUTION_ID") }
			item, err := store.ReviewContribution(fs.Arg(0),*reviewer,*decision,*comment)
			if err != nil { return err }
			fmt.Printf("Contribution %s: %s (reviewed by %s).\n",item.ID,item.Status,item.Reviewer)
			fmt.Println("Review is recorded as metadata; no repository was changed and no code was executed.")
			return nil
		default:
			return fmt.Errorf("unknown contribution command %q (available: list, submit, review)",args[1])
		}
	case "events":
		events := store.Events()
		if len(events) == 0 { fmt.Println("No LDE events recorded."); return nil }
		for _, event := range events { fmt.Printf("%s  %s  %s\n", event.CreatedAt.Format(time.RFC3339), event.Type, event.Message) }
		return nil
	case "world":
		if len(args) != 2 || args[1] != "status" { return fmt.Errorf("usage: linuxverse lde world status") }
		fmt.Printf("Living Distro Entities world\nEntities: %d\nProjects: %d\nRecent events: %d\n", len(store.Entities()), len(store.Projects()), len(store.Events()))
		fmt.Println("Autonomy mode: independent planning with permission-gated real-world operations.")
		return nil
	default:
		return fmt.Errorf("unknown lde command %q", args[0])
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
  linuxverse provider inspect PROVIDER ENVIRONMENT_ID
  linuxverse provider capabilities PROVIDER
  linuxverse lde entity list
  linuxverse lde entity inspect ENTITY_ID
  linuxverse lde project list
  linuxverse lde project create --name NAME --goal GOAL
  linuxverse lde project plan PROJECT_ID
  linuxverse lde project assign PROJECT_ID
  linuxverse lde contribution list [PROJECT_ID]
  linuxverse lde contribution revise --author ENTITY --title TITLE --body TEXT CONTRIBUTION_ID
  linuxverse lde contribution submit --project ID --task TASK_ID --author ENTITY --title TITLE --kind design|patch|test-plan|research --body TEXT
  linuxverse lde contribution review --reviewer ENTITY --decision approve|request-changes|reject --comment TEXT CONTRIBUTION_ID
  linuxverse lde contribution export --repo OWNER/NAME [--base main] CONTRIBUTION_ID
  linuxverse lde events
  linuxverse lde world status
  linuxverse node info
  linuxverse node connect [--api URL] [--enrollment-token TOKEN]
  linuxverse node serve [--addr 127.0.0.1:8789] [--token TOKEN]
  linuxverse env list
  linuxverse env discover [--provider incus|opennebula]
  linuxverse env sync [--provider incus|opennebula]
  linuxverse env start ENVIRONMENT_NAME
  linuxverse env stop --yes ENVIRONMENT_NAME
  linuxverse env restart --yes ENVIRONMENT_NAME
  linuxverse env resume ENVIRONMENT_NAME
  linuxverse env shutdown --yes ENVIRONMENT_NAME
  linuxverse env reboot --yes ENVIRONMENT_NAME
  linuxverse env add --name NAME --provider PROVIDER --reference ID
  linuxverse env inspect NAME

Provider lifecycle operations are capability-gated. Stop, restart, shutdown, and reboot require --yes.
No machine deletion or arbitrary remote command execution is exposed.
`, version)
}
