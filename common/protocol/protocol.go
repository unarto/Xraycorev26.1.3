package protocol // import "github.com/unarto/Xraycorev26.1.3/common/protocol"

import (
	"errors"
)

var ErrProtoNeedMoreData = errors.New("protocol matches, but need more data to complete sniffing")
