package sandbox

import (
	"context"
	"fmt"
	"testing"
)

// Capability stubs for the combination tests below. Each one implements one
// optional interface and nothing else.
type capDirectory struct{}

func (capDirectory) ReadDirectory(context.Context, string, int) ([]DirectoryEntry, bool, error) {
	return []DirectoryEntry{{Name: "own"}}, false, nil
}

type capJobs struct{}

func (capJobs) StartJob(context.Context, Command) (string, error)     { return "job", nil }
func (capJobs) JobStatus(context.Context, string) (*JobStatus, error) { return &JobStatus{}, nil }
func (capJobs) CancelJob(context.Context, string) error               { return nil }

type capOutput struct{}

func (capOutput) ReadJobOutput(context.Context, string, int64) (string, string, bool, error) {
	return "out", "", false, nil
}

type capDelete struct{}

func (capDelete) Delete(context.Context) error { return nil }

type capDiscovery struct{}

func (capDiscovery) SkillDirectory(context.Context, string, int) ([]DiscoveryEntry, bool, error) {
	return []DiscoveryEntry{{Name: "skill"}}, false, nil
}
func (capDiscovery) SkillFile(context.Context, string, int64) (DiscoveryFile, error) {
	return DiscoveryFile{}, nil
}

// capabilityCase is one sandbox and the optional interfaces it implements.
type capabilityCase struct {
	sb                               Sandbox
	directory, jobs, output, deleter bool
}

func (c capabilityCase) name() string {
	return fmt.Sprintf("directory=%v/jobs=%v/output=%v/delete=%v", c.directory, c.jobs, c.output, c.deleter)
}

// capabilityCases is every combination of the four optional interfaces that
// the preserve functions keep. A wrapper is an anonymous struct for one
// combination, so each combination needs its own type here too.
func capabilityCases() []capabilityCase {
	type S = Sandbox
	return []capabilityCase{
		{sb: &struct{ S }{}},
		{sb: &struct {
			S
			capDirectory
		}{}, directory: true},
		{sb: &struct {
			S
			capJobs
		}{}, jobs: true},
		{sb: &struct {
			S
			capOutput
		}{}, output: true},
		{sb: &struct {
			S
			capDelete
		}{}, deleter: true},
		{sb: &struct {
			S
			capDirectory
			capJobs
		}{}, directory: true, jobs: true},
		{sb: &struct {
			S
			capDirectory
			capOutput
		}{}, directory: true, output: true},
		{sb: &struct {
			S
			capDirectory
			capDelete
		}{}, directory: true, deleter: true},
		{sb: &struct {
			S
			capJobs
			capOutput
		}{}, jobs: true, output: true},
		{sb: &struct {
			S
			capJobs
			capDelete
		}{}, jobs: true, deleter: true},
		{sb: &struct {
			S
			capOutput
			capDelete
		}{}, output: true, deleter: true},
		{sb: &struct {
			S
			capDirectory
			capJobs
			capOutput
		}{}, directory: true, jobs: true, output: true},
		{sb: &struct {
			S
			capDirectory
			capJobs
			capDelete
		}{}, directory: true, jobs: true, deleter: true},
		{sb: &struct {
			S
			capDirectory
			capOutput
			capDelete
		}{}, directory: true, output: true, deleter: true},
		{sb: &struct {
			S
			capJobs
			capOutput
			capDelete
		}{}, jobs: true, output: true, deleter: true},
		{sb: &struct {
			S
			capDirectory
			capJobs
			capOutput
			capDelete
		}{}, directory: true, jobs: true, output: true, deleter: true},
	}
}

// assertCapabilities fails when got does not implement exactly the optional
// interfaces that want names. A capability that a wrapper adds is as wrong as
// one that it drops: the tools would offer the model an operation that the
// backend cannot do.
func assertCapabilities(t *testing.T, got Sandbox, directory, jobs, output, deleter, discovery bool) {
	t.Helper()
	_, d := got.(DirectoryReader)
	_, j := got.(JobSandbox)
	_, o := got.(JobOutputReader)
	_, x := got.(Deleter)
	_, s := got.(SkillDiscovery)
	if d != directory || j != jobs || o != output || x != deleter || s != discovery {
		t.Fatalf("capabilities directory=%v jobs=%v output=%v delete=%v discovery=%v, want %v %v %v %v %v",
			d, j, o, x, s, directory, jobs, output, deleter, discovery)
	}
}

// preserveDirectoryReader adds the directory capability and keeps each
// other optional interface exactly as the sandbox has it.
func TestPreserveDirectoryReaderKeepsEachCombination(t *testing.T) {
	t.Parallel()
	replacement := directoryReaderFunc(func(context.Context, string, int) ([]DirectoryEntry, bool, error) {
		return []DirectoryEntry{{Name: "replacement"}}, false, nil
	})
	for _, c := range capabilityCases() {
		t.Run(c.name(), func(t *testing.T) {
			t.Parallel()
			got := preserveDirectoryReader(c.sb, replacement)
			assertCapabilities(t, got, true, c.jobs, c.output, c.deleter, false)
			// The reader that the caller gives wins over the sandbox's own.
			entries, _, err := got.(DirectoryReader).ReadDirectory(t.Context(), ".", 1)
			if err != nil || len(entries) != 1 || entries[0].Name != "replacement" {
				t.Fatalf("ReadDirectory = %+v, %v; want the replacement reader", entries, err)
			}
		})
	}
}

// preserveSkillDiscovery adds discovery from the source and keeps each other
// optional interface exactly as the sandbox has it.
func TestPreserveSkillDiscoveryKeepsEachCombination(t *testing.T) {
	t.Parallel()
	source := &struct {
		Sandbox
		capDiscovery
	}{}
	for _, c := range capabilityCases() {
		t.Run(c.name(), func(t *testing.T) {
			t.Parallel()
			got := preserveSkillDiscovery(c.sb, source)
			assertCapabilities(t, got, c.directory, c.jobs, c.output, c.deleter, true)
			entries, _, err := got.(SkillDiscovery).SkillDirectory(t.Context(), ".", 1)
			if err != nil || len(entries) != 1 || entries[0].Name != "skill" {
				t.Fatalf("SkillDirectory = %+v, %v; want the source's discovery", entries, err)
			}
			if c.directory {
				entries, _, err := got.(DirectoryReader).ReadDirectory(t.Context(), ".", 1)
				if err != nil || len(entries) != 1 || entries[0].Name != "own" {
					t.Fatalf("ReadDirectory = %+v, %v; want the sandbox's own reader", entries, err)
				}
			}
		})
	}
}

// A source without discovery adds nothing: the sandbox comes back unchanged.
func TestPreserveSkillDiscoveryWithoutSource(t *testing.T) {
	t.Parallel()
	for _, c := range capabilityCases() {
		if got := preserveSkillDiscovery(c.sb, &struct{ Sandbox }{}); got != c.sb {
			t.Fatalf("%s: the sandbox was wrapped without a discovery source", c.name())
		}
	}
}
