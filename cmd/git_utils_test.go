package cmd

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRepoFromRemote(t *testing.T) {
	for _, remote := range []string{
		"git@github.com:acme/backend.git\n",
		"ssh://git@github.com:22/acme/backend.git",
		"https://github.com/acme/backend",
		"https://github.com/acme/backend.git/",
		"https://x-access-token:secret@github.com/acme/backend.git",
	} {
		require.Equal(t, "acme/backend", repoFromRemote(remote), remote)
	}
}
