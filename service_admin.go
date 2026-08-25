package bloomshard

func (f *Filter) Health() Health {
    f.mu.RLock()
    defer f.mu.RUnlock()
    return Health{OK: !f.closed, Closed: f.closed, NodeID: f.opts.NodeID}
}

func (f *Filter) Stats() Stats {
    return Stats{
        ShardCount:  f.store.Len(),
        InsertTotal: f.store.InsertTotal(),
        MergeCount:  f.merges,
        BitCount:    f.store.TotalBits(),
    }
}

func (f *Filter) ListShards() []ShardMeta {
    shards := f.store.List()
    out := make([]ShardMeta, len(shards))
    for i, s := range shards {
        out[i] = shardMetaFromInternal(s.Meta())
    }
    return out
}
