// Package application holds doctor's use case. It owns the gateway interfaces its checks need
// and depends on nothing but the standard library, mo, doctor's own domain, and the pure shared
// modules (ADR-003).
package application

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/samber/mo"

	"github.com/lividlabs/codefall/cli/internal/doctor/internal/domain"
	"github.com/lividlabs/codefall/cli/internal/shared/manifest"
	"github.com/lividlabs/codefall/cli/internal/shared/settings"
)

// FileSystem is the doctor's view of the working directory (one gateway role).
type FileSystem interface {
	// DirExists reports whether path exists and is a directory.
	DirExists(path string) (bool, error)
	// Exists reports whether anything is at path — a file, a directory, or a link.
	Exists(path string) (bool, error)
	// ReadFile returns a file's bytes. A missing file satisfies errors.Is(err, fs.ErrNotExist).
	ReadFile(path string) ([]byte, error)
}

// CommandRunner locates and runs the external tools codefall depends on (one gateway role).
type CommandRunner interface {
	// LookPath returns where a tool lives, or None when it is not on PATH. There is no useful "why"
	// behind a missing binary, so this is an Option and not an error (ADR-GO-03).
	LookPath(name string) mo.Option[string]
	// Run executes a tool and waits for it. A non-zero exit is a normal result; the error is
	// reserved for a command that could not be started at all.
	Run(ctx context.Context, dir, name string, args ...string) (CommandResult, error)
}

// CommandResult is what one external command produced.
type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Diagnose inspects a working directory and reports what codefall needs and what is missing. It
// reports and never repairs — every unmet check carries the remedy as text, and `codefall project
// init` or `codefall project upgrade` is what runs them.
type Diagnose struct {
	files  FileSystem
	runner CommandRunner
}

// NewDiagnose builds the use case over its two gateways.
func NewDiagnose(files FileSystem, runner CommandRunner) *Diagnose {
	return &Diagnose{files: files, runner: runner}
}

// setupCommand is the command that puts right what codefall installs: `codefall project upgrade`
// for a project a finished run has recorded in .codefall/manifest.json, and `codefall project init`
// for one no run has, because upgrade refuses the second and init refuses the first (ADR-010). A
// manifest that cannot be stat'd is read as present, which names upgrade; upgrade then says what is
// wrong with it.
func (d *Diagnose) setupCommand(dir string) string {
	there, err := d.files.Exists(filepath.Join(dir, manifest.Name))
	if err == nil && !there {
		return "codefall project init"
	}

	return "codefall project upgrade"
}

// Run executes every check that is worth running and returns the report. A check whose prerequisite
// failed is skipped and absent from the report. The error return is for a cancelled context only:
// an unreachable tool or an unreadable file is a finding, not a failure to diagnose.
func (d *Diagnose) Run(ctx context.Context, dir string) (domain.Report, error) {
	var results []domain.Result

	groups := []func(context.Context, string, []domain.Result) []domain.Result{
		d.settings,
		d.harnesses,
		d.agents,
		d.local,
		d.testing,
		d.git,
		d.beads,
	}

	if d.usesGitHub(dir) {
		groups = append(groups, d.github)
	}

	for _, group := range groups {
		if err := ctx.Err(); err != nil {
			return domain.Report{}, fmt.Errorf("diagnose: %w", err)
		}

		results = group(ctx, dir, results)
	}

	return domain.NewReport(results...), nil
}

// usesGitHub reports whether the project's remote is on GitHub, which is what decides whether the
// checks on gh run: codefall needs gh for a GitHub remote and for nothing else. A directory with no
// settings, or with settings that cannot be read, is checked as a GitHub project, because init asks
// for gh there unless it is told otherwise.
func (d *Diagnose) usesGitHub(dir string) bool {
	doc, read := d.settingsDocument(dir)

	return !read || settings.RemoteHost(doc) == settings.RemoteHostGitHub
}

// Prerequisites runs the checks about the machine and none about the directory: that git and bd are
// on PATH, and, when gitHub is true, that gh is on PATH, logged in to github.com, and holding a
// token with the scopes codefall needs. gitHub is whether the project has a GitHub remote, which the
// caller knows and the directory may not say yet. They are the checks `codefall project init` and
// `codefall project create` run before their first step. The other checks describe an install, and
// fail on a directory init has not set up yet.
//
// dir is where the tools are run, and nothing is read from it. The error return is for a cancelled
// context only, as it is for Run.
func (d *Diagnose) Prerequisites(ctx context.Context, dir string, gitHub bool) (domain.Report, error) {
	var results []domain.Result

	groups := []func(context.Context, string, []domain.Result) []domain.Result{
		d.git,
		func(ctx context.Context, dir string, results []domain.Result) []domain.Result {
			results, _ = d.beadsInstalled(ctx, dir, results)

			return results
		},
	}

	if gitHub {
		groups = append(groups, d.github)
	}

	for _, group := range groups {
		if err := ctx.Err(); err != nil {
			return domain.Report{}, fmt.Errorf("prerequisites: %w", err)
		}

		results = group(ctx, dir, results)
	}

	// A run cancelled while gh was answering has a failed check that says nothing about the machine,
	// and the caller refuses to start on a failed check.
	if err := ctx.Err(); err != nil {
		return domain.Report{}, fmt.Errorf("prerequisites: %w", err)
	}

	return domain.NewReport(results...), nil
}
