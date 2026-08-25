package bloomshard

import (
    "sync"

    "github.com/LYH2263/go-bloomshard/internal/audit"
    "github.com/LYH2263/go-bloomshard/internal/shard"
)

type Filter struct {
    opts   Options
    store  *shard.Store
    audit  *audit.Logger
    mu     sync.RWMutex
    closed bool
    merges int64
}

func New(opts Options) (*Filter, error) {
    o := opts.withDefaults()
    f := &Filter{
        opts:  o,
        store: shard.NewStore(o.MaxShards),
    }
    if o.AuditPath != "" {
        lg, err := audit.Open(o.AuditPath)
        if err != nil {
            return nil, err
        }
        f.audit = lg
    }
    return f, nil
}

func (f *Filter) Close() error {
    f.mu.Lock()
    defer f.mu.Unlock()
    f.closed = true
    if f.audit != nil {
        return f.audit.Close()
    }
    return nil
}

func (f *Filter) checkOpen() error {
    f.mu.RLock()
    defer f.mu.RUnlock()
    if f.closed {
        return ErrClosed
    }
    return nil
}

func (f *Filter) ensureShard(id string) (*shard.Shard, error) {
    if s, ok := f.store.Get(id); ok {
        return s, nil
    }
    s := shard.New(id, f.opts.DefaultBits, f.opts.DefaultHash)
    if err := f.store.Add(s); err != nil {
        return nil, mapStoreErr(err)
    }
    if f.audit != nil {
        f.audit.Printf("create shard=%s bits=%d", id, f.opts.DefaultBits)
    }
    return s, nil
}
