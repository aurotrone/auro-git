//go:build !linux

package cgroups

import (
	"github.com/aurotrone/auro-git/internal/gitaly/config/cgroups"
	"github.com/aurotrone/auro-git/internal/log"
)

func newCgroupManager(cgroups.Config, log.Logger, int) Manager {
	return &NoopManager{}
}

// No-op. The actual pruning operations are implemented in Cgroup V1/V2 managers.
func pruneOldCgroups(cgroups.Config, log.Logger) {}
