package sandbox

import (
	"context"
	"github.com/mark3labs/bonnie/internal/skillfs"
)

// DiscoveryEntry describes a direct workspace child without following links.
type DiscoveryEntry = skillfs.Entry

// DiscoveryFile holds bounded file bytes and a stable stat identity.
type DiscoveryFile = skillfs.File

// SkillDiscovery is an optional sandbox capability. Operations accept only
// workspace-relative paths (root is "."). An implementation must reject every
// symlink component and nonregular file, and bound reads before allocation.
//
// An implementation that reads the host filesystem (Local, Landlock) must also
// pin its root, so that a link or a rename cannot lead the read out of the
// workspace. An implementation for a remote workspace (Docker, Microsandbox)
// must not consult the host. It can run its checks in the guest, where a link
// reaches only files that the agent can read already; the caller treats each
// reply as untrusted data.
type SkillDiscovery interface {
	SkillDirectory(context.Context, string, int) ([]DiscoveryEntry, bool, error)
	SkillFile(context.Context, string, int64) (DiscoveryFile, error)
}
