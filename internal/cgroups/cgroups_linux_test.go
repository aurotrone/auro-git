//go:build linux

package cgroups

import (
	"testing"

	"github.com/aurotrone/auro-git/internal/gitaly/config/cgroups"
	"github.com/aurotrone/auro-git/internal/testhelper"
	"github.com/stretchr/testify/require"
)

func TestNewManagerNoop(t *testing.T) {
	require.IsType(t, &NoopManager{}, NewManager(cgroups.Config{}, testhelper.SharedLogger(t), 1))
}
