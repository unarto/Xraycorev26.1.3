package taggedimpl

import (
	"context"

	"github.com/unarto/Xraycorev26.1.3/common/errors"
	"github.com/unarto/Xraycorev26.1.3/common/net"
	"github.com/unarto/Xraycorev26.1.3/common/net/cnc"
	"github.com/unarto/Xraycorev26.1.3/common/session"
	"github.com/unarto/Xraycorev26.1.3/core"
	"github.com/unarto/Xraycorev26.1.3/features/routing"
	"github.com/unarto/Xraycorev26.1.3/transport/internet/tagged"
)

func DialTaggedOutbound(ctx context.Context, dispatcher routing.Dispatcher, dest net.Destination, tag string) (net.Conn, error) {
	if core.FromContext(ctx) == nil {
		return nil, errors.New("Instance context variable is not in context, dial denied. ")
	}
	content := new(session.Content)
	content.SkipDNSResolve = true

	ctx = session.ContextWithContent(ctx, content)
	ctx = session.SetForcedOutboundTagToContext(ctx, tag)

	r, err := dispatcher.Dispatch(ctx, dest)
	if err != nil {
		return nil, err
	}
	var readerOpt cnc.ConnectionOption
	if dest.Network == net.Network_TCP {
		readerOpt = cnc.ConnectionOutputMulti(r.Reader)
	} else {
		readerOpt = cnc.ConnectionOutputMultiUDP(r.Reader)
	}
	return cnc.NewConnection(cnc.ConnectionInputMulti(r.Writer), readerOpt), nil
}

func init() {
	tagged.Dialer = DialTaggedOutbound
}
