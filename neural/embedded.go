package neural

import (
	_ "embed"
	"sync"
)

//go:embed panini-seqenc-v2-w8a32.safetensors
var embeddedBytes []byte

var (
	embeddedOnce  sync.Once
	embeddedModel *Model
	embeddedErr   error
)

// Embedded returns the compiled-in pinned Model C checkpoint (panini-seqenc-v2-w8a32.safetensors),
// decoded once and verified against ModelSHA256. The returned *Model is read-only and safe to
// share across goroutines.
func Embedded() (*Model, error) {
	embeddedOnce.Do(func() {
		embeddedModel, embeddedErr = Decode(embeddedBytes, ModelSHA256)
	})
	return embeddedModel, embeddedErr
}
