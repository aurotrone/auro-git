package partition

import (
	"github.com/aurotrone/auro-git/internal/backup"
	"github.com/aurotrone/auro-git/internal/gitaly/service"
	"github.com/aurotrone/auro-git/internal/gitaly/storage"
	"github.com/aurotrone/auro-git/internal/gitaly/transaction"
	"github.com/aurotrone/auro-git/internal/log"
	"github.com/aurotrone/auro-git/proto/go/gitalypb"
)

type server struct {
	gitalypb.UnimplementedPartitionServiceServer
	logger     log.Logger
	txManager  transaction.Manager
	node       storage.Node
	backupSink *backup.Sink
}

// NewServer creates a new instance of a gRPC repo server
func NewServer(deps *service.Dependencies) gitalypb.PartitionServiceServer {
	return &server{
		logger:     deps.GetLogger(),
		txManager:  deps.GetTxManager(),
		node:       deps.GetNode(),
		backupSink: deps.GetBackupSink(),
	}
}
