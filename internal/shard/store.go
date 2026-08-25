package shard

import (
    "errors"
    "sort"
    "sync"
)

var (
    ErrDuplicate = errors.New("shardstore: duplicate shard id")
    ErrNotFound  = errors.New("shardstore: shard not found")
    ErrFull      = errors.New("shardstore: store full")
)

type Store struct {
    mu      sync.RWMutex
    shards  map[string]*Shard
    order   []string
    max     int
    inserts uint64
}

func NewStore(max int) *Store {
    return &Store{
        shards: make(map[string]*Shard),
        order:  make([]string, 0, 4),
        max:    max,
    }
}

func (st *Store) Add(s *Shard) error {
    st.mu.Lock()
    defer st.mu.Unlock()
    if _, ok := st.shards[s.ID]; ok {
        return ErrDuplicate
    }
    if len(st.shards) >= st.max {
        return ErrFull
    }
    st.shards[s.ID] = s
    st.order = append(st.order, s.ID)
    sort.Strings(st.order)
    return nil
}

func (st *Store) Get(id string) (*Shard, bool) {
    st.mu.RLock()
    defer st.mu.RUnlock()
    s, ok := st.shards[id]
    return s, ok
}

func (st *Store) MustGet(id string) (*Shard, error) {
    s, ok := st.Get(id)
    if !ok {
        return nil, ErrNotFound
    }
    return s, nil
}

func (st *Store) List() []*Shard {
    st.mu.RLock()
    defer st.mu.RUnlock()
    out := make([]*Shard, 0, len(st.order))
    for _, id := range st.order {
        out = append(out, st.shards[id])
    }
    return out
}

func (st *Store) IDs() []string {
    st.mu.RLock()
    defer st.mu.RUnlock()
    out := make([]string, len(st.order))
    copy(out, st.order)
    return out
}

func (st *Store) Len() int {
    st.mu.RLock()
    defer st.mu.RUnlock()
    return len(st.shards)
}

func (st *Store) RecordInsert() {
    st.mu.Lock()
    st.inserts++
    st.mu.Unlock()
}

func (st *Store) InsertTotal() uint64 {
    st.mu.RLock()
    defer st.mu.RUnlock()
    return st.inserts
}

func (st *Store) TotalBits() uint64 {
    st.mu.RLock()
    defer st.mu.RUnlock()
    var n uint64
    for _, s := range st.shards {
        n += s.filter.BitCount()
    }
    return n
}

func (st *Store) ReplaceAll(shards []*Shard) {
    st.mu.Lock()
    defer st.mu.Unlock()
    st.shards = make(map[string]*Shard, len(shards))
    st.order = st.order[:0]
    st.inserts = 0
    for _, s := range shards {
        st.shards[s.ID] = s
        st.order = append(st.order, s.ID)
        st.inserts += s.filter.InsertCount()
    }
    sort.Strings(st.order)
}

func (st *Store) Snapshot() []*Shard {
    st.mu.RLock()
    defer st.mu.RUnlock()
    out := make([]*Shard, 0, len(st.order))
    for _, id := range st.order {
        src := st.shards[id]
        cp := New(src.ID, src.filter.BitCount(), src.filter.HashCount())
        cp.filter.ReplaceWords(src.filter.Words())
        for i := uint64(0); i < src.filter.InsertCount(); i++ {
            cp.filter.InsertPositions(nil)
        }
        cp.created = src.created
        out = append(out, cp)
    }
    return out
}
