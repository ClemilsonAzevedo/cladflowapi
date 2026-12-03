package uid

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync/atomic"
	"time"

	"go.bryk.io/pkg/ulid"
)

var fallbackCounter uint64

func New() string {
	id, err := ulid.New()
	if err != nil {
		seq := atomic.AddUint64(&fallbackCounter, 1)
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%s", time.Now().UnixNano(), seq, err.Error())))
		return "fallback_" + hex.EncodeToString(sum[:])[:24]
	}
	return id.String()
}
