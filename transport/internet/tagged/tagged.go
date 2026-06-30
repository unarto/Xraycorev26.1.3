package tagged

import (
	"context"

	"github.com/unarto/Xraycorev26.1.3/common/net"
	"github.com/unarto/Xraycorev26.1.3/features/routing"
)

type DialFunc func(ctx context.Context, dispatcher routing.Dispatcher, dest net.Destination, tag string) (net.Conn, error)

var Dialer DialFunc
