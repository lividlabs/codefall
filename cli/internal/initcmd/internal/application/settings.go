package application

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/samber/mo"

	"github.com/lividlabs/codefall/cli/internal/initcmd/internal/domain"
	"github.com/lividlabs/codefall/cli/internal/shared/harness"
	"github.com/lividlabs/codefall/cli/internal/shared/settings"
)

// Where settings live, relative to the directory init is run in. The display form is what a person
// reads in a report; the path form is what the file system is given. codefallDir is the project's
// own codefall directory, which also holds the manifest and, since the install layout, the files
// every harness reaches by a path codefall writes (ADR-006). The former names are the ones an
// earlier release wrote the settings under: the settings step moves a file that still carries one,
// whichever command runs it.
const (
	codefallDir        = ".codefall"
	settingsFile       = "project.json"
	settingsName       = codefallDir + "/" + settingsFile
	formerSettingsFile = "settings.json"
	formerSettingsName = codefallDir + "/" + formerSettingsFile
)

func settingsPath(dir string) string {
	return filepath.Join(dir, codefallDir, settingsFile)
}

func formerSettingsPath(dir string) string {
	return filepath.Join(dir, codefallDir, formerSettingsFile)
}

// SettingsExist reports whether dir already has settings, under the name they have now or the one
// an earlier release wrote. Presentation asks before it prompts: there is no point surveying a
// project for answers that will not be written, and settings under the old name are answers on
// record like any others. The settings step moves them, so init finishes such a project the way it
// finishes any project that has settings and no manifest. Refusing it here would leave it with no
// command to run, because upgrade refuses a project that has no manifest.
func (i *Initialize) SettingsExist(dir string) (bool, error) {
	current, err := i.currentSettingsExist(dir)
	if err != nil || current {
		return current, err
	}

	return i.formerSettingsExist(dir)
}

// currentSettingsExist reports whether dir has .codefall/project.json, the name every reader uses.
func (i *Initialize) currentSettingsExist(dir string) (bool, error) {
	_, err := i.files.ReadFile(settingsPath(dir))

	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	default:
		return false, fmt.Errorf("read %s: %w", settingsName, err)
	}
}

// formerSettingsExist reports whether dir still has the settings file under the name an earlier
// release wrote it, .codefall/settings.json.
func (i *Initialize) formerSettingsExist(dir string) (bool, error) {
	_, err := i.files.ReadFile(formerSettingsPath(dir))

	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	default:
		return false, fmt.Errorf("read %s: %w", formerSettingsName, err)
	}
}

// readSettings returns the settings file's bytes and the name they were read under:
// .codefall/project.json's, or .codefall/settings.json's when a project an earlier release set up
// still has only the old file. The callers are the reads that happen before the settings step moves
// it — the harnesses, the testing root, and the former harness spellings — on the run that moves
// it: codefall project upgrade, or codefall project init finishing a project that has settings and
// no manifest. Neither file being there is an error that satisfies errors.Is(err, fs.ErrNotExist).
func (i *Initialize) readSettings(dir string) ([]byte, string, error) {
	data, err := i.files.ReadFile(settingsPath(dir))
	if err == nil {
		return data, settingsName, nil
	}

	if !errors.Is(err, fs.ErrNotExist) {
		return nil, "", fmt.Errorf("read %s: %w", settingsName, err)
	}

	former, err := i.files.ReadFile(formerSettingsPath(dir))
	if err == nil {
		return former, formerSettingsName, nil
	}

	if !errors.Is(err, fs.ErrNotExist) {
		return nil, "", fmt.Errorf("read %s: %w", formerSettingsName, err)
	}

	return nil, "", err
}

// ChosenHarnesses reports the harnesses .codefall/project.json records, so a rerun installs for what
// the project already chose rather than asking again. None means there is no settings file, or the
// file records none — which is what a file written before the field existed looks like (ADR-GO-03).
//
// A harness recorded under a spelling it had before it was named for its binary is reported under the
// name it has now, which is the name every step installs for and the settings step writes back.
//
// It decodes the one field it needs rather than the whole document: what the rest of the file may
// hold is the format's business, and this is a question about one answer the project gave. The
// file is read through readSettings, so a project that still has only the old name is read on the
// run that moves it.
func (i *Initialize) ChosenHarnesses(dir string) (mo.Option[[]string], error) {
	data, from, err := i.readSettings(dir)

	switch {
	case errors.Is(err, fs.ErrNotExist):
		return mo.None[[]string](), nil
	case err != nil:
		return mo.None[[]string](), err
	}

	var document struct {
		Harnesses []string `json:"harnesses"`
	}

	if err := json.Unmarshal(data, &document); err != nil {
		return mo.None[[]string](), fmt.Errorf("decode %s: %w", from, err)
	}

	if len(document.Harnesses) == 0 {
		return mo.None[[]string](), nil
	}

	names := make([]string, 0, len(document.Harnesses))
	for _, name := range document.Harnesses {
		names = append(names, harness.Renamed(name).OrElse(name))
	}

	return mo.Some(names), nil
}

// DeclaredTestDir reports the testing root .codefall/project.json records, so a rerun works with
// the root the project already declared rather than asking for it again. None means there is no
// settings file, or the file declares no root — which is what a file written before the block
// existed looks like (ADR-GO-03).
//
// Like ChosenHarnesses, it decodes the one field it needs: what the rest of the file may hold is the
// format's business, and this is a question about one answer the project gave.
func (i *Initialize) DeclaredTestDir(dir string) (mo.Option[string], error) {
	data, from, err := i.readSettings(dir)

	switch {
	case errors.Is(err, fs.ErrNotExist):
		return mo.None[string](), nil
	case err != nil:
		return mo.None[string](), err
	}

	var document struct {
		Test struct {
			Dir string `json:"dir"`
		} `json:"test"`
	}

	if err := json.Unmarshal(data, &document); err != nil {
		return mo.None[string](), fmt.Errorf("decode %s: %w", from, err)
	}

	if document.Test.Dir == "" {
		return mo.None[string](), nil
	}

	return mo.Some(document.Test.Dir), nil
}

// RecordedRemoteHost reports which remote .codefall/project.json says the project uses, so a run over
// settled settings requires what that remote needs rather than asking again. None means there is no
// settings file, or the file does not say, which the format reads as GitHub (ADR-GO-03).
func (i *Initialize) RecordedRemoteHost(dir string) (mo.Option[string], error) {
	data, from, err := i.readSettings(dir)

	switch {
	case errors.Is(err, fs.ErrNotExist):
		return mo.None[string](), nil
	case err != nil:
		return mo.None[string](), err
	}

	var document settings.Document

	if err := json.Unmarshal(data, &document); err != nil {
		return mo.None[string](), fmt.Errorf("decode %s: %w", from, err)
	}

	// A null and an empty string count as missing, as they do for every field of the format.
	if recorded := document[settings.FieldRemoteHost]; recorded == nil || recorded == "" {
		return mo.None[string](), nil
	}

	return mo.Some(settings.RemoteHost(document)), nil
}

// settings is the first step of a run: it writes .codefall/project.json, the file doctor checks.
//
// Settings that are already there are left alone: the run is an upgrade, or an init finishing a
// project that was set up before the manifest existed, and the steps after this one still have work
// to do either way. Three edits are made to them: an old spelling of a harness name in the settings
// or the manifest is rewritten to the name the harness has now, a harness this run installs for
// that the settings do not name is added to their list, which is what `upgrade --harness` asks for,
// and a $schema URL an earlier release wrote is pointed at the one codefall publishes now. A
// settings file an earlier release wrote under the old name is moved to the new one before any of
// the edits, and a project that has both files keeps project.json and is told the old one is the
// person's to remove. Nothing else in either file changes: changing an answer the settings already
// record is a hand edit, until a command exists for it.
func (i *Initialize) settings(_ context.Context, request Request) (domain.StepResult, error) {
	exists, err := i.currentSettingsExist(request.Dir)
	if err != nil {
		return domain.StepResult{}, err
	}

	// The move comes before the edits: a project an earlier release set up has its settings under
	// the old name, and every edit below reads and writes the new one.
	moved, err := i.moveSettings(request.Dir, exists)
	if err != nil {
		return domain.StepResult{}, err
	}

	if exists || moved {
		renamed, err := i.respell(request.Dir, true)
		if err != nil {
			return domain.StepResult{}, err
		}

		added, err := i.recordHarnesses(request.Dir, chosen(request))
		if err != nil {
			return domain.StepResult{}, err
		}

		repointed, err := i.currentSchema(request.Dir)
		if err != nil {
			return domain.StepResult{}, err
		}

		var edits []string

		if moved {
			edits = append(edits, "moved "+formerSettingsName+" to "+settingsName)
		}

		if renamed != "" {
			edits = append(edits, renamed)
		}

		if len(added) > 0 {
			edits = append(edits, "added harness "+sentenceList(added)+" to "+settingsName)
		}

		if repointed {
			edits = append(edits, "pointed $schema in "+settingsName+" at the current schema")
		}

		// A project that has both files keeps project.json, the file this binary reads, and the
		// old one stays: a person may have put either there by hand, so which file goes is not
		// codefall's to decide. The report says so, and removing it is the person's.
		if !moved {
			left, err := i.formerSettingsExist(request.Dir)
			if err != nil {
				return domain.StepResult{}, err
			}

			if left {
				edits = append(edits, "left "+formerSettingsName+" where it is, for you to remove")
			}
		}

		if len(edits) > 0 {
			return domain.SettingsStep.Done(strings.Join(edits, "; ")), nil
		}

		return domain.SettingsStep.Skipped(settingsName + " already exists"), nil
	}

	chosen, err := domain.NewSettings(cmp.Or(request.RemoteHost, settings.RemoteHostGitHub),
		request.Tracker, request.Harnesses, request.IssuesRepo, request.IssuesProject,
		domain.ReviewSettings{PostToPullRequest: request.ReviewPostToPullRequest.OrElse(false)})
	if err != nil {
		return domain.StepResult{}, err
	}

	data, err := encodeSettings(chosen)
	if err != nil {
		return domain.StepResult{}, err
	}

	if err := i.files.MkdirAll(filepath.Join(request.Dir, codefallDir)); err != nil {
		return domain.StepResult{}, fmt.Errorf("create %s/: %w", codefallDir, err)
	}

	if err := i.files.WriteFile(settingsPath(request.Dir), data); err != nil {
		return domain.StepResult{}, fmt.Errorf("write %s: %w", settingsName, err)
	}

	wrote := fmt.Sprintf("wrote %s (%s)", settingsName, describe(chosen))

	// The settings were just written from the run's answers, so only the manifest can still carry an
	// old spelling.
	renamed, err := i.respell(request.Dir, false)
	if err != nil {
		return domain.StepResult{}, err
	}

	if renamed != "" {
		wrote += "; " + renamed
	}

	return domain.SettingsStep.Done(wrote), nil
}

// describe is what the step reports it wrote, in the terms the person answering the survey used.
//
// A settings value is named `chosen` throughout this file because `settings` is now the shared
// module that defines the format (ADR-003), and a local of that name would hide it.
func describe(chosen domain.Settings) string {
	parts := []string{
		"remote host: " + chosen.RemoteHost,
		"tracker: " + chosen.Tracker,
		"harnesses: " + sentenceList(chosen.Harnesses),
	}

	if github, ok := chosen.GitHub.Get(); ok {
		parts = append(parts, "issues repo: "+github.Repo)

		if project, ok := github.Project.Get(); ok {
			parts = append(parts, fmt.Sprintf("issues project: %d", project))
		}
	}

	if chosen.Review.PostToPullRequest {
		parts = append(parts, "review posts to pull requests")
	}

	return strings.Join(parts, ", ")
}

// settingsDocument is the settings file's JSON shape. Encoding lives here rather than in the domain,
// which must not name an encoding, or in infrastructure, which takes bytes — the same reason doctor
// decodes in its application layer. Field order is key order, and it is chosen so the file opens
// with what identifies it and closes with the block the tracker selects.
//
// The remote host is always written, including when it is the default, for the reason the review
// block is: a file that states the setting shows there is something to change.
//
// The test block is not here: it is written by the testing step, into whatever settings the project
// has, because most projects get theirs on a rerun over a file this step skipped (ADR-007).
type settingsDocument struct {
	Schema     string                    `json:"$schema"`
	Version    int                       `json:"version"`
	RemoteHost string                    `json:"remoteHost"`
	Tracker    string                    `json:"tracker"`
	Harnesses  []string                  `json:"harnesses"`
	Agents     []entryDocument           `json:"agents"`
	Beads      mo.Option[beadsDocument]  `json:"beads,omitzero"`
	GitHub     mo.Option[gitHubDocument] `json:"github,omitzero"`
	Review     reviewDocument            `json:"review"`
}

// entryDocument is one entry of the agents list: who a session in the active agent's harness
// reaches for, per feature. A new project gets the format's default written out rather than left
// absent, for the reason the review block is always written: a file that states the setting shows
// there is something to change (ADR-009.2). init asks nothing about it.
type entryDocument struct {
	ActiveAgent string                     `json:"activeAgent"`
	Review      mo.Option[[]agentDocument] `json:"review,omitzero"`
	Consult     mo.Option[[]agentDocument] `json:"consult,omitzero"`
}

// agentDocument is one agent in an entry's list.
type agentDocument struct {
	Harness string            `json:"harness"`
	Model   mo.Option[string] `json:"model,omitzero"`
}

// reviewDocument is the review block. It is always written, including when the answer is the
// default: a file that states the setting shows there is something to change, where an absent block
// reads as a feature nobody has heard of.
type reviewDocument struct {
	PostToPullRequest bool `json:"postToPullRequest"`
}

// beadsDocument is the empty block the schema requires for the Beads tracker: bd keeps its own
// configuration under .beads/, and the block exists so the "exactly one tracker block" rule reads
// the same for both trackers.
//
// IsZero is what keeps it in the file. `omitzero` asks mo.Option, which asks the value it holds, and
// a struct with no fields is always the zero value — so without this the present block would be
// dropped as if it were absent.
type beadsDocument struct{}

func (beadsDocument) IsZero() bool { return false }

// gitHubDocument is the GitHub tracker's block. The project number is omitted rather than written as
// null when the repository's issues are not organised into a project.
type gitHubDocument struct {
	Repo    string         `json:"issuesRepo"`
	Project mo.Option[int] `json:"issuesProject,omitzero"`
}

func (gitHubDocument) IsZero() bool { return false }

// encodeSettings renders settings as the bytes that go in the file: two-space indent and a trailing
// newline, so the result is what a person would have written by hand and diffs a line at a time.
func encodeSettings(chosen domain.Settings) ([]byte, error) {
	document := settingsDocument{
		Schema:     settings.SchemaID,
		Version:    settings.Version,
		RemoteHost: chosen.RemoteHost,
		Tracker:    chosen.Tracker,
		Harnesses:  chosen.Harnesses,
		Agents:     defaultAgents(),
		Review:     reviewDocument{PostToPullRequest: chosen.Review.PostToPullRequest},
	}

	// One case per tracker, so adding a tracker is a case here and a block above rather than a
	// silent omission. NewSettings has already rejected any tracker the format does not know, which
	// is what makes the default unreachable.
	switch chosen.Tracker {
	case settings.TrackerGitHub:
		github, ok := chosen.GitHub.Get()
		if !ok {
			return nil, fmt.Errorf("tracker %q has no github block", chosen.Tracker)
		}

		document.GitHub = mo.Some(gitHubDocument{Repo: github.Repo, Project: github.Project})
	case settings.TrackerBeads:
		document.Beads = mo.Some(beadsDocument{})
	default:
		return nil, fmt.Errorf("tracker %q has no block to write", chosen.Tracker)
	}

	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", settingsName, err)
	}

	return append(data, '\n'), nil
}

// defaultAgents is the format's default list in the file's shape.
func defaultAgents() []entryDocument {
	entries := settings.DefaultAgents()
	documents := make([]entryDocument, 0, len(entries))

	for _, entry := range entries {
		documents = append(documents, entryDocument{
			ActiveAgent: entry.ActiveAgent,
			Review:      agentDocuments(entry.Review),
			Consult:     agentDocuments(entry.Consult),
		})
	}

	return documents
}

// agentDocuments is one list in the file's shape, absent when the entry has none.
func agentDocuments(agents mo.Option[[]settings.Agent]) mo.Option[[]agentDocument] {
	list, ok := agents.Get()
	if !ok {
		return mo.None[[]agentDocument]()
	}

	documents := make([]agentDocument, 0, len(list))
	for _, agent := range list {
		documents = append(documents, agentDocument{Harness: agent.Harness, Model: agent.Model})
	}

	return mo.Some(documents)
}
