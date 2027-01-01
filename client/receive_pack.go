package client

import (
	"context"
	"io"

	"github.com/aurotrone/auro-git/internal/gitaly/gitalyclient"
	"github.com/aurotrone/auro-git/proto/go/gitalypb"
	"google.golang.org/grpc"
)

// ReceivePack proxies an SSH git-receive-pack (git push) session to Gitaly
func ReceivePack(ctx context.Context, conn *grpc.ClientConn, stdin io.Reader, stdout, stderr io.Writer, req *gitalypb.SSHReceivePackRequest) (int32, error) {
	return gitalyclient.ReceivePack(ctx, conn, stdin, stdout, stderr, req)
}
