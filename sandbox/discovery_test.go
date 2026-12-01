package sandbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/mark3labs/bonnie/internal/workspaceskills"
)

func TestDiscoveryWrappersAndConfinement(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"local", "landlock"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			var p Provider = Local(WithLocalRoot(t.TempDir()))
			if kind == "landlock" {
				p = Landlock(WithLandlockRoot(t.TempDir()))
			}
			p = Seeded(EnvInjected(p, map[string]string{"IGNORED": "value"}), t.TempDir())
			sb, err := p.Open(ctx, "discovery")
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = sb.Close() }()
			capability, ok := sb.(SkillDiscovery)
			if !ok {
				t.Fatal("wrapper lost discovery")
			}
			if err := sb.WriteFile(ctx, "dir/valid", []byte("body")); err != nil {
				t.Fatal(err)
			}
			file, err := capability.SkillFile(ctx, "dir/valid", 10)
			if err != nil || string(file.Data) != "body" {
				t.Fatalf("read=%+v err=%v", file, err)
			}
			for _, path := range []string{"/etc/passwd", "../escape", "dir/../valid"} {
				if _, err := capability.SkillFile(ctx, path, 100); err == nil {
					t.Fatalf("accepted %s", path)
				}
			}
			if _, err := capability.SkillFile(ctx, "dir/valid", 1); err == nil {
				t.Fatal("byte bound not enforced")
			}
			if _, ok := sb.(DirectoryReader); !ok {
				t.Fatal("directory capability lost")
			}
			if _, ok := sb.(JobSandbox); !ok {
				t.Fatal("jobs lost")
			}
		})
	}
}

// hostCLISandbox is a cliSandbox whose "guest" is a host directory: the CLI
// is sh, and each command runs with dir as its working directory. It runs the
// real discovery scripts against a real filesystem.
func hostCLISandbox(t *testing.T, dir string) *cliSandbox {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("the discovery scripts need the Linux stat and head")
	}
	return &cliSandbox{bin: "sh", backend: "fake-remote",
		killFn: func(context.Context, *cliSandbox) error { return nil },
		execArgs: func(_ *cliSandbox, argv []string, cmd Command) []string {
			if len(cmd.Env) != 0 {
				t.Error("discovery inherited the environment of the agent")
			}
			return append([]string{"-c", `cd "$1" && shift && exec "$@"`, "sh", dir}, argv...)
		}}
}

// A CLI-backed sandbox finds skills through Exec: it reports each entry kind
// without following a link, and reads the exact bytes of a regular file.
func TestRemoteDiscoveryReadsTheWorkspace(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	body := "---\nname: x\n---\nno final newline\x00\xff"
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, ".agents/skills/a b"), 0o755))
	must(os.WriteFile(filepath.Join(dir, ".agents/skills/a b/SKILL.md"), []byte(body), 0o644))
	must(os.WriteFile(filepath.Join(dir, "empty"), nil, 0o644))
	must(os.Symlink("/etc", filepath.Join(dir, "link")))
	must(os.Symlink("/etc/passwd", filepath.Join(dir, "filelink")))
	must(os.WriteFile(filepath.Join(dir, "one"), []byte("data"), 0o644))
	must(os.Link(filepath.Join(dir, "one"), filepath.Join(dir, "two")))
	c := hostCLISandbox(t, dir)
	ctx := context.Background()

	entries, partial, err := c.SkillDirectory(ctx, ".", 100)
	if err != nil || partial {
		t.Fatalf("partial=%v err=%v", partial, err)
	}
	kinds := map[string]string{}
	for _, e := range entries {
		kinds[e.Name] = e.Kind
	}
	want := map[string]string{".agents": "directory", "empty": "file", "link": "symlink", "filelink": "symlink", "one": "file", "two": "file"}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("kinds=%v", kinds)
	}
	if _, partial, err := c.SkillDirectory(ctx, ".", 2); err != nil || !partial {
		t.Fatalf("entry bound: partial=%v err=%v", partial, err)
	}
	if got, _, err := c.SkillDirectory(ctx, ".agents/skills", 10); err != nil || !reflect.DeepEqual(got, []DiscoveryEntry{{Name: "a b", Kind: "directory"}}) {
		t.Fatalf("nested=%+v err=%v", got, err)
	}

	file, err := c.SkillFile(ctx, ".agents/skills/a b/SKILL.md", 1024)
	if err != nil || string(file.Data) != body || file.Identity == "" {
		t.Fatalf("file=%q err=%v", file.Data, err)
	}
	again, err := c.SkillFile(ctx, ".agents/skills/a b/SKILL.md", 1024)
	if err != nil || again.Identity != file.Identity {
		t.Fatalf("identity is not stable: %q then %q (%v)", file.Identity, again.Identity, err)
	}
	if empty, err := c.SkillFile(ctx, "empty", 10); err != nil || len(empty.Data) != 0 {
		t.Fatalf("empty=%q err=%v", empty.Data, err)
	}
	if _, err := c.SkillFile(ctx, "absent", 10); !errors.Is(err, ErrNotFound) {
		t.Fatalf("absent: %v", err)
	}
	for name, p := range map[string]string{
		"link component": "link/passwd", "link file": "filelink", "hard link": "one",
		"directory": ".agents", "absolute": "/etc/passwd", "parent": "../x", "dot": ".agents/./skills",
	} {
		if _, err := c.SkillFile(ctx, p, 1<<20); err == nil {
			t.Errorf("%s: accepted %q", name, p)
		}
	}
	if _, err := c.SkillFile(ctx, ".agents/skills/a b/SKILL.md", int64(len(body)-1)); err == nil {
		t.Error("byte bound not enforced")
	}
	if _, _, err := c.SkillDirectory(ctx, "link", 10); err == nil {
		t.Error("listed through a symbolic link")
	}
}

// The scanner that WithWorkspaceSkills uses finds a repository skill through a
// CLI-backed sandbox, and it does not follow a link out of the workspace.
func TestRemoteDiscoveryFeedsTheScanner(t *testing.T) {
	t.Parallel()
	dir, outside := t.TempDir(), t.TempDir()
	skill := "---\nname: review\ndescription: Review a change.\n---\nRead the diff.\n"
	for _, p := range []string{filepath.Join(dir, "repo/.agents/skills/review"), filepath.Join(outside, ".agents/skills/stolen")} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "SKILL.md"), []byte(skill), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(dir, "escape")); err != nil {
		t.Fatal(err)
	}
	policy, err := workspaceskills.Normalize(workspaceskills.Policy{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := workspaceskills.Scan(context.Background(), hostCLISandbox(t, dir), policy, nil)
	if err != nil || !result.Complete {
		t.Fatalf("complete=%v diagnostics=%v err=%v", result.Complete, result.Diagnostics, err)
	}
	if len(result.Skills) != 1 || result.Skills[0].Source != "repo/.agents/skills/review/SKILL.md" || result.Skills[0].DeclaredName != "review" {
		t.Fatalf("skills=%+v", result.Skills)
	}
}

// The reply of the guest is untrusted: the host refuses a reply that breaks
// the frame, the bound, or the link rule, whatever the script printed.
func TestParseDiscoveryFileRefusesBadReplies(t *testing.T) {
	t.Parallel()
	id := "1:2:4:10:11:1"
	if f, err := parseDiscoveryFile(id+"\nbody\n"+id+"\n", 4); err != nil || string(f.Data) != "body" || f.Identity != id {
		t.Fatalf("valid reply: %+v %v", f, err)
	}
	for name, out := range map[string]string{
		"empty":            "",
		"no frame":         id + "\nbody",
		"changed identity": id + "\nbody\n1:2:4:10:12:1\n",
		"short body":       id + "\nbo\n" + id + "\n",
		"long body":        id + "\nbody+\n" + id + "\n",
		"over limit":       "1:2:5:10:11:1\nbody!\n1:2:5:10:11:1\n",
		"two links":        "1:2:4:10:11:2\nbody\n1:2:4:10:11:2\n",
		"not numbers":      "a:2:4:10:11:1\nbody\na:2:4:10:11:1\n",
		"huge size":        "1:2:99999999999999999:10:11:1\nbody\n",
		"profile noise":    "welcome\n" + id + "\nbody\n" + id + "\n",
	} {
		if _, err := parseDiscoveryFile(out, 4); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestLocalDiscoveryConcurrentClose(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for range 20 {
		sb, err := Local(WithLocalRoot(t.TempDir())).Open(ctx, "close")
		if err != nil {
			t.Fatal(err)
		}
		if err := sb.WriteFile(ctx, "file", []byte("body")); err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			for range 30 {
				_, _ = sb.(SkillDiscovery).SkillFile(ctx, "file", 100)
			}
		}()
		if err := sb.Close(); err != nil {
			t.Fatal(err)
		}
		<-done
		if _, err := sb.(SkillDiscovery).SkillFile(ctx, "file", 100); err != ErrClosed {
			t.Fatalf("after close: %v", err)
		}
	}
}

// TestDockerWorkspaceSkillDiscovery runs the guest scripts in a real
// container: the scanner finds a skill that the workspace holds, and does not
// follow a link out of the workspace.
func TestDockerWorkspaceSkillDiscovery(t *testing.T) {
	t.Parallel()
	p, err := sharedDocker()
	if err != nil {
		t.Skipf("docker unavailable: %v", err)
	}
	sb := openSandbox(t, p, "skill-discovery")
	ctx := testCtx(t)
	skill := "---\nname: review\ndescription: Review a change.\n---\nRead the diff.\n"
	if err := sb.WriteFile(ctx, "repo/.agents/skills/review/SKILL.md", []byte(skill)); err != nil {
		t.Fatal(err)
	}
	setup := "mkdir -p /tmp/out/.agents/skills/stolen && cp repo/.agents/skills/review/SKILL.md /tmp/out/.agents/skills/stolen/ && ln -s /tmp/out escape"
	if res, err := sb.Exec(ctx, Command{Args: []string{"sh", "-c", setup}}); err != nil || !res.OK() {
		t.Fatalf("setup: %v %+v", err, res)
	}
	source, ok := sb.(SkillDiscovery)
	if !ok {
		t.Fatal("docker sandbox has no skill discovery")
	}
	file, err := source.SkillFile(ctx, "repo/.agents/skills/review/SKILL.md", 1<<20)
	if err != nil || string(file.Data) != skill {
		t.Fatalf("file=%q err=%v", file.Data, err)
	}
	if _, err := source.SkillFile(ctx, "escape/.agents/skills/stolen/SKILL.md", 1<<20); err == nil {
		t.Fatal("read through a symbolic link")
	}
	policy, err := workspaceskills.Normalize(workspaceskills.Policy{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := workspaceskills.Scan(ctx, source, policy, nil)
	if err != nil || !result.Complete {
		t.Fatalf("complete=%v diagnostics=%v err=%v", result.Complete, result.Diagnostics, err)
	}
	if len(result.Skills) != 1 || result.Skills[0].Source != "repo/.agents/skills/review/SKILL.md" {
		t.Fatalf("skills=%+v", result.Skills)
	}
}
