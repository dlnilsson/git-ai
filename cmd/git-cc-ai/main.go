package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/dlnilsson/git-cc-ai/pkg/agentrc"
	"github.com/dlnilsson/git-cc-ai/pkg/commit"
	"github.com/dlnilsson/git-cc-ai/pkg/git"
	"github.com/dlnilsson/git-cc-ai/pkg/providers"
	"github.com/dlnilsson/git-cc-ai/pkg/providers/claude"
	"github.com/dlnilsson/git-cc-ai/pkg/providers/codex"
	"github.com/dlnilsson/git-cc-ai/pkg/ui"
)

// backendOrder is the auto-detection preference and interactive menu order.
var backendOrder = []string{"claude", "codex"}

const menuSentinel = "menu"

func injectBareM() {
	args := os.Args
	var out []string
	for i := 0; i < len(args); i++ {
		out = append(out, args[i])
		if args[i] != "-m" {
			continue
		}
		next := i + 1
		if next >= len(args) || strings.HasPrefix(args[next], "-") {
			out = append(out, menuSentinel)
			continue
		}
		out = append(out, args[next])
		i = next
	}
	os.Args = out
}

func printHelp() {
	const help = `git-cc-ai — generate conventional commit messages from staged changes.

The tool runs an AI backend on your staged diff and prints a conventional commit
message to stdout. Use it with git commit (e.g. via the git-ai script) and
optionally edit the message in your editor before committing.

Requirements:
  Claude or Codex must be installed and on your PATH.
  The backend is auto-detected (claude preferred) or set via GIT_AI_BACKEND.

Backends:
  claude   Anthropic Claude CLI (preferred when found in PATH)
  codex    OpenAI Codex CLI

Environment:
  GIT_AI_BACKEND: backend provider (auto-detected from PATH if unset).
  GIT_AI_MODEL:   model name (overridden by -m / --model flags).
  GIT_AI_NO_CC:      set to "true" to use standard commit style instead of
                     Conventional Commits.
  GIT_AI_NO_SESSION: set to "true" to skip resuming a CLAUDE_SESSION_ID.
  GIT_AI_BUDGET:     maximum spend in USD per run (default: 1.0).
  GIT_AI_ASSISTED_BY: set to "false" to omit the Assisted-by trailer (default:
                      "true"). Also read from .agentrc; environment takes precedence.
  GIT_AI_WRAP_SUMMARY: set to "true" to fold the generated message and trailer
                       into a collapsible <details> "AI Summary" block.
  GIT_AI_PREFIX:  subject prefix template such as "[ZT-0]". The ticket number
                  is taken from the current branch (ZT-36333-patch-1 gives
                  "[ZT-36333]"); the template is used as-is if none matches.
                  Also read from .agentrc; environment takes precedence.

Interactive mode:
  git ai -i (or --interactive) prompts for the backend (among those found in
  PATH) and the model, ignoring GIT_AI_BACKEND, GIT_AI_MODEL and .agentrc.

Get started:
  1. Stage your changes: git add ...
  2. Run: git ai (or git-cc-ai if not using a git alias)
  3. The backend drafts a conventional commit message and opens your editor so
     you can confirm or edit, then commit.

Flags:
`
	fmt.Fprint(os.Stderr, help)
	flag.PrintDefaults()
	fmt.Fprintln(os.Stderr)
}

func versionString() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "git-cc-ai (unknown)"
	}
	var (
		revision = "unknown"
		dirty    string
	)
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			if setting.Value == "true" {
				dirty = "-dirty"
			}
		}
	}
	return fmt.Sprintf("git-cc-ai %s%s (%s)", revision, dirty, info.GoVersion)
}

func execInPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func installedBackends() []string {
	installed := make([]string, 0, len(backendOrder))
	for _, name := range backendOrder {
		if execInPath(name) {
			installed = append(installed, name)
		}
	}
	return installed
}

func sessionIDForBackend(backend string, noSession bool, rc agentrc.Config) string {
	if noSession || backend != "claude" {
		return ""
	}
	return rc.SessionID
}

func assistedByEnabled(rc agentrc.Config) bool {
	if value := os.Getenv("GIT_AI_ASSISTED_BY"); value != "" {
		return value != "false"
	}
	return rc.AssistedBy == nil || *rc.AssistedBy
}

func main() {
	var (
		mFlag       string
		model       string
		noSpinner   bool
		dryRun      bool
		skillPath   string
		extraNote   string
		interactive bool
		version     bool
	)

	injectBareM()
	flag.StringVar(&skillPath, "skill-path", "", "path to SKILL.md (optional, used for prompt)")
	flag.BoolVar(&noSpinner, "no-spinner", false, "disable spinner while the backend runs")
	flag.BoolVar(&dryRun, "dry-run", false, "print the backend command and exit")
	flag.StringVar(&model, "model", "", "model name (overrides -m)")
	flag.StringVar(&mFlag, "m", "", "model name, or no value for interactive selection")
	flag.BoolVar(&interactive, "i", false, "interactively select backend and model")
	flag.BoolVar(&interactive, "interactive", false, "interactively select backend and model")
	flag.BoolVar(&version, "version", false, "print version and exit")
	flag.Usage = printHelp
	flag.Parse()
	if version {
		fmt.Println(versionString())
		return
	}
	if flag.NArg() > 0 {
		extraNote = strings.Join(flag.Args(), " ")
	}

	// Fail before showing any menu so the user is not prompted for nothing.
	if interactive || mFlag == menuSentinel {
		staged, err := git.HasStaged()
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		if !staged {
			fmt.Fprintln(os.Stderr, "no staged diff content found")
			os.Exit(1)
		}
	}

	rc := agentrc.FindAndLoad()

	backends := map[string]providers.Backend{
		"codex":  codex.Backend{},
		"claude": claude.Backend{},
	}
	var backend string
	if !interactive {
		backend = strings.TrimSpace(os.Getenv("GIT_AI_BACKEND"))
		if backend == "" {
			backend = rc.Backend
		}
	}
	if backend == "" {
		installed := installedBackends()
		if len(installed) == 0 {
			fmt.Fprintln(os.Stderr, "no supported backend found in PATH (install claude or codex)")
			os.Exit(1)
		}
		backend = installed[0]
		if interactive {
			selected, err := ui.SelectMenu("Select a backend", installed)
			if err != nil {
				os.Exit(1)
			}
			backend = selected
		}
	}
	b, ok := backends[backend]
	if !ok {
		available := make([]string, 0, len(backends))
		for name := range backends {
			available = append(available, name)
		}
		sort.Strings(available)
		fmt.Fprintf(os.Stderr, "invalid GIT_AI_BACKEND value %q (available: %s)\n", backend, strings.Join(available, ", "))
		os.Exit(1)
	}

	// Interactive mode without an explicit model behaves like a bare -m.
	if interactive && strings.TrimSpace(model) == "" && strings.TrimSpace(mFlag) == "" {
		mFlag = menuSentinel
	}

	// Model names are passed through unvalidated; the backend CLI rejects
	// unknown models. Flags win over GIT_AI_MODEL, which wins over .agentrc.
	modelFromFlag := strings.TrimSpace(model) != "" || strings.TrimSpace(mFlag) != ""
	if envModel := strings.TrimSpace(os.Getenv("GIT_AI_MODEL")); envModel != "" && !modelFromFlag {
		model = envModel
	}
	if rc.Model != "" && strings.TrimSpace(model) == "" && !modelFromFlag {
		model = rc.Model
	}

	switch {
	case strings.TrimSpace(model) != "":
		model = strings.TrimSpace(model)
	case strings.TrimSpace(mFlag) == "":
		// No model specified — provider will use its default.
	case mFlag == menuSentinel:
		selected, err := ui.SelectMenu("Select a model", b.Models(context.Background()))
		if err != nil {
			os.Exit(1)
		}
		model = selected
	default:
		model = strings.TrimSpace(mFlag)
	}

	var registry providers.Registry
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		for sig := range sigCh {
			registry.ForwardSignal(sig)
			registry.StopSpinnerIfSet()
		}
	}()

	noCC := strings.EqualFold(strings.TrimSpace(os.Getenv("GIT_AI_NO_CC")), "true") || rc.NoCC
	noSession := strings.EqualFold(strings.TrimSpace(os.Getenv("GIT_AI_NO_SESSION")), "true") || rc.NoSession
	wrapSummary := strings.EqualFold(strings.TrimSpace(os.Getenv("GIT_AI_WRAP_SUMMARY")), "true")

	var budget float64
	if v, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv("GIT_AI_BUDGET")), 64); err == nil && v > 0 {
		budget = v
	} else if rc.Budget > 0 {
		budget = rc.Budget
	}

	sessionID := sessionIDForBackend(backend, noSession, rc)

	message, err := b.Generate(ctx, &registry, providers.Options{
		SkillPath:    skillPath,
		ExtraNote:    extraNote,
		Model:        model,
		SessionID:    sessionID,
		ShowSpinner:  !noSpinner,
		NoCC:         noCC,
		NoAssistedBy: !assistedByEnabled(rc),
		WrapSummary:  wrapSummary,
		DryRun:       dryRun,
		Budget:       budget,
	})
	if err != nil {
		fmt.Fprintf(os.Stdout, "\n\n\n# something went wrong %s\n", err.Error()) //nolint:errcheck
		fmt.Fprintln(os.Stderr, err.Error())                                     //nolint:errcheck
		os.Exit(1)
	}
	if strings.TrimSpace(message) == "" {
		fmt.Print("\n\n# something went wrong\n")
		return
	}
	message = strings.TrimSpace(message)
	if !dryRun {
		message = commit.ApplyPrefix(message, subjectPrefix(rc))
	}
	fmt.Print(message)
}

func subjectPrefix(rc agentrc.Config) string {
	template := strings.TrimSpace(os.Getenv("GIT_AI_PREFIX"))
	if template == "" {
		template = rc.Prefix
	}
	if template == "" {
		return ""
	}
	branch, _ := git.CurrentBranch()
	return commit.ResolvePrefix(template, branch)
}
