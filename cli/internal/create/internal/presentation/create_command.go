// Package presentation builds create's command. It is thin: it collects the description and the
// remote — from flags or from a form — hands them to the use case, runs init in the new directory,
// and offers the push last.
package presentation

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"
	"github.com/samber/mo"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/lividlabs/codefall/cli/internal/create/internal/application"
	"github.com/lividlabs/codefall/cli/internal/create/internal/domain"
	"github.com/lividlabs/codefall/cli/internal/shared/settings"
	"github.com/lividlabs/codefall/cli/internal/shared/ui"
)

// CreateUseCase is what the command needs from the application layer, declared by its consumer.
type CreateUseCase interface {
	Scaffold(ctx context.Context, request application.Request, observer application.Observer) (domain.Report, error)
	Push(ctx context.Context, dir string) (domain.StepResult, error)
}

// Prerequisites is the check create runs before it makes anything: whether the tools init and every
// verb after it reach for are on this machine and ready. gitHub is whether the project has a GitHub
// remote: gh is one of those tools only when it does. It is doctor's, built by the composition root
// and passed in. It writes the failing checks and their remedies to w itself and returns an error
// counting them, nil when there are none, and context.Canceled for a run that was stopped.
type Prerequisites func(ctx context.Context, w io.Writer, gitHub bool) error

// errCancelled is what every place a run can be interrupted reports, returned as it is so Fang
// renders that sentence and not a prefix in front of it.
var errCancelled = errors.New("create cancelled")

// skippedInitFlags are init's flags that mean nothing in a directory create has just made: it is the
// repository root, so there is no location to choose.
var skippedInitFlags = []string{"location"}

// NewCreateCommand builds `codefall project create`. initCommand is init's own command, built by the
// composition root; create runs it in the new directory and takes its flags as its own, so a
// scripted run answers init's questions on the same command line.
//
// prerequisites runs before the directory exists, so a run it refuses leaves nothing behind.
// initCommand is built without a check of its own for that reason.
func NewCreateCommand(
	create CreateUseCase, initCommand *cobra.Command, prerequisites Prerequisites,
) *cobra.Command {
	flags := &createFlags{}

	cmd := &cobra.Command{
		Use:   "create <directory>",
		Short: "Create a new project and set it up for codefall",
		Long: "Creates the directory, initializes a git repository, adds the remote when there is one, " +
			"and commits a README.md and a stack-agnostic .gitignore. Then it runs codefall project init " +
			"in the new directory, and offers to push to the remote. Every question is also a flag, " +
			"including init's, so a scripted run passes them and is never prompted. Before it makes " +
			"anything, create runs doctor's checks on git and bd, and on gh for a project whose remote " +
			"is on GitHub, and refuses to start when one fails, listing each with its fix.",
		Args: oneDirectory,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCreate(cmd, create, initCommand, prerequisites, flags, args[0])
		},
	}

	flags.register(cmd)
	adoptFlags(cmd, initCommand)

	return cmd
}

// createFlags is every value create asks for. Each is a flag, which is what keeps the command usable
// from a script (ADR-002).
type createFlags struct {
	description string
	remote      string
	push        bool
}

func (f *createFlags) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.description, "description", "",
		"one sentence about the project, written under the title in README.md (optional)")
	cmd.Flags().StringVar(&f.remote, "remote", "",
		"URL of the git remote to add as "+domain.RemoteName+" (optional)")
	cmd.Flags().BoolVar(&f.push, "push", false,
		"push to the remote once init has finished (needs a remote)")
}

// The flags of init's that say which remote the project uses, or that only make sense for a project
// with one. Create names them because what the machine needs depends on the answer, and create checks
// the machine, and refuses flags that contradict each other, before it makes the directory init runs
// in.
const (
	remoteHostFlag    = "remote-host"
	trackerFlag       = "tracker"
	issuesRepoFlag    = "issues-repo"
	issuesProjectFlag = "issues-project"
	reviewPostFlag    = "review-post-to-pr"
)

// flagValue is the value of a flag create took from init, and empty when init has no such flag.
func flagValue(cmd *cobra.Command, name string) string {
	flag := cmd.Flags().Lookup(name)
	if flag == nil {
		return ""
	}

	return flag.Value.String()
}

// knownRemoteHost is which remote the project uses, when the command line settles it, and None when
// a person has to be asked. --remote-host settles it. So does a flag that needs a remote, because the
// only other answer is that there is none. A run with nobody to ask means GitHub, which was the only
// remote there was before the flag existed.
//
// Flags that contradict each other are refused here, before the machine is checked and before
// anything is made.
func knownRemoteHost(cmd *cobra.Command, flags *createFlags) (mo.Option[string], error) {
	remote := strings.TrimSpace(flags.remote)

	// The two flags read alike, and git would take either word as the path of a repository.
	if slices.Contains(settings.RemoteHosts(), remote) {
		return mo.None[string](), fmt.Errorf(
			"the --remote flag takes the URL of a git remote; to say which remote the project uses, pass --%s %s",
			remoteHostFlag, remote)
	}

	if given := flagValue(cmd, remoteHostFlag); given != "" {
		host, err := settings.ParseRemoteHost(given)
		if err != nil {
			return mo.None[string](), err
		}

		if host == settings.RemoteHostNone {
			if flag, contradicts := needsRemote(cmd, flags).Get(); contradicts {
				return mo.None[string](), fmt.Errorf(
					"the %s flag needs a remote, and --%s %s says the project has none; pass --%s %s, or leave %s out",
					flag, remoteHostFlag, host, remoteHostFlag, settings.RemoteHostGitHub, flag)
			}
		}

		return mo.Some(host), nil
	}

	if needsRemote(cmd, flags).IsPresent() || !stdinIsTerminal() {
		return mo.Some(settings.RemoteHostGitHub), nil
	}

	return mo.None[string](), nil
}

// needsRemote is the first flag given that only makes sense for a project with a remote, as it is
// typed, and None when none was. Init holds the same rule for the flags that are its own.
func needsRemote(cmd *cobra.Command, flags *createFlags) mo.Option[string] {
	switch {
	case flagValue(cmd, trackerFlag) == settings.TrackerGitHub:
		return mo.Some("--" + trackerFlag + " " + settings.TrackerGitHub)
	case flagValue(cmd, issuesRepoFlag) != "":
		return mo.Some("--" + issuesRepoFlag)
	case cmd.Flags().Changed(issuesProjectFlag):
		return mo.Some("--" + issuesProjectFlag)
	case flagValue(cmd, reviewPostFlag) == "true":
		return mo.Some("--" + reviewPostFlag)
	case strings.TrimSpace(flags.remote) != "":
		return mo.Some("--remote")
	case flags.push:
		return mo.Some("--push")
	default:
		return mo.None[string]()
	}
}

// settleRemoteHost finds out which remote the project uses, checks the machine for what that remote
// needs, and gives init the answer, so init does not ask again. git and bd are needed either way,
// and gh only for a GitHub remote.
//
// An answer the command line settles is checked with every other tool at once, so the person clears
// all of them in one pass. Otherwise git and bd are checked, the person is asked, and gh is checked
// when the answer is GitHub.
func settleRemoteHost(
	cmd *cobra.Command, flags *createFlags, ready func(ctx context.Context, gitHub bool) error,
) (string, error) {
	known, err := knownRemoteHost(cmd, flags)
	if err != nil {
		return "", err
	}

	host, answered := known.Get()

	if err := ready(cmd.Context(), host == settings.RemoteHostGitHub); err != nil {
		return "", err
	}

	if err := requireTestDir(cmd); err != nil {
		return "", err
	}

	if !answered {
		if host, err = askRemoteHost(cmd.Context()); err != nil {
			return "", err
		}

		if host == settings.RemoteHostGitHub {
			if err := ready(cmd.Context(), true); err != nil {
				return "", err
			}
		}
	}

	// The flag is init's own, so setting it here is how init learns the answer.
	if err := cmd.Flags().Set(remoteHostFlag, host); err != nil {
		return "", fmt.Errorf("create: %w", err)
	}

	return host, nil
}

// askRemoteHost asks which remote the project uses, in a form of its own, because the answer decides
// whether the run may go on. It is a variable so the tests can answer without a terminal; nothing
// else reassigns it.
var askRemoteHost = func(ctx context.Context) (string, error) {
	host := settings.RemoteHostGitHub

	err := runForm(ctx, huh.NewGroup(remoteHostField(&host)))

	return host, err
}

// remoteHostField is init's question about the remote, in the words the settings module holds for
// both. Create asks it before the directory exists, and init does not ask it again.
func remoteHostField(host *string) huh.Field {
	return huh.NewSelect[string]().
		Title(settings.RemoteHostQuestion).
		Description(settings.RemoteHostExplanation).
		Options(
			huh.NewOption(settings.RemoteHostGitHubLabel, settings.RemoteHostGitHub),
			huh.NewOption(settings.RemoteHostNoneLabel, settings.RemoteHostNone),
		).
		Value(host)
}

// adoptFlags adds init's flags to create. The flag values are shared rather than copied: init reads
// its answers, and whether each flag was set, from the same *pflag.Flag create's parser filled in.
func adoptFlags(cmd, initCommand *cobra.Command) {
	initCommand.Flags().VisitAll(func(flag *pflag.Flag) {
		if slices.Contains(skippedInitFlags, flag.Name) || cmd.Flags().Lookup(flag.Name) != nil {
			return
		}

		cmd.Flags().AddFlag(flag)
	})
}

// testDirFlag is init's flag for the testing root. Create names it, as it names init's location
// flag, because a new directory is the one place the answer can only come from the command line.
const testDirFlag = "test-dir"

// oneDirectory takes the directory to create, as cobra.ExactArgs(1) does, and says why when a second
// word follows --test-dir. The flag may stand alone, so `--test-dir e2e` reads as the usual root and
// a stray word.
func oneDirectory(cmd *cobra.Command, args []string) error {
	if len(args) == 2 && cmd.Flags().Changed(testDirFlag) {
		return fmt.Errorf("the directory for --%s goes after an equals sign, as --%s=<directory>",
			testDirFlag, testDirFlag)
	}

	return cobra.ExactArgs(1)(cmd, args)
}

// requireTestDir refuses, before anything is made, a run that init would refuse after the directory
// exists: nobody to ask, and no testing root chosen. A new directory has declared none, so the flag
// is the only place the choice can come from. Init makes the same refusal for a run of its own.
func requireTestDir(cmd *cobra.Command) error {
	if stdinIsTerminal() {
		return nil
	}

	flag := cmd.Flags().Lookup(testDirFlag)
	if flag == nil || flag.Changed {
		return nil
	}

	return fmt.Errorf(
		"create: missing --%s (stdin is not a terminal): pass --%s for %s, or --%s=<directory> for another; nothing was created",
		testDirFlag, testDirFlag, flag.NoOptDefVal, testDirFlag)
}

// runCreate is the command's body: settle the remote and check the prerequisites, collect the
// answers, scaffold, run init, offer the push.
func runCreate(
	cmd *cobra.Command, create CreateUseCase, initCommand *cobra.Command, prerequisites Prerequisites,
	flags *createFlags, target string,
) error {
	dir, err := filepath.Abs(target)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}

	out := ui.NewWriter(cmd.OutOrStdout())

	// Create needs git, init needs bd, and the verbs after it need a gh that is logged in when the
	// project has a GitHub remote. A machine missing any of them is told here, before the directory
	// is made.
	host, err := settleRemoteHost(cmd, flags, func(ctx context.Context, gitHub bool) error {
		return checkPrerequisites(ctx, prerequisites, out, gitHub)
	})
	if err != nil {
		return err
	}

	request, err := buildRequest(cmd, flags, dir, host)
	if err != nil {
		return err
	}

	if _, err := ui.RunWithSpinner(cmd.Context(), out, "Creating…", errCancelled,
		func(ctx context.Context, progress ui.Progress) (domain.Report, error) {
			return create.Scaffold(ctx, request, progressObserver{progress: progress})
		}); err != nil {
		if errors.Is(err, errCancelled) {
			return err
		}

		return fmt.Errorf("create: %w", err)
	}

	if err := runInit(cmd, initCommand, dir); err != nil {
		return err
	}

	if err := offerPush(cmd, create, flags, request); err != nil {
		return err
	}

	return ui.WriteLine(out, ui.Style(ui.ToneFaint).Render("Project created in "+target))
}

// checkPrerequisites runs the prerequisite check and says a refusal in create's terms. The check has
// already written each failing check and its remedy, so the error is the count with the command's
// name in front of it.
func checkPrerequisites(
	ctx context.Context, prerequisites Prerequisites, out io.Writer, gitHub bool,
) error {
	err := prerequisites(ctx, out, gitHub)

	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled):
		return errCancelled
	default:
		return fmt.Errorf("create: %w", err)
	}
}

// buildRequest turns the flags into the use case's contract, asking for whatever they left out when
// there is someone to ask. Both answers are optional, so a script that gave neither flag gets
// neither rather than an error. A project that uses no remote is not asked for its URL.
func buildRequest(
	cmd *cobra.Command, flags *createFlags, dir, host string,
) (application.Request, error) {
	description, remote := flags.description, flags.remote

	if stdinIsTerminal() {
		var fields []huh.Field

		if !cmd.Flags().Changed("description") {
			fields = append(fields, descriptionField(&description))
		}

		if !cmd.Flags().Changed("remote") && host != settings.RemoteHostNone {
			fields = append(fields, remoteField(&remote))
		}

		if len(fields) > 0 {
			if err := runForm(cmd.Context(), huh.NewGroup(fields...)); err != nil {
				return application.Request{}, err
			}
		}
	}

	request := application.Request{Dir: dir, Title: filepath.Base(dir)}

	if trimmed := strings.TrimSpace(description); trimmed != "" {
		request.Description = mo.Some(trimmed)
	}

	if trimmed := strings.TrimSpace(remote); trimmed != "" {
		request.Remote = mo.Some(trimmed)
	}

	// "the" opens the sentence rather than the flag name: Fang title-cases the first word of every
	// error it renders.
	if flags.push && request.Remote.IsAbsent() {
		return application.Request{}, errors.New("the --push flag needs a remote to push to; pass --remote as well")
	}

	return request, nil
}

// runInit runs init in the new directory. Init reads the working directory rather than taking one,
// so the process moves there first; nothing after this point needs the directory it started in.
//
// A failure here leaves a project that is created but not set up, so the error says where it is and
// what finishes the job.
func runInit(cmd, initCommand *cobra.Command, dir string) error {
	if initCommand.RunE == nil {
		return errors.New("create: init has no command body to run")
	}

	if err := os.Chdir(dir); err != nil {
		return fmt.Errorf("create: %w", err)
	}

	initCommand.SetContext(cmd.Context())
	initCommand.SetOut(cmd.OutOrStdout())
	initCommand.SetErr(cmd.ErrOrStderr())

	if err := initCommand.RunE(initCommand, nil); err != nil {
		return fmt.Errorf("%w (the project is created in %s; run codefall project init there to finish)", err, dir)
	}

	return nil
}

// offerPush pushes when --push says to, asks when nobody said and there is someone to ask, and does
// nothing otherwise. A project without a remote has nowhere to push, so it is not asked at all.
func offerPush(cmd *cobra.Command, create CreateUseCase, flags *createFlags, request application.Request) error {
	url, ok := request.Remote.Get()
	if !ok {
		return nil
	}

	push := flags.push

	if !cmd.Flags().Changed("push") {
		if !stdinIsTerminal() {
			return nil
		}

		if err := runForm(cmd.Context(), huh.NewGroup(pushField(&push, url))); err != nil {
			return err
		}
	}

	if !push {
		return nil
	}

	out := ui.NewWriter(cmd.OutOrStdout())

	_, err := ui.RunWithSpinner(cmd.Context(), out, domain.PushStep.Title+"…", errCancelled,
		func(ctx context.Context, progress ui.Progress) (domain.StepResult, error) {
			result, err := create.Push(ctx, request.Dir)
			if err != nil {
				return domain.StepResult{}, err
			}

			progress.Line(stepLine(result))

			return result, nil
		})

	switch {
	case err == nil:
		return nil
	case errors.Is(err, errCancelled):
		return err
	default:
		return fmt.Errorf("create: %s: %w", domain.PushStep.ID, err)
	}
}

func descriptionField(description *string) huh.Field {
	return huh.NewInput().
		Title("Describe the project in a sentence. Leave it blank for none.").
		Value(description)
}

func remoteField(remote *string) huh.Field {
	return huh.NewInput().
		Title("Which git remote should " + domain.RemoteName + " point at? Leave it blank for none.").
		Placeholder("git@github.com:owner/name.git").
		Value(remote)
}

// pushField asks the last question. No is the starting value, because a push is visible to everyone
// who can see the remote.
func pushField(push *bool, url string) huh.Field {
	return huh.NewConfirm().
		Title("Push to " + domain.RemoteName + "?").
		Description(url + "\nThe files init wrote after bd init's commit stay uncommitted either way.").
		Affirmative("Yes").
		Negative("No").
		Value(push)
}

// runForm runs one form. A cancelled command cancels it (ADR-002) and ACCESSIBLE chooses the
// screen-reader mode.
func runForm(ctx context.Context, group *huh.Group) error {
	err := huh.NewForm(group).
		WithAccessible(os.Getenv("ACCESSIBLE") != "").
		RunWithContext(ctx)

	switch {
	case err == nil:
		return nil
	case errors.Is(err, huh.ErrUserAborted):
		return errCancelled
	default:
		return fmt.Errorf("create: %w", err)
	}
}

// stdinIsTerminal reports whether there is someone to answer a question. It is a variable so the
// tests can take the path a script takes; nothing else reassigns it.
var stdinIsTerminal = func() bool {
	return term.IsTerminal(os.Stdin.Fd())
}

// stepLine is one finished step: its mark, then the sentence the step wrote about itself. The marks
// and tones are init's, so the two commands' output reads as one run.
func stepLine(result domain.StepResult) string {
	return outcomeStyle(result.Outcome).Render(glyph(result.Outcome)) + " " + result.Detail
}

func glyph(outcome domain.Outcome) string {
	switch outcome {
	case domain.OutcomeDone:
		return "✓"
	case domain.OutcomeSkipped:
		return "-"
	default:
		return "?"
	}
}

func outcomeStyle(outcome domain.Outcome) lipgloss.Style {
	switch outcome {
	case domain.OutcomeDone:
		return ui.Style(ui.TonePrimary)
	case domain.OutcomeSkipped:
		return ui.Style(ui.ToneWarn)
	default:
		return ui.Style(ui.ToneNone)
	}
}

// progressObserver is what create has to say while it works, in the shared module's terms.
type progressObserver struct {
	progress ui.Progress
}

func (o progressObserver) StepStarted(step domain.Step) {
	o.progress.Label(step.Title + "…")
}

func (o progressObserver) StepFinished(result domain.StepResult) {
	o.progress.Line(stepLine(result))
}
