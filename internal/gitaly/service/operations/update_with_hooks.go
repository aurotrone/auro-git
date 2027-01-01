package operations

import (
	"context"

	"github.com/aurotrone/auro-git/internal/git"
	"github.com/aurotrone/auro-git/internal/git/quarantine"
	"github.com/aurotrone/auro-git/proto/go/gitalypb"
)

func (s *Server) updateReferenceWithHooks(
	ctx context.Context,
	repo *gitalypb.Repository,
	user *gitalypb.User,
	quarantine *quarantine.Dir,
	reference git.ReferenceName,
	newrev, oldrev git.ObjectID,
	pushOptions ...string,
) error {
	return s.updater.UpdateReference(ctx, repo, user, quarantine, reference, newrev, oldrev, pushOptions...)
}
