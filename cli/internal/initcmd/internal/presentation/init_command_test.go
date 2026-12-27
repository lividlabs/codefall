package presentation

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"charm.land/huh/v2"
	"github.com/samber/mo"
	"github.com/spf13/cobra"

	"github.com/lividlabs/codefall/cli/internal/initcmd/internal/application"
	"github.com/lividlabs/codefall/cli/internal/initcmd/internal/domain"
	"github.com/lividlabs/codefall/cli/internal/shared/buildinfo"
	"github.com/lividlabs/codefall/cli/internal/shared/harness"
	"github.com/lividlabs/codefall/cli/internal/shared/settings"
	"github.com/lividlabs/codefall/cli/internal/shared/ui"
)

type fakeInitialize struct {
	report      domain.Report
	err         error
	exists      bool
	existsErr   error
	manifest    bool
	suggestion  mo.Option[string]
	root        mo.Option[string]
	installed   mo.Option[application.Installation]
	harnesses   mo.Option[[]string]
	testDir     mo.Option[string]
	remoteHost  mo.Option[string]
	formers     []string
	breaking    mo.Option[[]application.BreakingRelease]
	breakingErr error

	got       application.Request
	ran       bool
	suggested bool
}

func (f *fakeInitialize) Run(
	_ context.Context, request application.Request, observer application.Observer,
) (domain.Report, error) {
	f.got, f.ran = request, true

	for _, result := range f.report.Results() {
		observer.StepStarted(result.Step)
		observer.StepFinished(result)
	}

	return f.report, f.err
}

func (f *fakeInitialize) SettingsExist(string) (bool, error) {
	return f.exists, f.existsErr
}

// ManifestExists on the fake reports no finished run unless a test says otherwise: init's tests
// are about a project with nothing recorded, and upgrade's set it.
func (f *fakeInitialize) ManifestExists(string) (bool, error) {
	return f.manifest, f.existsErr
}

// Installed on the fake reports nothing applied before unless a test says otherwise — to the gate
// that reads first install, so the upgrade confirmation is skipped and the survey is reached only
// through the settings-exists logic.
func (f *fakeInitialize) Installed(string) (mo.Option[application.Installation], error) {
	return f.installed, nil
}

// ChosenHarnesses reports what a settled project's settings record. None is the answer for a project
// with no settings, and for one whose settings predate the field.
func (f *fakeInitialize) ChosenHarnesses(string) (mo.Option[[]string], error) {
	return f.harnesses, nil
}

// DeclaredTestDir reports the testing root a settled project's settings declare. None is the answer
// for a project with no settings, and for one whose settings predate the block.
func (f *fakeInitialize) DeclaredTestDir(string) (mo.Option[string], error) {
	return f.testDir, nil
}

// RecordedRemoteHost reports which remote a settled project's settings record. None is the answer for
// a project with no settings, and for one whose settings predate the field.
func (f *fakeInitialize) RecordedRemoteHost(string) (mo.Option[string], error) {
	return f.remoteHost, nil
}

// FormerHarnessNames reports the old harness spellings a settled project's files carry. None is the
// answer unless a test says otherwise.
func (f *fakeInitialize) FormerHarnessNames(string) ([]string, error) {
	return f.formers, nil
}

// BreakingChanges on the fake answers what a test seeded: None, the default, is a range that could
// not be determined.
func (f *fakeInitialize) BreakingChanges(string, string) (mo.Option[[]application.BreakingRelease], error) {
	return f.breaking, f.breakingErr
}

func (f *fakeInitialize) SuggestIssuesRepo(context.Context, string) mo.Option[string] {
	f.suggested = true

	return f.suggestion
}

func (f *fakeInitialize) RepositoryRoot(context.Context, string) mo.Option[string] {
	return f.root
}

func newFakeInitialize() *fakeInitialize {
	return &fakeInitialize{
		report:     domain.NewReport(domain.SettingsStep.Done("wrote .codefall/project.json (tracker: beads)")),
		suggestion: mo.None[string](),
		root:       mo.None[string](),
		installed:  mo.None[application.Installation](),
		harnesses:  mo.None[[]string](),
		testDir:    mo.None[string](),
		breaking:   mo.None[[]application.BreakingRelease](),
	}
}

// run executes the command against a fake use case and returns everything it wrote.
//
// stdin is forced to answer "not a terminal", which is the path a script, CI, and an agent take —
// and the only one a test can take, because a form needs a terminal (ADR-002).
//
// CLICOLOR_FORCE and TTY_FORCE are cleared so a developer's forced-colour environment cannot leak
// ANSI into the buffer: colorprofile honours both regardless of whether the writer is a terminal.
//
// The machine has every prerequisite; runChecking is for a test about one that does not.
func run(t *testing.T, initialize InitializeUseCase, args ...string) (string, error) {
	t.Helper()

	return runChecking(t, initialize, ready, args...)
}

// ready is the prerequisite check on a machine that has everything.
func ready(context.Context, io.Writer, bool) error { return nil }

// runChecking is run with the prerequisite check a test chooses.
func runChecking(
	t *testing.T, initialize InitializeUseCase, prerequisites Prerequisites, args ...string,
) (string, error) {
	t.Helper()

	return runCommand(t, NewInitCommand(initialize, prerequisites), args...)
}

// runUpgradeCommand is run for `codefall project upgrade`.
func runUpgradeCommand(t *testing.T, initialize InitializeUseCase, args ...string) (string, error) {
	t.Helper()

	return runCommand(t, NewUpgradeCommand(initialize), args...)
}

func runCommand(t *testing.T, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()

	interactive(t, false)

	return execute(t, cmd, args...)
}

// execute runs a command and returns everything it wrote.
func execute(t *testing.T, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()
	t.Setenv("CLICOLOR_FORCE", "0")
	t.Setenv("TTY_FORCE", "0")

	var out bytes.Buffer

	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	// Fang sets both on the root in production, because it renders errors and usage itself.
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true

	err := cmd.Execute()

	return out.String(), err
}

// interactive decides what the command believes about stdin for the length of one test.
func interactive(t *testing.T, yes bool) {
	t.Helper()

	previous := stdinIsTerminal
	stdinIsTerminal = func() bool { return yes }

	t.Cleanup(func() { stdinIsTerminal = previous })
}

func TestInitCommandPassesTheFlagsToTheUseCase(t *testing.T) {
	initialize := newFakeInitialize()

	if _, err := run(t, initialize,
		"--tracker", "github",
		"--issues-repo", "lividlabs/codefall-cli",
		"--issues-project", "3",
		"--harness", "claude",
		"--test-dir=e2e",
	); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}

	want := application.Request{
		Dir:           dir,
		RemoteHost:    settings.RemoteHostGitHub,
		Tracker:       settings.TrackerGitHub,
		IssuesRepo:    mo.Some("lividlabs/codefall-cli"),
		IssuesProject: mo.Some(3),
		Harnesses:     []string{harness.Claude},
		TestDir:       "e2e",
		CLIVersion:    buildinfo.Version(),
	}

	if !reflect.DeepEqual(initialize.got, want) {
		t.Errorf("request = %+v, want %+v", initialize.got, want)
	}

	// Every answer was on the command line, so there was nothing to ask gh either.
	if initialize.suggested {
		t.Error("asked gh for a repository, want it not asked when --issues-repo was given")
	}
}

func TestInitCommandLeavesTheOptionalValuesAbsent(t *testing.T) {
	initialize := newFakeInitialize()

	if _, err := run(t, initialize, "--tracker", "beads", "--harness", harness.Claude,
		"--test-dir"); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if want := []string{harness.Claude}; !slices.Equal(initialize.got.Harnesses, want) {
		t.Errorf("Harnesses = %q, want %q", initialize.got.Harnesses, want)
	}

	if initialize.got.IssuesRepo.IsPresent() || initialize.got.IssuesProject.IsPresent() {
		t.Errorf("request = %+v, want the GitHub values absent", initialize.got)
	}

	// Beads needs no repository, so gh is not asked about one.
	if initialize.suggested {
		t.Error("asked gh for a repository, want it not asked when the tracker is beads")
	}
}

func TestInitCommandRejects(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{
			name: "an unknown tracker",
			args: []string{"--tracker", "jira"},
			want: `unknown tracker "jira" (known trackers: beads, github)`,
		},
		{
			name: "a remote host codefall does not know",
			args: []string{"--tracker", "beads", "--remote-host", "git@github.com:o/app.git"},
			want: `unknown remote host "git@github.com:o/app.git" (known remote hosts: github, none)`,
		},
		{
			name: "the github tracker on a project without a remote",
			args: []string{"--remote-host", "none", "--tracker", "github"},
			want: "the --tracker github flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "a repository for issues on a project without a remote",
			args: []string{"--harness", harness.Claude, "--test-dir", "--remote-host", "none",
				"--issues-repo", "owner/name"},
			want: "the --issues-repo flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "a project number on a project without a remote",
			args: []string{"--remote-host", "none", "--issues-project", "3"},
			want: "the --issues-project flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "posting reviews to a pull request on a project without a remote",
			args: []string{"--remote-host", "none", "--review-post-to-pr"},
			want: "the --review-post-to-pr flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "a harness codefall cannot set up yet",
			args: []string{"--tracker", "beads", "--harness", "cursor"},
			want: `harness "cursor" is not supported yet (supported: agy, claude, codex, muse, opencode)`,
		},
		{
			name: "a repository that is not owner/name",
			args: []string{"--tracker", "github", "--issues-repo", "codefall-cli"},
			want: "owner/name",
		},
		{
			name: "a project number below one",
			args: []string{"--tracker", "github", "--issues-repo", "owner/name", "--issues-project", "0"},
			want: "the --issues-project flag must be a positive integer, not 0",
		},
		{
			name: "a repository on a tracker that has no use for one",
			args: []string{"--harness", harness.Claude, "--tracker", "beads", "--test-dir",
				"--issues-repo", "owner/name"},
			want: "the --issues-repo flag is only used with --tracker github",
		},
		{
			name: "a project number on a tracker that has no use for one",
			args: []string{"--harness", harness.Claude, "--tracker", "beads", "--test-dir",
				"--issues-project", "3"},
			want: "the --issues-project flag is only used with --tracker github",
		},
		{
			name: "a location that is neither here nor root",
			args: []string{"--tracker", "beads", "--location", "elsewhere"},
			want: `the --location flag must be here or root, not "elsewhere"`,
		},
		{
			name: "an argument",
			args: []string{"somewhere"},
			want: "unknown command",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initialize := newFakeInitialize()

			out, err := run(t, initialize, tc.args...)
			if err == nil {
				t.Fatalf("Execute = nil error, want one\n%s", out)
			}

			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to mention %q", err, tc.want)
			}

			if initialize.ran {
				t.Error("the use case ran, want the command to stop at the flag")
			}
		})
	}
}

// Without a terminal the command never waits for an answer that cannot arrive: it names the flag
// that would have supplied it (ADR-002).
func TestInitCommandWithoutATerminalNamesTheMissingFlag(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{
			// The harnesses are asked for first, so a run that names none hears about that before
			// anything else: nothing the run installs can be placed without them.
			name: "no harness",
			args: nil,
			want: "missing --harness (stdin is not a terminal)",
		},
		{
			name: "no tracker",
			args: []string{"--harness", harness.Claude},
			want: "missing --tracker (stdin is not a terminal)",
		},
		{
			name: "github without a repository",
			args: []string{"--harness", harness.Claude, "--tracker", "github"},
			want: "missing --issues-repo (stdin is not a terminal)",
		},
		{
			// The testing root has a default, and the default is what the survey offers rather than
			// what a script gets: where a project's cases live is a decision the project makes.
			name: "no testing root",
			args: []string{"--harness", harness.Claude, "--tracker", "beads"},
			want: "missing --test-dir (stdin is not a terminal): pass --test-dir for testing, " +
				"or --test-dir=<directory> for another",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initialize := newFakeInitialize()

			out, err := run(t, initialize, tc.args...)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("Execute error = %v, want %q\n%s", err, tc.want, out)
			}

			if initialize.ran {
				t.Error("the use case ran, want the command to stop before it")
			}
		})
	}
}

// A repository gh already knows is an answer, not a question: without a terminal it stands in for
// the flag rather than failing the run.
func TestInitCommandUsesTheRepositoryGHSuggests(t *testing.T) {
	initialize := newFakeInitialize()
	initialize.suggestion = mo.Some("lividlabs/codefall-cli")

	if _, err := run(t, initialize, "--harness", harness.Claude, "--tracker", "github",
		"--test-dir"); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if got, ok := initialize.got.IssuesRepo.Get(); !ok || got != "lividlabs/codefall-cli" {
		t.Errorf("IssuesRepo = %v, want Some(%q)", initialize.got.IssuesRepo, "lividlabs/codefall-cli")
	}
}

// Settings with no manifest behind them are a project set up before the manifest existed, and this is
// its one run of init: nothing is asked, because the answers are already on record, and the command
// does not fail on a missing flag either.
func TestInitCommandAsksNothingWhenSettingsAlreadyExist(t *testing.T) {
	initialize := newFakeInitialize()
	initialize.exists = true
	initialize.harnesses = mo.Some([]string{harness.Claude})
	initialize.report = domain.NewReport(
		domain.SettingsStep.Skipped(".codefall/project.json already exists"))

	out, err := run(t, initialize)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if initialize.got.Tracker != "" {
		t.Errorf("Tracker = %q, want it left empty", initialize.got.Tracker)
	}

	if initialize.suggested {
		t.Error("asked gh for a repository, want nothing asked when the settings are already there")
	}

	want := "- .codefall/project.json already exists\n" + nextStep + "\n"
	if out != want {
		t.Errorf("output =\n%q\nwant\n%q", out, want)
	}
}

// A manifest is a finished run's record, and init runs once: the second run is upgrade's, and init
// says so rather than doing upgrade's work under the wrong name.
func TestInitCommandRefusesAProjectThatIsAlreadySetUp(t *testing.T) {
	initialize := newFakeInitialize()
	initialize.exists = true
	initialize.manifest = true
	initialize.harnesses = mo.Some([]string{harness.Claude})

	_, err := run(t, initialize)
	if err == nil || !strings.Contains(err.Error(), "run codefall project upgrade") {
		t.Fatalf("Execute error = %v, want it to name codefall project upgrade", err)
	}

	if initialize.ran {
		t.Error("the use case ran, want the command to stop before it")
	}
}

func TestInitCommandPrintsALineForEachFinishedStepAndWhatToRunNext(t *testing.T) {
	initialize := newFakeInitialize()
	initialize.report = domain.NewReport(
		domain.SettingsStep.Done("wrote .codefall/project.json (tracker: beads)"),
		domain.ExtensionStep.Skipped(
			"the codefall marketplace is declared and codefall@codefall enabled in .claude/settings.json"),
	)

	out, err := run(t, initialize, "--tracker", "beads", "--harness", harness.Claude,
		"--test-dir")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	// New settings carry the default agents entry, so the run says where another harness is added.
	want := "✓ wrote .codefall/project.json (tracker: beads)\n" +
		"- the codefall marketplace is declared and codefall@codefall enabled in .claude/settings.json\n" +
		"To add another harness as a reviewer, run /codefall-equip agents.\n" +
		nextStep + "\n"
	if out != want {
		t.Errorf("output =\n%q\nwant\n%q", out, want)
	}
}

func TestInitCommandWrapsAUseCaseError(t *testing.T) {
	failure := errors.New("settings: no space left on device")

	initialize := newFakeInitialize()
	initialize.report = domain.NewReport()
	initialize.err = failure

	out, err := run(t, initialize, "--tracker", "beads", "--harness", harness.Claude,
		"--test-dir")
	if !errors.Is(err, failure) {
		t.Fatalf("Execute error = %v, want it to wrap %v", err, failure)
	}

	if !strings.HasPrefix(err.Error(), "init: ") {
		t.Errorf("error = %q, want it to say which command failed", err)
	}

	if out != "" {
		t.Errorf("output = %q, want nothing printed", out)
	}
}

func TestInitCommandReportsSettingsItCannotRead(t *testing.T) {
	initialize := newFakeInitialize()
	initialize.existsErr = errors.New("permission denied")

	if _, err := run(t, initialize, "--tracker", "beads", "--harness", harness.Claude,
		"--test-dir"); err == nil ||
		!strings.Contains(err.Error(), "permission denied") {
		t.Errorf("Execute error = %v, want it to carry the read failure", err)
	}
}

// The marks are the only styled part of a line, and they degrade to plain text when nothing is
// reading them as a terminal.
func TestStepLine(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result domain.StepResult
		want   string
	}{
		{
			name:   "a step that did its work",
			result: domain.SettingsStep.Done("wrote .codefall/project.json (tracker: beads)"),
			want:   "✓ wrote .codefall/project.json (tracker: beads)",
		},
		{
			name:   "a step that found its work done",
			result: domain.SettingsStep.Skipped(".codefall/project.json already exists"),
			want:   "- .codefall/project.json already exists",
		},
		{
			name:   "an outcome from nowhere",
			result: domain.StepResult{Outcome: domain.Outcome(42), Detail: "nothing to say"},
			want:   "? nothing to say",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := stripANSI(stepLine(tc.result)); got != tc.want {
				t.Errorf("stepLine() = %q, want %q", got, tc.want)
			}

			if want := outcomeStyle(tc.result.Outcome).Render(glyph(tc.result.Outcome)); !strings.HasPrefix(
				stepLine(tc.result), want+" ") {
				t.Errorf("stepLine() = %q, want it to open with the styled mark %q", stepLine(tc.result), want)
			}
		})
	}
}

// Dimming is invisible to the command tests, because the colorprofile writer strips it before the
// buffer sees it. Assert it against the styled string.
func TestTheClosingLineIsFaint(t *testing.T) {
	const faintAttr = "\x1b[2"

	line := ui.Style(ui.ToneFaint).Render(nextStep)
	if !strings.Contains(line, faintAttr) || !strings.Contains(line, nextStep) {
		t.Errorf("the closing line = %q, want %q dimmed", line, nextStep)
	}
}

func TestValidateProject(t *testing.T) {
	for _, value := range []string{"", "   ", "1", "42"} {
		if err := validateProject(value); err != nil {
			t.Errorf("validateProject(%q) = %v, want nil", value, err)
		}
	}

	for _, value := range []string{"0", "-1", "three", "1.5"} {
		if err := validateProject(value); err == nil {
			t.Errorf("validateProject(%q) = nil, want an error", value)
		}
	}
}

// Huh v2 has no disabled option, so the two trackers that are only announced are refused here.
func TestAvailableTracker(t *testing.T) {
	for _, tracker := range settings.Trackers() {
		if err := availableTracker(tracker); err != nil {
			t.Errorf("availableTracker(%q) = %v, want nil", tracker, err)
		}
	}

	for _, tc := range []struct{ tracker, want string }{
		{trackerJira, "codefall cannot use Jira yet"},
		{trackerLinear, "codefall cannot use Linear yet"},
		{"nonsense", "unknown tracker"},
	} {
		err := availableTracker(tc.tracker)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("availableTracker(%q) = %v, want it to mention %q", tc.tracker, err, tc.want)
		}
	}
}

// The spinner itself belongs to the shared UI module and is tested there. What is left here is the
// half init owns: that a step starting renames the label, and a step finishing becomes a line.
func TestProgressObserverReportsEachStep(t *testing.T) {
	progress := &recordingProgress{}
	observer := progressObserver{progress: progress}

	observer.StepStarted(domain.SettingsStep)

	result := domain.SettingsStep.Done("wrote .codefall/project.json (tracker: beads)")
	observer.StepFinished(result)

	if want := domain.SettingsStep.Title + "…"; len(progress.labels) != 1 || progress.labels[0] != want {
		t.Errorf("labels = %q, want %q", progress.labels, []string{want})
	}

	if want := stepLine(result); len(progress.lines) != 1 || progress.lines[0] != want {
		t.Errorf("lines = %q, want %q", progress.lines, []string{want})
	}
}

type recordingProgress struct {
	labels []string
	lines  []string
}

func (p *recordingProgress) Label(label string) { p.labels = append(p.labels, label) }

func (p *recordingProgress) Line(line string) { p.lines = append(p.lines, line) }

// stripANSI removes the escape sequences lipgloss renders, which the colorprofile writer would
// normally downsample away on its way to a non-terminal.
func stripANSI(s string) string {
	var b strings.Builder

	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}

			continue
		}

		b.WriteByte(s[i])
	}

	return b.String()
}

// Below the repository root the run installs where it is told to. Without a terminal and without the
// flag there is nobody to ask, so the command names the flag and says why it is needed.
func TestInitCommandBelowTheRepositoryRoot(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}

	for _, tc := range []struct {
		name    string
		args    []string
		wantDir string
		wantErr string
	}{
		{name: "here", args: []string{"--location", "here"}, wantDir: cwd},
		{name: "the root", args: []string{"--location", "root"}, wantDir: "/repo"},
		{name: "no answer", wantErr: "missing --location (stdin is not a terminal; " + cwd +
			" is below the repository root at /repo)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initialize := newFakeInitialize()
			initialize.root = mo.Some("/repo")

			args := append([]string{"--tracker", "beads", "--harness", harness.Claude,
				"--test-dir"}, tc.args...)

			out, err := run(t, initialize, args...)

			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("Execute error = %v, want %q\n%s", err, tc.wantErr, out)
				}

				if initialize.ran {
					t.Error("the use case ran, want the command to stop before it")
				}

				return
			}

			if err != nil {
				t.Fatalf("Execute: %v\n%s", err, out)
			}

			if initialize.got.Dir != tc.wantDir {
				t.Errorf("Dir = %q, want %q", initialize.got.Dir, tc.wantDir)
			}
		})
	}
}

// At the root there is no choice to make, so a run neither asks nor needs the flag.
func TestInitCommandAtTheRepositoryRootNeedsNoLocation(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}

	initialize := newFakeInitialize()

	if _, err := run(t, initialize, "--tracker", "beads", "--harness", harness.Claude,
		"--test-dir"); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if initialize.got.Dir != cwd {
		t.Errorf("Dir = %q, want the working directory %q", initialize.got.Dir, cwd)
	}
}

// Several harnesses arrive either way a repeatable flag can be written, so a scripted run is not
// forced into one shape of the same answer.
func TestInitCommandTakesSeveralHarnesses(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{
			name: "the flag repeated",
			args: []string{"--harness", harness.Claude, "--harness", harness.Codex},
		},
		{
			name: "one flag, the names separated by commas",
			args: []string{"--harness", harness.Claude + "," + harness.Codex},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initialize := newFakeInitialize()

			args := append([]string{"--tracker", "beads", "--test-dir"}, tc.args...)

			if _, err := run(t, initialize, args...); err != nil {
				t.Fatalf("Execute: %v", err)
			}

			if want := []string{harness.Claude, harness.Codex}; !slices.Equal(initialize.got.Harnesses, want) {
				t.Errorf("Harnesses = %q, want %q", initialize.got.Harnesses, want)
			}
		})
	}
}

// Settings that record no harnesses are a file written before the field existed. There is nothing to
// install for and nothing to read it from, so the run says which flag would answer it rather than
// choosing a harness on the project's behalf.
func TestInitCommandRefusesSettingsThatRecordNoHarnesses(t *testing.T) {
	initialize := newFakeInitialize()
	initialize.exists = true

	_, err := run(t, initialize)
	if err == nil || !strings.Contains(err.Error(), "record no harnesses") {
		t.Fatalf("Execute error = %v, want it to say the settings record none", err)
	}

	if initialize.ran {
		t.Error("the use case ran, want the command to stop before it")
	}
}

// The flag takes a former spelling as well, and the run is asked for the harness under the name it has
// now: a script written before the rename keeps working, and nothing downstream sees the old name.
func TestInitCommandReadsAFormerHarnessNameAsTheCurrentOne(t *testing.T) {
	initialize := newFakeInitialize()

	args := []string{"--tracker", "beads", "--test-dir",
		"--harness", "claude-code,antigravity"}
	if _, err := run(t, initialize, args...); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if want := []string{harness.Claude, harness.Agy}; !slices.Equal(initialize.got.Harnesses, want) {
		t.Errorf("Harnesses = %q, want %q", initialize.got.Harnesses, want)
	}
}

// The flag alone is the usual root, chosen out loud: a run with nobody to ask may not leave the
// testing root out, and should not have to spell the name most projects take.
func TestInitCommandTakesTheUsualTestingRootFromTheFlagAlone(t *testing.T) {
	initialize := newFakeInitialize()

	if _, err := run(t, initialize, "--tracker", "beads", "--harness", harness.Claude, "--test-dir"); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if initialize.got.TestDir != settings.DefaultTestDir {
		t.Errorf("TestDir = %q, want %q", initialize.got.TestDir, settings.DefaultTestDir)
	}
}

// A flag that may stand alone does not take the word after it, so `--test-dir e2e` would be the
// usual root and a stray argument. The run stops and says how the directory is written instead.
func TestInitCommandSaysHowToNameATestingRootWrittenAfterASpace(t *testing.T) {
	initialize := newFakeInitialize()

	_, err := run(t, initialize, "--tracker", "beads", "--harness", harness.Claude, "--test-dir", "e2e")
	if err == nil || !strings.Contains(err.Error(), "--test-dir=e2e") {
		t.Errorf("Execute error = %v, want it to give --test-dir=e2e", err)
	}

	if initialize.ran {
		t.Error("the use case ran, want the command to stop at the stray word")
	}
}

// A root that is not a relative path inside the project is refused where the person typed it, in
// terms of the flag rather than of the settings field it would have filled.
func TestInitCommandRejectsATestingRootOutsideTheProject(t *testing.T) {
	for _, dir := range []string{"/srv/testing", "../testing"} {
		initialize := newFakeInitialize()

		_, err := run(t, initialize, "--tracker", "beads", "--harness", harness.Claude, "--test-dir="+dir)
		if err == nil || !strings.Contains(err.Error(), "relative path inside the project") {
			t.Errorf("Execute error for %q = %v, want it to refuse the path", dir, err)
		}

		if initialize.ran {
			t.Errorf("the use case ran for %q, want the command to stop at the flag", dir)
		}
	}
}

// Every harness the survey offers is written the way its makers write it. A harness added to the
// shared module and not labelled here fails this test rather than reaching a person as a bare
// identifier.
func TestEveryHarnessHasASurveyLabel(t *testing.T) {
	for _, name := range harness.All() {
		if label, ok := harnessLabels[name]; !ok || label == "" {
			t.Errorf("harnessLabels[%q] = %q, want a label", name, label)
		}
	}

	if got := harnessLabel("cursor"); got != "cursor" {
		t.Errorf("harnessLabel of an unlabelled harness = %q, want %q", got, "cursor")
	}
}

// Huh accepts an empty multi-select, so the field's own validation is what makes the question
// unskippable — and leaving it unanswered is the one thing the survey must not allow, because there
// is nothing to install for.
func TestAtLeastOneHarness(t *testing.T) {
	if err := atLeastOneHarness(nil); err == nil {
		t.Error("atLeastOneHarness(nil) = nil, want an error")
	}

	if err := atLeastOneHarness([]string{harness.Claude}); err != nil {
		t.Errorf("atLeastOneHarness of one harness = %v, want nil", err)
	}
}

// missingBeads is a prerequisite check that found one failure: it writes what doctor would and
// returns the count. called records whether the command reached it.
func missingBeads(called *bool) Prerequisites {
	return func(_ context.Context, w io.Writer, _ bool) error {
		*called = true

		_, _ = io.WriteString(w, "[✗] Beads\n╰─ ✗ bd is not on PATH\n   ╰─ fix: brew install beads\n")

		return errors.New("1 prerequisite check failed")
	}
}

// A machine missing a prerequisite is refused before anything is asked or written: gh is not asked
// for a repository, the use case does not run, and what the check wrote about each failure reaches
// the reader above the error.
func TestInitCommandRefusesToStartWhenAPrerequisiteFails(t *testing.T) {
	initialize := newFakeInitialize()

	var called bool

	out, err := runChecking(t, initialize, missingBeads(&called), "--harness", "claude", "--tracker", "github")
	if err == nil {
		t.Fatalf("Execute: want an error, got nil\n%s", out)
	}

	if got, want := err.Error(), "init: 1 prerequisite check failed"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}

	if !strings.Contains(out, "fix: brew install beads") {
		t.Errorf("output does not carry the check's own lines:\n%s", out)
	}

	if initialize.ran || initialize.suggested {
		t.Errorf("ran = %v, asked gh = %v, want neither", initialize.ran, initialize.suggested)
	}
}

// A project whose settings are already on record still initialises Beads, so it is checked too.
func TestInitCommandChecksPrerequisitesWhenSettingsAlreadyExist(t *testing.T) {
	initialize := newFakeInitialize()
	initialize.exists = true
	initialize.harnesses = mo.Some([]string{harness.Claude})

	var called bool

	if _, err := runChecking(t, initialize, missingBeads(&called)); err == nil {
		t.Fatal("Execute: want an error, got nil")
	}

	if !called || initialize.ran {
		t.Errorf("checked = %v, ran = %v, want the check made and the run refused", called, initialize.ran)
	}
}

// The refusals that cost nothing come first: a project that is upgrade's is told so on a machine
// with no gh, because upgrade does not need one, and a mistyped flag is not answered with a list of
// tools.
func TestInitCommandChecksPrerequisitesAfterTheRefusalsThatNeedNoTool(t *testing.T) {
	for _, tc := range []struct {
		name     string
		manifest bool
		args     []string
		want     string
	}{
		{name: "already set up", manifest: true, args: []string{"--harness", "claude"}, want: "codefall project upgrade"},
		{name: "unknown tracker", args: []string{"--tracker", "nope"}, want: "unknown tracker"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initialize := newFakeInitialize()
			initialize.manifest = tc.manifest

			var called bool

			_, err := runChecking(t, initialize, missingBeads(&called), tc.args...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want one containing %q", err, tc.want)
			}

			if called {
				t.Error("the prerequisite check ran, want the cheaper refusal first")
			}
		})
	}
}

// A check stopped with Ctrl-C is the same event as any other cancelled init.
func TestInitCommandReportsACancelledPrerequisiteCheckAsCancelled(t *testing.T) {
	initialize := newFakeInitialize()

	_, err := runChecking(t, initialize,
		func(context.Context, io.Writer, bool) error { return context.Canceled },
		"--harness", "claude", "--tracker", "beads")
	if !errors.Is(err, initKind.cancelled) {
		t.Fatalf("error = %v, want %v", err, initKind.cancelled)
	}

	if initialize.ran {
		t.Error("the use case ran, want nothing done")
	}
}

// machineWithoutGH is a prerequisite check on a machine that has git and bd and no gh: it refuses
// exactly when it is told the project has a GitHub remote. asked records what each call was told.
func machineWithoutGH(asked *[]bool) Prerequisites {
	return func(_ context.Context, w io.Writer, gitHub bool) error {
		*asked = append(*asked, gitHub)

		if !gitHub {
			return nil
		}

		_, _ = io.WriteString(w, "[✗] GitHub CLI\n╰─ ✗ gh is not on PATH\n   ╰─ fix: brew install gh\n")

		return errors.New("1 prerequisite check failed")
	}
}

// answering makes the command believe a person is there, and gives their answer to which remote the
// project uses. It returns how many times the question was asked.
func answering(t *testing.T, host string) *int {
	t.Helper()

	interactive(t, true)

	asked, previous := 0, askRemoteHost
	askRemoteHost = func(context.Context) (string, error) {
		asked++

		return host, nil
	}

	t.Cleanup(func() { askRemoteHost = previous })

	return &asked
}

// The rule the setting exists for: gh is needed if and only if the project has a GitHub remote. A
// run that says nothing and has nobody to ask is one written before the flag existed, and it means
// GitHub, as it did then.
func TestInitCommandNeedsGHOnlyForAGitHubRemote(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		refused bool
	}{
		{name: "none", args: []string{"--remote-host", "none", "--tracker", "beads"}},
		{name: "github", args: []string{"--remote-host", "github", "--tracker", "beads"}, refused: true},
		{name: "no flag", args: []string{"--tracker", "beads"}, refused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initialize := newFakeInitialize()

			var asked []bool

			out, err := runChecking(t, initialize, machineWithoutGH(&asked),
				append([]string{"--harness", harness.Claude, "--test-dir"}, tc.args...)...)

			// With the answer known, every tool is checked in one pass.
			if want := []bool{tc.refused}; !slices.Equal(asked, want) {
				t.Errorf("the check was told %v, want %v", asked, want)
			}

			if !tc.refused {
				if err != nil {
					t.Fatalf("Execute: %v\n%s", err, out)
				}

				if initialize.got.RemoteHost != settings.RemoteHostNone {
					t.Errorf("RemoteHost = %q, want %q", initialize.got.RemoteHost, settings.RemoteHostNone)
				}

				return
			}

			if err == nil || err.Error() != "init: 1 prerequisite check failed" {
				t.Fatalf("Execute error = %v, want the run refused\n%s", err, out)
			}

			if !strings.Contains(out, "fix: brew install gh") || initialize.ran {
				t.Errorf("ran = %v, output =\n%s\nwant the fix and no run", initialize.ran, out)
			}
		})
	}
}

// Beads is the only tracker a project without a remote can use, so a run that says none does not
// have to name it, and gh is not asked for a repository.
func TestInitCommandWithoutARemoteTakesTheBeadsTracker(t *testing.T) {
	initialize := newFakeInitialize()

	if _, err := run(t, initialize, "--remote-host", "none", "--harness", harness.Claude, "--test-dir"); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if initialize.got.Tracker != settings.TrackerBeads {
		t.Errorf("Tracker = %q, want %q", initialize.got.Tracker, settings.TrackerBeads)
	}

	if initialize.suggested {
		t.Error("asked gh for a repository, want it not asked on a project without a remote")
	}
}

// With a person there and nothing on the command line that settles it, git and bd are checked, the
// person is asked, and gh is checked when the answer is GitHub.
func TestInitCommandAsksWhichRemoteTheProjectUses(t *testing.T) {
	args := []string{"--harness", harness.Claude, "--tracker", "beads", "--test-dir"}

	t.Run("none", func(t *testing.T) {
		initialize := newFakeInitialize()
		questions := answering(t, settings.RemoteHostNone)

		var asked []bool

		if out, err := execute(t, NewInitCommand(initialize, machineWithoutGH(&asked)), args...); err != nil {
			t.Fatalf("Execute: %v\n%s", err, out)
		}

		if want := []bool{false}; *questions != 1 || !slices.Equal(asked, want) {
			t.Errorf("asked %d times and checked %v, want once and %v", *questions, asked, want)
		}

		if initialize.got.RemoteHost != settings.RemoteHostNone {
			t.Errorf("RemoteHost = %q, want the answer", initialize.got.RemoteHost)
		}
	})

	t.Run("github", func(t *testing.T) {
		initialize := newFakeInitialize()
		questions := answering(t, settings.RemoteHostGitHub)

		var asked []bool

		_, err := execute(t, NewInitCommand(initialize, machineWithoutGH(&asked)), args...)
		if err == nil || initialize.ran {
			t.Fatalf("error = %v, ran = %v, want the run refused", err, initialize.ran)
		}

		if want := []bool{false, true}; *questions != 1 || !slices.Equal(asked, want) {
			t.Errorf("asked %d times and checked %v, want once and %v", *questions, asked, want)
		}
	})
}

// A flag that needs a remote answers the question, because the only other answer is that there is
// none. The person is not asked, and gh is checked with the other tools. Each run stops at that check,
// so no case has to answer the rest of the survey.
func TestInitCommandDoesNotAskAboutTheRemoteWhenAFlagSettlesIt(t *testing.T) {
	for _, args := range [][]string{
		{"--tracker", "github"},
		{"--issues-repo", "owner/name"},
		{"--issues-project", "3"},
		{"--review-post-to-pr"},
	} {
		t.Run(args[0], func(t *testing.T) {
			questions := answering(t, settings.RemoteHostNone)

			var asked []bool

			if _, err := execute(t, NewInitCommand(newFakeInitialize(), machineWithoutGH(&asked)), args...); err == nil {
				t.Fatal("Execute: want the run refused for want of gh, got nil")
			}

			if want := []bool{true}; *questions != 0 || !slices.Equal(asked, want) {
				t.Errorf("asked %d times and checked %v, want no question and %v", *questions, asked, want)
			}
		})
	}
}

// Turning review posting off needs no remote, so it goes with a project that has none.
func TestInitCommandWithoutARemoteTakesReviewPostingTurnedOff(t *testing.T) {
	if out, err := run(t, newFakeInitialize(), "--remote-host", "none", "--harness", harness.Claude,
		"--test-dir", "--review-post-to-pr=false"); err != nil {
		t.Fatalf("Execute: %v\n%s", err, out)
	}
}

// A project without a remote has no pull request to post a review to, so the survey does not ask
// about one. The form runs for real, in the screen-reader mode, with one question to answer: it reads
// the process's own stdin and writes to its stdout, so both are files for the length of the test.
func TestSurveyAsksAboutReviewPostingOnlyWithARemote(t *testing.T) {
	const question = "Let codefall-review post its findings"

	for _, tc := range []struct {
		name    string
		request application.Request
		asked   bool
	}{
		{
			name: "none",
			request: application.Request{RemoteHost: settings.RemoteHostNone, Tracker: settings.TrackerBeads,
				Harnesses: []string{harness.Claude}},
		},
		{
			name: "github",
			request: application.Request{RemoteHost: settings.RemoteHostGitHub, Tracker: settings.TrackerBeads,
				Harnesses: []string{harness.Claude}, TestDir: settings.DefaultTestDir},
			asked: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ACCESSIBLE", "1")

			// "n" is a no to the review question and a directory to the testing root's.
			in := filepath.Join(t.TempDir(), "in")
			if err := os.WriteFile(in, []byte("n\n"), 0o600); err != nil {
				t.Fatal(err)
			}

			stdin, err := os.Open(in)
			if err != nil {
				t.Fatal(err)
			}

			stdout, err := os.Create(filepath.Join(t.TempDir(), "out"))
			if err != nil {
				t.Fatal(err)
			}

			realIn, realOut := os.Stdin, os.Stdout
			os.Stdin, os.Stdout = stdin, stdout

			t.Cleanup(func() {
				os.Stdin, os.Stdout = realIn, realOut
				_, _ = stdin.Close(), stdout.Close()
			})

			request, err := survey(t.Context(), tc.request, mo.None[string]())
			if err != nil {
				t.Fatalf("survey: %v", err)
			}

			out, err := os.ReadFile(stdout.Name())
			if err != nil {
				t.Fatal(err)
			}

			if got := strings.Contains(string(out), question); got != tc.asked {
				t.Errorf("asked about review posting = %v, want %v:\n%s", got, tc.asked, out)
			}

			if request.ReviewPostToPullRequest.OrElse(true) {
				t.Error("review posting is on, want it off")
			}
		})
	}
}

// Settings that are already there answer for the project: gh is required by what they record, and a
// flag that disagrees is refused, because this run does not rewrite them.
func TestInitCommandTakesTheRemoteFromSettingsThatAlreadyExist(t *testing.T) {
	initialize := newFakeInitialize()
	initialize.exists = true
	initialize.harnesses = mo.Some([]string{harness.Claude})
	initialize.remoteHost = mo.Some(settings.RemoteHostNone)

	var asked []bool

	if out, err := runChecking(t, initialize, machineWithoutGH(&asked)); err != nil {
		t.Fatalf("Execute: %v\n%s", err, out)
	}

	initialize.ran = false

	_, err := runChecking(t, initialize, machineWithoutGH(&asked), "--remote-host", "github")
	if err == nil || !strings.Contains(err.Error(), "edit remoteHost in .codefall/project.json") {
		t.Errorf("Execute error = %v, want it to say where the answer is recorded", err)
	}

	if initialize.ran {
		t.Error("the use case ran, want the command to stop at the flag")
	}
}

// Settings from before the field existed say nothing about the remote, so a run that says none is told
// what their silence means and what to add, not to edit a field that is not there.
func TestInitCommandSaysWhatToAddToSettingsWithoutARemoteHost(t *testing.T) {
	initialize := newFakeInitialize()
	initialize.exists = true
	initialize.harnesses = mo.Some([]string{harness.Claude})

	_, err := run(t, initialize, "--remote-host", "none")

	want := `the settings here have no remoteHost, which means github, not none; ` +
		`to change it, add "remoteHost": "none" to the settings file in .codefall/`
	if err == nil || err.Error() != want {
		t.Errorf("Execute error = %v, want %q", err, want)
	}

	if initialize.ran {
		t.Error("the use case ran, want the command to stop at the flag")
	}
}

// The question itself, answered the way a screen reader answers it: by number. GitHub is what an
// empty answer takes, and there is no third option.
func TestRemoteHostField(t *testing.T) {
	for _, tc := range []struct{ typed, want string }{
		{"\n", settings.RemoteHostGitHub},
		{"1\n", settings.RemoteHostGitHub},
		{"2\n", settings.RemoteHostNone},
	} {
		host := settings.RemoteHostGitHub

		var out bytes.Buffer

		if err := huh.NewForm(huh.NewGroup(remoteHostField(&host))).WithAccessible(true).
			WithInput(strings.NewReader(tc.typed)).WithOutput(&out).Run(); err != nil {
			t.Fatalf("answer %q: %v", tc.typed, err)
		}

		if host != tc.want {
			t.Errorf("answer %q = %q, want %q", tc.typed, host, tc.want)
		}

		if !strings.Contains(out.String(), "between 1 and 2") {
			t.Errorf("the question offers something other than two answers:\n%s", out.String())
		}
	}
}

// A project without a remote has the Beads tracker by the time the survey runs, so it is not asked
// which GitHub repository holds its issues.
func TestGitHubFieldsAreLeftOutForAnotherTracker(t *testing.T) {
	var repo, project string

	for tracker, want := range map[string]int{"": 2, settings.TrackerGitHub: 2, settings.TrackerBeads: 0} {
		if got := len(gitHubFields(application.Request{Tracker: tracker}, &repo, &project)); got != want {
			t.Errorf("tracker %q has %d GitHub questions, want %d", tracker, got, want)
		}
	}
}
