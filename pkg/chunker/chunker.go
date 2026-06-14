package chunker

import (
    "io"
    "file-storage/pkg/hasher"
)

type Chunk struct {
    Index    int
    Data     []byte
    Checksum string
    Size     int
}

func Split(r io.Reader, chunkSize int64) ([]Chunk, error) {
    var chunks []Chunk
    buf := make([]byte, chunkSize)
    index := 0

    for {
        n, err := io.ReadFull(r, buf)
        if n > 0 {
            data := make([]byte, n)
            copy(data, buf[:n])
            chunks = append(chunks, Chunk{
                Index:    index,
                Data:     data,
                Checksum: hasher.SHA256Bytes(data),
                Size:     n,
            })
            index++
        }
        if err == io.EOF || err == io.ErrUnexpectedEOF {
            break
        }
        if err != nil {
            return nil, err
        }
    }
    return chunks, nil
}