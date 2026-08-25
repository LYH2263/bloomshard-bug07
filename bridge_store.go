package bloomshard

import (
    "errors"

    "github.com/LYH2263/go-bloomshard/internal/shard"
)

func shardMetaFromInternal(m shard.Meta) ShardMeta {
    return ShardMeta{
        ID:        m.ID,
        BitCount:  m.BitCount,
        HashCount: m.HashCount,
        Inserted:  m.Inserted,
        Created:   m.Created,
    }
}

func viewFromShard(s *shard.Shard) ShardView {
    return ShardView{
        Meta: shardMetaFromInternal(s.Meta()),
        Data: marshalShardData(s),
    }
}

func marshalShardData(s *shard.Shard) []byte {
    words := s.Words()
    // simple length-prefixed uint64 words
    n := len(words)
    out := make([]byte, 8+8*n)
    putU64(out[:8], uint64(n))
    for i, w := range words {
        putU64(out[8+i*8:], w)
    }
    return out
}

func putU64(b []byte, v uint64) {
    for i := 0; i < 8; i++ {
        b[i] = byte(v >> (8 * i))
    }
}

func mapStoreErr(err error) error {
    if err == nil {
        return nil
    }
    switch {
    case errors.Is(err, shard.ErrDuplicate):
        return ErrDuplicate
    case errors.Is(err, shard.ErrNotFound):
        return ErrNotFound
    case errors.Is(err, shard.ErrFull):
        return ErrBadInput
    default:
        return err
    }
}
