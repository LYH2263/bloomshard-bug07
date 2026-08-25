package bloomshard

import "time"

type ShardMeta struct {
    ID        string
    BitCount  uint64
    HashCount uint8
    Inserted  uint64
    Created   time.Time
}

type Snapshot struct {
    NodeID string
    Shards []ShardView
}

type ShardView struct {
    Meta ShardMeta
    Data []byte
}

type Estimate struct {
    ItemsApprox   float64
    FillRatio     float64
    BitCount      uint64
    ShardCount    int
    FalsePositive float64
}

type Stats struct {
    ShardCount   int
    InsertTotal  uint64
    MergeCount   int64
    BitCount     uint64
}

type Health struct {
    OK     bool
    Closed bool
    NodeID string
}
