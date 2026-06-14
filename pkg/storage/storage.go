package storage

// Store abstracts chunk-level object storage operations.
type Store interface {
	PutChunk(chunkID string, data []byte) error
	GetChunk(chunkID string) ([]byte, error)
	DeleteChunk(chunkID string) error
	EnsureBucket() error
}
