package internalgitaly

import (
	"github.com/aurotrone/auro-git/internal/gitaly/config"
	"github.com/aurotrone/auro-git/internal/gitaly/service"
	"github.com/aurotrone/auro-git/internal/gitaly/storage"
	"github.com/aurotrone/auro-git/internal/gitaly/storage/relational"
	"github.com/aurotrone/auro-git/internal/gitlab"
	"github.com/aurotrone/auro-git/internal/log"
	"github.com/aurotrone/auro-git/proto/go/gitalypb"
)

type server struct {
	gitalypb.UnimplementedInternalGitalyServer
	logger       log.Logger
	storages     []config.Storage
	locator      storage.Locator
	poolStore    relational.PoolStore
	gitlabClient gitlab.Client
}

// NewServer return an instance of the Gitaly service.
func NewServer(deps *service.Dependencies) gitalypb.InternalGitalyServer {
	return &server{
		logger:       deps.GetLogger(),
		storages:     deps.GetCfg().Storages,
		locator:      deps.GetLocator(),
		poolStore:    deps.GetPoolMetadataStore(),
		gitlabClient: deps.GetGitlabClient(),
	}
}
