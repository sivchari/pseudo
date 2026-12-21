package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/pflag"
)

// ErrNoTags is returned when the repository has no tags.
var ErrNoTags = errors.New("no tags found")

// ErrMissingFlags is returned when --owner or --repo is empty.
var ErrMissingFlags = errors.New("--owner and --repo are required")

type config struct {
	owner string
	repo  string
	sha   string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI and returns the process exit code.
// It is separate from main so that deferred cleanup runs before os.Exit.
func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseArgs(args, stderr)
	if err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return 0
		}
		fmt.Fprintln(stderr, "pseudo:", err)
		return 1
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := cfg.run(ctx, github.NewClient(nil), stdout); err != nil {
		fmt.Fprintln(stderr, "pseudo:", err)
		return 1
	}
	return 0
}

// parseArgs parses command-line arguments (without the program name).
// Positional arguments are ignored, so the legacy "pseudo pseudo --owner O ..."
// form keeps working. Usage is written to out.
func parseArgs(args []string, out io.Writer) (*config, error) {
	cfg := &config{}
	fs := pflag.NewFlagSet("pseudo", pflag.ContinueOnError)
	fs.SetOutput(out)
	fs.Usage = func() {
		fmt.Fprintln(out, "pseudos generates pseudo version of the given URL")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Usage: pseudo --owner OWNER --repo REPO [--sha SHA]")
		fmt.Fprintln(out)
		fmt.Fprint(out, fs.FlagUsages())
	}
	fs.StringVar(&cfg.owner, "owner", "", "owner of the repository")
	fs.StringVar(&cfg.repo, "repo", "", "repository name")
	fs.StringVar(&cfg.sha, "sha", "", "commit sha")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if cfg.owner == "" || cfg.repo == "" {
		fs.Usage()
		return nil, ErrMissingFlags
	}
	return cfg, nil
}

func (c *config) run(ctx context.Context, client *github.Client, stdout io.Writer) error {
	if c.sha == "" {
		tags, _, err := client.Repositories.ListTags(ctx, c.owner, c.repo, nil)
		if err != nil {
			return err
		}
		if len(tags) == 0 {
			return ErrNoTags
		}
		fmt.Fprintln(stdout, tags[0].GetName())
		return nil
	}
	commit, _, err := client.Git.GetCommit(ctx, c.owner, c.repo, c.sha)
	if err != nil {
		return err
	}
	sha := commit.GetSHA()
	if len(sha) < 12 {
		return fmt.Errorf("unexpected commit sha %q", sha)
	}
	date := commit.GetCommitter().GetDate()
	fmt.Fprintf(stdout, "v0.0.0-%s-%s\n", date.Format("20060102150405"), sha[:12])
	return nil
}
