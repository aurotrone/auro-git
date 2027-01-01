package diff

import (
	"testing"

	"github.com/aurotrone/auro-git/internal/gitaly/config"
	"github.com/aurotrone/auro-git/internal/gitaly/service"
	"github.com/aurotrone/auro-git/internal/gitaly/service/repository"
	"github.com/aurotrone/auro-git/internal/grpc/client"
	"github.com/aurotrone/auro-git/internal/testhelper"
	"github.com/aurotrone/auro-git/internal/testhelper/testcfg"
	"github.com/aurotrone/auro-git/internal/testhelper/testserver"
	"github.com/aurotrone/auro-git/proto/go/gitalypb"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

func TestMain(m *testing.M) {
	testhelper.Run(m)
}

func setupDiffService(tb testing.TB, opt ...testserver.GitalyServerOpt) (config.Cfg, gitalypb.DiffServiceClient) {
	cfg := testcfg.Build(tb)

	addr := testserver.RunGitalyServer(tb, cfg, func(srv *grpc.Server, deps *service.Dependencies) {
		gitalypb.RegisterDiffServiceServer(srv, NewServer(deps))
		gitalypb.RegisterRepositoryServiceServer(srv, repository.NewServer(deps))
	}, opt...)
	cfg.SocketPath = addr

	conn, err := client.New(testhelper.Context(tb), addr)
	require.NoError(tb, err)
	tb.Cleanup(func() { testhelper.MustClose(tb, conn) })

	return cfg, gitalypb.NewDiffServiceClient(conn)
}
