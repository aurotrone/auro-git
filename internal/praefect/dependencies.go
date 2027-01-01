package praefect

import (
	"github.com/aurotrone/auro-git/internal/grpc/protoregistry"
	"github.com/aurotrone/auro-git/internal/log"
	"github.com/aurotrone/auro-git/internal/praefect/config"
	"github.com/aurotrone/auro-git/internal/praefect/datastore"
	"github.com/aurotrone/auro-git/internal/praefect/nodes"
	"github.com/aurotrone/auro-git/internal/praefect/service"
	"github.com/aurotrone/auro-git/internal/praefect/transactions"
	"github.com/aurotrone/auro-git/proxy"
)

// Dependencies consolidates Praefect service dependencies for injection.
type Dependencies struct {
	Config          config.Config
	Logger          log.Logger
	Coordinator     *Coordinator
	Director        proxy.StreamDirector
	NodeMgr         nodes.Manager
	TxMgr           *transactions.Manager
	Queue           datastore.ReplicationEventQueue
	RepositoryStore datastore.RepositoryStore
	AssignmentStore AssignmentStore
	Router          Router
	Registry        *protoregistry.Registry
	Conns           Connections
	PrimaryGetter   PrimaryGetter
	Checks          []service.CheckFunc
}
