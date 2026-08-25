package hash

import "hash/fnv"

func ShardIndex(key []byte, shardCount int) int {
    if shardCount <= 0 {
        return 0
    }
    h := fnv.New32a()
    _, _ = h.Write(key)
    return int(h.Sum32() % uint32(shardCount))
}

func RouteKey(key []byte, shardIDs []string) string {
    if len(shardIDs) == 0 {
        return ""
    }
    idx := ShardIndex(key, len(shardIDs))
    return shardIDs[idx]
}

func StableSlot(key []byte, slots int) int {
    if slots <= 0 {
        return 0
    }
    return ShardIndex(key, slots)
}
