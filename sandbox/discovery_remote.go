package sandbox

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A CLI-backed sandbox (Docker, Microsandbox) scans its workspace with the
// same Exec that the tools of the agent use. The scripts below run in the
// guest with its `sh`, `stat` and `head`.
//
// This is weaker than the rooted opens of Local and Landlock, and that is
// accepted. The guest can replace its own programs, and it can change a path
// between the symlink check and the read. But a link in the guest can only
// point at a guest file, which the agent can read with its tools already, and
// the reply is untrusted data in each case: the host checks each bound and
// each name again before it uses them. The host never reads its own
// filesystem for a remote workspace.

// discoveryNoLinks refuses a path that has a symbolic link as a component.
// The path is positional data ($1), never script text.
const discoveryNoLinks = `export LC_ALL=C
p=$1
if [ "$p" != . ]; then
 cur=.
 old=$IFS
 IFS=/
 set -f
 for seg in $p; do
  cur=$cur/$seg
  [ -L "$cur" ] && exit 48
 done
 IFS=$old
 set +f
fi
`

// discoveryReadScript prints the identity line, the file bytes, a newline, and
// the identity line again. The size in the first line frames the bytes, so
// the host can tell a file that changed during the read.
const discoveryReadScript = discoveryNoLinks + `limit=$2
f=./$p
[ -e "$f" ] || exit 44
[ -f "$f" ] || exit 47
id=$(stat -c '%d:%i:%s:%Y:%Z:%h' "$f") || exit 46
size=${id#*:*:}
size=${size%%:*}
[ "${id##*:}" = 1 ] || exit 49
[ "$size" -le "$limit" ] || exit 50
printf '%s\n' "$id"
head -c "$size" "$f" || exit 46
id=$(stat -c '%d:%i:%s:%Y:%Z:%h' "$f") || exit 46
printf '\n%s\n' "$id"
`

// validDiscoveryPath accepts "." and a clean workspace-relative slash path.
func validDiscoveryPath(p string) bool {
	if p == "." {
		return true
	}
	if len(p) > 4096 || !utf8.ValidString(p) || strings.ContainsRune(p, 0) {
		return false
	}
	for s := range strings.SplitSeq(p, "/") {
		if s == "" || s == "." || s == ".." {
			return false
		}
	}
	return true
}

// SkillDirectory implements [SkillDiscovery] through sandbox execution. The
// command has no environment of the agent.
func (c *cliSandbox) SkillDirectory(ctx context.Context, p string, n int) ([]DiscoveryEntry, bool, error) {
	if !validDiscoveryPath(p) || n < 1 || n > searchVisitLimit {
		return nil, false, fmt.Errorf("bonnie: sandbox: invalid discovery request")
	}
	res, err := c.Exec(ctx, Command{
		Args:        []string{"sh", "-c", discoveryNoLinks + directoryScript, "bonnie-discovery", p, strconv.Itoa(n)},
		outputLimit: 2 << 20,
	})
	if err != nil {
		return nil, false, err
	}
	entries, partial, err := parseDirectory(res, n)
	if err != nil {
		return nil, false, err
	}
	out := make([]DiscoveryEntry, len(entries))
	for i, e := range entries {
		out[i] = DiscoveryEntry{Name: e.Name, Kind: e.Kind}
	}
	return out, partial, nil
}

// SkillFile implements [SkillDiscovery] through sandbox execution. It refuses
// a file that is not regular, has more than one link, exceeds n bytes, or
// changed during the read.
func (c *cliSandbox) SkillFile(ctx context.Context, p string, n int64) (DiscoveryFile, error) {
	if p == "." || !validDiscoveryPath(p) || n < 1 || n > 16<<20 {
		return DiscoveryFile{}, fmt.Errorf("bonnie: sandbox: invalid discovery request")
	}
	res, err := c.Exec(ctx, Command{
		Args:        []string{"sh", "-c", discoveryReadScript, "bonnie-discovery", p, strconv.FormatInt(n, 10)},
		outputLimit: int(n) + 4096,
	})
	if err != nil {
		return DiscoveryFile{}, err
	}
	if res.ExitCode == 44 {
		return DiscoveryFile{}, ErrNotFound
	}
	if !res.OK() {
		return DiscoveryFile{}, fmt.Errorf("bonnie: sandbox: discovery read refused (exit %d)", res.ExitCode)
	}
	return parseDiscoveryFile(res.Stdout, n)
}

// parseDiscoveryFile reads the reply of discoveryReadScript and checks it
// against the request. The reply comes from the guest, so each field is
// checked here also when the script checked it.
func parseDiscoveryFile(out string, limit int64) (DiscoveryFile, error) {
	bad := fmt.Errorf("bonnie: sandbox: invalid discovery protocol")
	id, rest, ok := strings.Cut(out, "\n")
	if !ok || len(id) > 256 {
		return DiscoveryFile{}, bad
	}
	fields := strings.Split(id, ":")
	if len(fields) != 6 {
		return DiscoveryFile{}, bad
	}
	for _, f := range fields {
		if _, err := strconv.ParseUint(f, 10, 64); err != nil {
			return DiscoveryFile{}, bad
		}
	}
	size, _ := strconv.ParseUint(fields[2], 10, 64)
	if fields[5] != "1" || size > uint64(limit) {
		return DiscoveryFile{}, fmt.Errorf("bonnie: sandbox: file is not a permitted discovery source")
	}
	// The identity after the read must be the identity before it, and the
	// byte count must be the size that both report.
	if rest[min(size, uint64(len(rest))):] != "\n"+id+"\n" {
		return DiscoveryFile{}, fmt.Errorf("bonnie: sandbox: file changed during discovery read")
	}
	return DiscoveryFile{Data: []byte(rest[:size]), Identity: id}, nil
}
