package bloomshard

import (
    "context"

    "github.com/LYH2263/go-bloomshard/internal/validate"
)

func (f *Filter) Insert(ctx context.Context, shardID string, key []byte) error {
    if err := ctx.Err(); err != nil {
        return err
    }
    if err := f.checkOpen(); err != nil {
        return err
    }
    if err := validate.ShardID(shardID); err != nil {
        return ErrBadInput
    }
    if err := validate.Key(key); err != nil {
        return ErrBadInput
    }
    s, err := f.ensureShard(shardID)
    if err != nil {
        return err
    }
    s.Insert(key)
    f.store.RecordInsert()
    if f.audit != nil {
        f.audit.Printf("insert shard=%s key_len=%d", shardID, len(key))
    }
    return nil
}

func (f *Filter) Contains(ctx context.Context, shardID string, key []byte) (bool, error) {
    if err := ctx.Err(); err != nil {
        return false, err
    }
    if err := f.checkOpen(); err != nil {
        return false, err
    }
    if shardID == "" || len(key) == 0 {
        return false, ErrBadInput
    }
    s, ok := f.store.Get(shardID)
    if !ok {
        return false, ErrNotFound
    }
    return s.Contains(key), nil
}
