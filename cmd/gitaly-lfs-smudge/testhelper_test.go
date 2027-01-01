package main

import (
	"path/filepath"
	"testing"

	"github.com/aurotrone/auro-git/internal/gitaly/config"
	"github.com/aurotrone/auro-git/internal/gitlab"
	"github.com/aurotrone/auro-git/internal/testhelper"
)

func TestMain(m *testing.M) {
	testhelper.Run(m)
}

func runTestServer(t *testing.T, options gitlab.TestServerOptions) (config.Gitlab, func()) {
	tempDir := testhelper.TempDir(t)

	gitlab.WriteShellSecretFile(t, tempDir, secretToken)
	secretFilePath := filepath.Join(tempDir, ".gitlab_shell_secret")

	serverURL, serverCleanup := gitlab.NewTestServer(t, options)

	var certPath string
	if options.ServerCertificate != nil {
		certPath = options.ServerCertificate.CertPath
	}

	c := config.Gitlab{URL: serverURL, SecretFile: secretFilePath, HTTPSettings: config.HTTPSettings{
		CAFile: certPath,
	}}

	return c, func() {
		serverCleanup()
	}
}
