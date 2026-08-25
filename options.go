package bloomshard

type Options struct {
    NodeID      string
    DefaultBits uint64
    DefaultHash uint8
    MaxShards   int
    AuditPath   string
}

func (o Options) withDefaults() Options {
    if o.NodeID == "" {
        o.NodeID = "local"
    }
    if o.DefaultBits == 0 {
        o.DefaultBits = 65536
    }
    if o.DefaultHash == 0 {
        o.DefaultHash = 4
    }
    if o.MaxShards <= 0 {
        o.MaxShards = 32
    }
    return o
}
