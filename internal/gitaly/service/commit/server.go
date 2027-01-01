package commit

import (
	"github.com/aurotrone/auro-git/internal/git/catfile"
	"github.com/aurotrone/auro-git/internal/git/gitcmd"
	"github.com/aurotrone/auro-git/internal/git/localrepo"
	"github.com/aurotrone/auro-git/internal/gitaly/config"
	"github.com/aurotrone/auro-git/internal/gitaly/service"
	"github.com/aurotrone/auro-git/internal/gitaly/storage"
	"github.com/aurotrone/auro-git/internal/gitaly/transaction"
	"github.com/aurotrone/auro-git/internal/log"
	"github.com/aurotrone/auro-git/proto/go/gitalypb"
)

type server struct {
	gitalypb.UnimplementedCommitServiceServer
	logger           log.Logger
	locator          storage.Locator
	gitCmdFactory    gitcmd.CommandFactory
	catfileCache     catfile.Cache
	cfg              config.Cfg
	localRepoFactory localrepo.Factory
	txManager        transaction.Manager
}

// NewServer creates a new instance of a grpc CommitServiceServer
func NewServer(deps *service.Dependencies) gitalypb.CommitServiceServer {
	return &server{
		logger:           deps.GetLogger(),
		locator:          deps.GetLocator(),
		gitCmdFactory:    deps.GetGitCmdFactory(),
		catfileCache:     deps.GetCatfileCache(),
		cfg:              deps.GetCfg(),
		localRepoFactory: deps.GetRepositoryFactory(),
		txManager:        deps.GetTxManager(),
	}
}
