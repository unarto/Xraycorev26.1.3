package kcp

import (
	"crypto/cipher"
	"crypto/sha256"

	"github.com/unarto/Xraycorev26.1.3/common/crypto"
)

func NewAEADAESGCMBasedOnSeed(seed string) cipher.AEAD {
	hashedSeed := sha256.Sum256([]byte(seed))
	return crypto.NewAesGcm(hashedSeed[:16])
}
