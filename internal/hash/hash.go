package hash

import (
    "encoding/binary"
    "hash/fnv"
)

type Hasher struct {
    k uint8
    m uint64
}

func New(m uint64, k uint8) *Hasher {
    if k == 0 {
        k = 4
    }
    return &Hasher{k: k, m: m}
}

func (h *Hasher) Positions(key []byte) []uint64 {
    if h.m == 0 {
        return nil
    }
    base := fnv1a64(key)
    out := make([]uint64, h.k)
    for i := uint8(0); i < h.k; i++ {
        mixed := base + uint64(i)*0x9e3779b97f4a7c15
        mixed ^= mixed >> 33
        mixed *= 0xff51afd7ed558ccd
        mixed ^= mixed >> 33
        out[i] = mixed % h.m
    }
    return out
}

func fnv1a64(b []byte) uint64 {
    h := fnv.New64a()
    _, _ = h.Write(b)
    return h.Sum64()
}

func DoubleHash(seed uint64, i uint8, m uint64) uint64 {
    if m == 0 {
        return 0
    }
    v := seed + uint64(i)*0x27d4eb2f165667c5
    v ^= v >> 33
    v *= 0xc4ceb9fe1a85ec53
    v ^= v >> 33
    return v % m
}

func KeyDigest(key []byte) uint64 {
    if len(key) == 0 {
        return 0
    }
    var buf [8]byte
    copy(buf[:], key[:min(len(key), 8)])
    return binary.LittleEndian.Uint64(buf[:])
}

func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}
