package presentation

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"charm.land/huh/v2"
	"github.com/samber/mo"
	"github.com/spf13/cobra"

	"github.com/lividlabs/codefall/cli/internal/create/internal/application"
	"github.com/lividlabs/codefall/cli/internal/create/internal/domain"
	"github.com/lividlabs/codefall/cli/internal/shared/settings"
)

type fakeCreate struct {
	scaffoldErr error
	pushErr     error

	got      application.Request
	scaffold bool
	pushed   string
}

// Scaffold makes the directory for real, because the command moves into it before running init.
func (f *fakeCreate) Scaffold(
	_ context.Context, request application.Request, observer application.Observer,
) (domain.Report, error) {
	f.got, f.scaffold = request, true

	if f.scaffoldErr != nil {
		return domain.Report{}, f.scaffoldErr
	}

	if err := os.MkdirAll(request.Dir, 0o755); err != nil {
		return domain.Report{}, err
	}

	result := domain.DirectoryStep.Done("created " + request.Dir)
	observer.StepStarted(result.Step)
	observer.StepFinished(result)

	return domain.NewReport(result), nil
}

func (f *fakeCreate) Push(_ context.Context, dir string) (domain.StepResult, error) {
	f.pushed = dir

	return domain.PushStep.Done("pushed to origin"), f.pushErr
}

// fakeInit stands in for init's command: the flags of init's that create reads, one it leaves out,
// and a body that records where it ran and what it was given.
type fakeInit struct {
	command    *cobra.Command
	tracker    string
	remoteHost string
	err        error

	ran        bool
	dir        string
	sawTracker string
	sawHost    string
	changed    bool
}

func newFakeInit() *fakeInit {
	f := &fakeInit{}

	f.command = &cobra.Command{
		Use: "init",
		RunE: func(cmd *cobra.Command, _ []string) error {
			f.ran = true
			f.dir, _ = os.Getwd()
			f.sawTracker, f.sawHost = f.tracker, f.remoteHost
			f.changed = cmd.Flags().Changed("tracker")

			return f.err
		},
	}
	f.command.Flags().StringVar(&f.tracker, "tracker", "", "issue tracker")
	f.command.Flags().StringVar(&f.remoteHost, remoteHostFlag, "", "which remote")
	f.command.Flags().String(issuesRepoFlag, "", "repository for issues")
	f.command.Flags().Int(issuesProjectFlag, 0, "project for issues")
	f.command.Flags().Bool(reviewPostFlag, false, "post reviews")
	f.command.Flags().StringVar(new(string), "location", "", "where to install")

	return f
}

// ready is the prerequisite check on a machine that has everything.
func ready(context.Context, io.Writer, bool) error { return nil }

// run executes the command in a fresh working directory and returns everything it wrote, with stdin
// answering "not a terminal" — the path a script takes, and the only one a test can. The machine has
// every prerequisite.
func run(t *testing.T, create CreateUseCase, init *fakeInit, args ...string) (string, error) {
	t.Helper()

	return runChecking(t, create, init, ready, args...)
}

// runChecking is run with the prerequisite check a test chooses.
func runChecking(
	t *testing.T, create CreateUseCase, init *fakeInit, prerequisites Prerequisites, args ...string,
) (string, error) {
	t.Helper()

	interactive(t, false)

	return execute(t, create, init, prerequisites, args...)
}

// interactive decides what the command believes about stdin for the length of one test.
func interactive(t *testing.T, yes bool) {
	t.Helper()

	previous := stdinIsTerminal
	stdinIsTerminal = func() bool { return yes }

	t.Cleanup(func() { stdinIsTerminal = previous })
}

// execute runs the command in a fresh working directory and returns everything it wrote.
func execute(
	t *testing.T, create CreateUseCase, init *fakeInit, prerequisites Prerequisites, args ...string,
) (string, error) {
	t.Helper()
	t.Setenv("CLICOLOR_FORCE", "0")
	t.Setenv("TTY_FORCE", "0")
	t.Chdir(t.TempDir())

	var out bytes.Buffer

	cmd := NewCreateCommand(create, init.command, prerequisites)
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true

	err := cmd.Execute()

	return out.String(), err
}

// sameDir compares two paths after resolving links, because macOS's temporary directories are
// reached through /var and reported through /private/var.
func sameDir(t *testing.T, a, b string) bool {
	t.Helper()

	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)

	return errA == nil && errB == nil && ra == rb
}

func TestCreatePassesTheFlagsAndRunsInitInTheNewDirectory(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInit()

	// An absolute target, because the command moves into the directory before it returns and the
	// working directory is no longer where it started by the time the test could read it.
	dir := filepath.Join(t.TempDir(), "app")

	out, err := run(t, create, init,
		dir, "--description", " A tool for things. ", "--remote", "git@github.com:o/app.git",
		"--tracker", "beads")
	if err != nil {
		t.Fatalf("Execute: %v\n%s", err, out)
	}

	want := application.Request{
		Dir:         dir,
		Title:       "app",
		Description: mo.Some("A tool for things."),
		Remote:      mo.Some("git@github.com:o/app.git"),
	}
	if create.got != want {
		t.Errorf("request = %+v, want %+v", create.got, want)
	}

	if !init.ran || !sameDir(t, init.dir, dir) {
		t.Errorf("init ran = %v in %q, want it run in %q", init.ran, init.dir, dir)
	}

	// The adopted flag is init's own, so init sees both the value and that it was set.
	if init.sawTracker != "beads" || !init.changed {
		t.Errorf("init saw tracker %q (changed %v), want %q set", init.sawTracker, init.changed, "beads")
	}

	// A remote with no --push and nobody to ask is not pushed.
	if create.pushed != "" {
		t.Errorf("pushed %q, want no push", create.pushed)
	}

	for _, line := range []string{"✓ created " + dir, "Project created in " + dir} {
		if !strings.Contains(out, line) {
			t.Errorf("output does not contain %q:\n%s", line, out)
		}
	}
}

func TestCreateLeavesOutInitFlagsThatMeanNothingInANewDirectory(t *testing.T) {
	cmd := NewCreateCommand(&fakeCreate{}, newFakeInit().command, ready)

	if cmd.Flags().Lookup("tracker") == nil {
		t.Error("create has no --tracker, want init's flag adopted")
	}

	if cmd.Flags().Lookup("location") != nil {
		t.Error("create has --location, want it left out")
	}
}

func TestCreateWithoutAnswersOrATerminalAsksNothing(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInit()

	if out, err := run(t, create, init, "app"); err != nil {
		t.Fatalf("Execute: %v\n%s", err, out)
	}

	if create.got.Description.IsPresent() || create.got.Remote.IsPresent() {
		t.Errorf("request = %+v, want no description and no remote", create.got)
	}
}

func TestCreatePushRequiresARemote(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInit()

	_, err := run(t, create, init, "app", "--push")
	if err == nil || !strings.Contains(err.Error(), "--push") {
		t.Fatalf("error = %v, want one naming --push", err)
	}

	if create.scaffold || init.ran {
		t.Error("scaffolded or ran init, want nothing done")
	}
}

func TestCreatePushesWhenAsked(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInit()

	out, err := run(t, create, init, "app", "--remote", "git@github.com:o/app.git", "--push")
	if err != nil {
		t.Fatalf("Execute: %v\n%s", err, out)
	}

	if create.pushed != create.got.Dir {
		t.Errorf("pushed %q, want %q", create.pushed, create.got.Dir)
	}

	if !strings.Contains(out, "✓ pushed to origin") {
		t.Errorf("output does not report the push:\n%s", out)
	}
}

func TestCreateStopsWhenScaffoldFails(t *testing.T) {
	create, init := &fakeCreate{scaffoldErr: errors.New("git is not on PATH")}, newFakeInit()

	_, err := run(t, create, init, "app")
	if err == nil || !strings.Contains(err.Error(), "git is not on PATH") {
		t.Fatalf("error = %v, want the scaffold's", err)
	}

	if init.ran {
		t.Error("ran init, want it not run after a failed scaffold")
	}
}

func TestCreateSaysHowToFinishWhenInitFails(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInit()
	init.err = errors.New("missing --tracker (stdin is not a terminal)")

	_, err := run(t, create, init, "app", "--remote", "git@github.com:o/app.git", "--push")
	if err == nil {
		t.Fatal("Execute: want an error, got nil")
	}

	for _, want := range []string{"missing --tracker", "run codefall project init there to finish"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}

	if create.pushed != "" {
		t.Error("pushed after init failed, want no push")
	}
}

// A machine missing a prerequisite is refused before the directory exists: nothing is scaffolded,
// init is not run, and what the check wrote about each failure reaches the reader above the error.
// newFakeInitAskingForATestDir is the fake with init's testing-root flag on it, which may stand
// alone as the real one may.
func newFakeInitAskingForATestDir() *fakeInit {
	init := newFakeInit()
	init.command.Flags().String(testDirFlag, "", "testing root")
	init.command.Flags().Lookup(testDirFlag).NoOptDefVal = "testing"

	return init
}

// Init refuses a run with nobody to ask and no testing root. Create makes that refusal first, so the
// run stops before there is a half-made project to finish by hand.
func TestCreateRefusesBeforeTheDirectoryExistsWithoutATestingRoot(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInitAskingForATestDir()

	dir := filepath.Join(t.TempDir(), "app")

	out, err := run(t, create, init, dir)
	if err == nil || !strings.Contains(err.Error(), "nothing was created") {
		t.Fatalf("Execute error = %v, want it to say nothing was created\n%s", err, out)
	}

	if create.scaffold || init.ran {
		t.Errorf("scaffold ran = %v, init ran = %v, want neither", create.scaffold, init.ran)
	}

	if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
		t.Errorf("%s exists, want nothing made", dir)
	}
}

func TestCreateTakesTheUsualTestingRootFromTheFlagAlone(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInitAskingForATestDir()

	if out, err := run(t, create, init, "app", "--test-dir"); err != nil {
		t.Fatalf("Execute: %v\n%s", err, out)
	}

	if got := init.command.Flags().Lookup(testDirFlag).Value.String(); got != "testing" {
		t.Errorf("--test-dir = %q, want testing", got)
	}
}

func TestCreateSaysHowToNameATestingRootWrittenAfterASpace(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInitAskingForATestDir()

	_, err := run(t, create, init, "app", "--test-dir", "e2e")
	if err == nil || !strings.Contains(err.Error(), "--test-dir=<directory>") {
		t.Errorf("Execute error = %v, want it to give --test-dir=<directory>", err)
	}

	if create.scaffold {
		t.Error("scaffold ran, want the command to stop at the stray word")
	}
}

func TestCreateRefusesBeforeTheDirectoryExistsWhenAPrerequisiteFails(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInit()

	dir := filepath.Join(t.TempDir(), "app")

	out, err := runChecking(t, create, init,
		func(_ context.Context, w io.Writer, _ bool) error {
			_, _ = io.WriteString(w, "[✗] Beads\n╰─ ✗ bd is not on PATH\n   ╰─ fix: brew install beads\n")

			return errors.New("1 prerequisite check failed")
		},
		dir, "--push")
	if err == nil {
		t.Fatalf("Execute: want an error, got nil\n%s", out)
	}

	// The refusal comes before the flags are held against each other, so it is the one reported.
	if got, want := err.Error(), "create: 1 prerequisite check failed"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}

	if !strings.Contains(out, "fix: brew install beads") {
		t.Errorf("output does not carry the check's own lines:\n%s", out)
	}

	if create.scaffold || init.ran {
		t.Errorf("scaffolded = %v, init ran = %v, want neither", create.scaffold, init.ran)
	}

	if _, statErr := os.Stat(dir); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("stat %s = %v, want the directory never made", dir, statErr)
	}
}

// A check stopped with Ctrl-C is the same event as any other cancelled create.
func TestCreateReportsACancelledPrerequisiteCheckAsCancelled(t *testing.T) {
	create, init := &fakeCreate{}, newFakeInit()

	_, err := runChecking(t, create, init,
		func(context.Context, io.Writer, bool) error { return context.Canceled }, "app")
	if !errors.Is(err, errCancelled) {
		t.Fatalf("error = %v, want %v", err, errCancelled)
	}

	if create.scaffold {
		t.Error("scaffolded, want nothing done")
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

// gh is needed if and only if the project has a GitHub remote, and a machine without it is refused
// before the directory exists. A run that says nothing and has nobody to ask means GitHub, as it did
// before the flag existed. Init is given the answer, so it does not ask or check again.
func TestCreateNeedsGHOnlyForAGitHubRemote(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		refused bool
	}{
		{name: "none", args: []string{"--remote-host", "none"}},
		{name: "github", args: []string{"--remote-host", "github"}, refused: true},
		{name: "no flag", refused: true},
		{name: "a remote's URL and no answer", args: []string{"--remote", "git@github.com:o/app.git"}, refused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			create, init := &fakeCreate{}, newFakeInit()

			var asked []bool

			out, err := runChecking(t, create, init, machineWithoutGH(&asked), append([]string{"app"}, tc.args...)...)

			// With the answer known, every tool is checked in one pass.
			if want := []bool{tc.refused}; !slices.Equal(asked, want) {
				t.Errorf("the check was told %v, want %v", asked, want)
			}

			if tc.refused {
				if err == nil || !strings.Contains(out, "fix: brew install gh") || create.scaffold || init.ran {
					t.Fatalf("error = %v, scaffolded = %v, init ran = %v, want the run refused with the fix\n%s",
						err, create.scaffold, init.ran, out)
				}

				return
			}

			if err != nil {
				t.Fatalf("Execute: %v\n%s", err, out)
			}

			if init.sawHost != settings.RemoteHostNone {
				t.Errorf("init saw remote host %q, want %q", init.sawHost, settings.RemoteHostNone)
			}
		})
	}
}

// A flag that needs a remote contradicts a project that has none, and the two words the flags share
// are easy to swap. Each is refused in one sentence naming both flags, before anything is checked or
// made.
func TestCreateRefusesFlagsThatContradictTheRemote(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{
			name: "a remote's URL and none",
			args: []string{"--remote-host", "none", "--remote", "git@github.com:o/app.git"},
			want: "the --remote flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "a push and none",
			args: []string{"--remote-host", "none", "--push"},
			want: "the --push flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "the github tracker and none",
			args: []string{"--remote-host", "none", "--tracker", "github"},
			want: "the --tracker github flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "a repository for issues and none",
			args: []string{"--remote-host", "none", "--issues-repo", "o/r"},
			want: "the --issues-repo flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "a project number and none",
			args: []string{"--remote-host", "none", "--issues-project", "3"},
			want: "the --issues-project flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "posting reviews to a pull request and none",
			args: []string{"--remote-host", "none", "--review-post-to-pr"},
			want: "the --review-post-to-pr flag needs a remote, and --remote-host none says the project has none",
		},
		{
			name: "none given to --remote",
			args: []string{"--remote", "none"},
			want: "to say which remote the project uses, pass --remote-host none",
		},
		{
			name: "github given to --remote",
			args: []string{"--remote", "github"},
			want: "to say which remote the project uses, pass --remote-host github",
		},
		{
			name: "a URL given to --remote-host",
			args: []string{"--remote-host", "git@github.com:o/app.git"},
			want: "known remote hosts: github, none",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			create, init := &fakeCreate{}, newFakeInit()

			var asked []bool

			_, err := runChecking(t, create, init, machineWithoutGH(&asked), append([]string{"app"}, tc.args...)...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Execute error = %v, want it to contain %q", err, tc.want)
			}

			if len(asked) != 0 || create.scaffold || init.ran {
				t.Errorf("checked %v, scaffolded = %v, init ran = %v, want none of it", asked, create.scaffold, init.ran)
			}
		})
	}
}

// With a person there and nothing on the command line that settles it, git and bd are checked, the
// person is asked, and gh is checked when the answer is GitHub, all before the directory exists. A
// project without a remote is asked for no URL and offered no push.
func TestCreateAsksWhichRemoteTheProjectUses(t *testing.T) {
	t.Run("none", func(t *testing.T) {
		create, init := &fakeCreate{}, newFakeInit()
		questions := answering(t, settings.RemoteHostNone)

		var asked []bool

		out, err := execute(t, create, init, machineWithoutGH(&asked), "app", "--description", "x")
		if err != nil {
			t.Fatalf("Execute: %v\n%s", err, out)
		}

		if want := []bool{false}; *questions != 1 || !slices.Equal(asked, want) {
			t.Errorf("asked %d times and checked %v, want once and %v", *questions, asked, want)
		}

		if create.got.Remote.IsPresent() || create.pushed != "" || init.sawHost != settings.RemoteHostNone {
			t.Errorf("remote = %v, pushed = %q, init saw %q, want no remote, no push, and none",
				create.got.Remote, create.pushed, init.sawHost)
		}
	})

	t.Run("github", func(t *testing.T) {
		create, init := &fakeCreate{}, newFakeInit()
		questions := answering(t, settings.RemoteHostGitHub)

		var asked []bool

		if _, err := execute(t, create, init, machineWithoutGH(&asked), "app", "--description", "x"); err == nil {
			t.Fatal("Execute: want an error, got nil")
		}

		if want := []bool{false, true}; *questions != 1 || !slices.Equal(asked, want) {
			t.Errorf("asked %d times and checked %v, want once and %v", *questions, asked, want)
		}

		if create.scaffold || init.ran {
			t.Errorf("scaffolded = %v, init ran = %v, want neither", create.scaffold, init.ran)
		}
	})
}

// A flag that needs a remote answers the question, because the only other answer is that there is
// none.
func TestCreateDoesNotAskAboutTheRemoteWhenAFlagSettlesIt(t *testing.T) {
	for _, args := range [][]string{
		{"--remote", "git@github.com:o/app.git", "--push"},
		{"--remote", "git@github.com:o/app.git", "--push=false", "--tracker", "github"},
		{"--issues-repo", "o/r", "--remote", ""},
		{"--issues-project", "3", "--remote", ""},
		{"--review-post-to-pr", "--remote", ""},
	} {
		create, init := &fakeCreate{}, newFakeInit()
		questions := answering(t, settings.RemoteHostNone)

		if out, err := execute(t, create, init, ready, append([]string{"app", "--description", "x"}, args...)...); err != nil {
			t.Fatalf("Execute %v: %v\n%s", args, err, out)
		}

		if *questions != 0 || init.sawHost != settings.RemoteHostGitHub {
			t.Errorf("%v: asked %d times, init saw %q, want no question and github", args, *questions, init.sawHost)
		}
	}
}

// Create's copy of init's question offers the same two answers.
func TestRemoteHostField(t *testing.T) {
	for _, tc := range []struct{ typed, want string }{
		{"\n", settings.RemoteHostGitHub},
		{"2\n", settings.RemoteHostNone},
	} {
		host := settings.RemoteHostGitHub

		if err := huh.NewForm(huh.NewGroup(remoteHostField(&host))).WithAccessible(true).
			WithInput(strings.NewReader(tc.typed)).WithOutput(io.Discard).Run(); err != nil {
			t.Fatalf("answer %q: %v", tc.typed, err)
		}

		if host != tc.want {
			t.Errorf("answer %q = %q, want %q", tc.typed, host, tc.want)
		}
	}
}
