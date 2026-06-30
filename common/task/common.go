package task

import "github.com/unarto/Xraycorev26.1.3/common"

// Close returns a func() that closes v.
func Close(v interface{}) func() error {
	return func() error {
		return common.Close(v)
	}
}
