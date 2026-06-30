package signal_test

import (
	"testing"

	. "github.com/unarto/Xraycorev26.1.3/common/signal"
)

func TestNotifierSignal(t *testing.T) {
	n := NewNotifier()

	w := n.Wait()
	n.Signal()

	select {
	case <-w:
	default:
		t.Fail()
	}
}
