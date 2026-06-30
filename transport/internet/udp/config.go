package udp

import (
	"github.com/unarto/Xraycorev26.1.3/common"
	"github.com/unarto/Xraycorev26.1.3/transport/internet"
)

func init() {
	common.Must(internet.RegisterProtocolConfigCreator(protocolName, func() interface{} {
		return new(Config)
	}))
}
