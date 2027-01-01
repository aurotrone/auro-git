package objectpool

import (
	"github.com/aurotrone/auro-git/internal/git/catfile"
	"github.com/aurotrone/auro-git/internal/git/gitcmd"
	housekeepingmgr "github.com/aurotrone/auro-git/internal/git/housekeeping/manager"
	"github.com/aurotrone/auro-git/internal/git/localrepo"
	"github.com/aurotrone/auro-git/internal/gitaly/service"
	"github.com/aurotrone/auro-git/internal/gitaly/storage"
	"github.com/aurotrone/auro-git/internal/gitaly/storage/counter"
	"github.com/aurotrone/auro-git/internal/gitaly/storage/relational"
	"github.com/aurotrone/auro-git/internal/gitaly/storage/storagemgr/partition/migration"
	"github.com/aurotrone/auro-git/internal/gitaly/transaction"
	"github.com/aurotrone/auro-git/internal/log"
	"github.com/aurotrone/auro-git/proto/go/gitalypb"
)

type server struct {
	gitalypb.UnimplementedObjectPoolServiceServer
	logger                 log.Logger
	locator                storage.Locator
	gitCmdFactory          gitcmd.CommandFactory
	catfileCache           catfile.Cache
	txManager              transaction.Manager
	node                   storage.Node
	housekeepingManager    housekeepingmgr.Manager
	repositoryCounter      *counter.RepositoryCounter
	localRepoFactory       localrepo.Factory
	migrationStateManager  migration.StateManager
	objectPoolStateManager relational.ObjectPoolStateManager
}

// NewServer creates a new instance of a gRPC repo server
func NewServer(deps *service.Dependencies) gitalypb.ObjectPoolServiceServer {
	return &server{
		logger:                 deps.GetLogger(),
		locator:                deps.GetLocator(),
		gitCmdFactory:          deps.GetGitCmdFactory(),
		catfileCache:           deps.GetCatfileCache(),
		txManager:              deps.GetTxManager(),
		node:                   deps.GetNode(),
		housekeepingManager:    deps.GetHousekeepingManager(),
		repositoryCounter:      deps.GetRepositoryCounter(),
		localRepoFactory:       deps.GetRepositoryFactory(),
		migrationStateManager:  deps.GetMigrationStateManager(),
		objectPoolStateManager: deps.GetObjectPoolStateManager(),
	}
}
