package backup

import (
	"github.com/aurotrone/auro-git/internal/backup"
	"github.com/aurotrone/auro-git/internal/gitaly/service"
	"github.com/aurotrone/auro-git/proto/go/gitalypb"
)

type server struct {
	gitalypb.UnimplementedBackupServiceServer
	backupSink *backup.Sink
}

// NewServer creates a new instance of a gRPC backup server.
func NewServer(deps *service.Dependencies) gitalypb.BackupServiceServer {
	return &server{
		backupSink: deps.GetBackupSink(),
	}
}
