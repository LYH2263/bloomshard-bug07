package bitmap

import (
    "math"
    "sync"
)

type Filter struct {
    mu     sync.RWMutex
    bits   []uint64
    m      uint64
    k      uint8
    insert uint64
}

func New(m uint64, k uint8) *Filter {
    if m == 0 {
        m = 65536
    }
    if k == 0 {
        k = 4
    }
    words := (m + 63) / 64
    return &Filter{
        bits: make([]uint64, words),
        m:    m,
        k:    k,
    }
}

func FromWords(m uint64, k uint8, words []uint64) *Filter {
    cp := make([]uint64, len(words))
    copy(cp, words)
    return &Filter{bits: cp, m: m, k: k}
}

func (f *Filter) BitCount() uint64 { return f.m }
func (f *Filter) HashCount() uint8 { return f.k }
func (f *Filter) InsertCount() uint64 {
    f.mu.RLock()
    defer f.mu.RUnlock()
    return f.insert
}

func (f *Filter) Set(pos uint64) {
    idx := pos / 64
    off := pos % 64
    if idx >= uint64(len(f.bits)) {
        return
    }
    f.bits[idx] |= 1 << off
}

func (f *Filter) Test(pos uint64) bool {
    idx := pos / 64
    off := pos % 64
    if idx >= uint64(len(f.bits)) {
        return false
    }
    return f.bits[idx]&(1<<off) != 0
}

func (f *Filter) InsertPositions(positions []uint64) {
    f.mu.Lock()
    defer f.mu.Unlock()
    for _, p := range positions {
        f.Set(p)
    }
    f.insert++
}

func (f *Filter) ContainsPositions(positions []uint64) bool {
    f.mu.RLock()
    defer f.mu.RUnlock()
    for _, p := range positions {
        if !f.Test(p) {
            return false
        }
    }
    return len(positions) > 0
}

func (f *Filter) PopCount() uint64 {
    f.mu.RLock()
    defer f.mu.RUnlock()
    var n uint64
    for _, w := range f.bits {
        n += popcount(w)
    }
    return n
}

func popcount(x uint64) uint64 {
    return uint64(bitsOnes64(x))
}

func bitsOnes64(x uint64) int {
    // stdlib bits.OnesCount64 equivalent without import for tiny helper
    c := 0
    for x != 0 {
        c++
        x &= x - 1
    }
    return c
}

func (f *Filter) FillRatio() float64 {
    if f.m == 0 {
        return 0
    }
    return float64(f.PopCount()) / float64(f.m)
}

func (f *Filter) EstimateItems() float64 {
    f.mu.RLock()
    n := f.PopCount()
    m := f.m
    k := float64(f.k)
    f.mu.RUnlock()
    if m == 0 || k == 0 {
        return 0
    }
    ratio := float64(n) / float64(m)
    if ratio >= 1 {
        return math.Inf(1)
    }
    return -float64(m) * math.Log(1-ratio) / k
}

func (f *Filter) FalsePositiveRate() float64 {
    f.mu.RLock()
    n := f.PopCount()
    m := f.m
    k := float64(f.k)
    f.mu.RUnlock()
    if m == 0 {
        return 0
    }
    return math.Pow(float64(n)/float64(m), k)
}

func (f *Filter) Words() []uint64 {
    f.mu.RLock()
    defer f.mu.RUnlock()
    out := make([]uint64, len(f.bits))
    copy(out, f.bits)
    return out
}

func (f *Filter) ReplaceWords(words []uint64) {
    f.mu.Lock()
    defer f.mu.Unlock()
    cp := make([]uint64, len(words))
    copy(cp, words)
    f.bits = cp
}

func (f *Filter) OrInPlace(other *Filter) error {
    if other == nil {
        return nil
    }
    if f.m != other.m || f.k != other.k {
        return ErrIncompatible
    }
    f.mu.Lock()
    other.mu.RLock()
    defer other.mu.RUnlock()
    defer f.mu.Unlock()
    if len(other.bits) > len(f.bits) {
        grown := make([]uint64, len(other.bits))
        copy(grown, f.bits)
        f.bits = grown
    }
    for i := range other.bits {
        if i < len(f.bits) {
            f.bits[i] |= other.bits[i]
        }
    }
    if other.insert > f.insert {
        f.insert = other.insert
    }
    return nil
}

var ErrIncompatible = errIncompatible{}

type errIncompatible struct{}

func (errIncompatible) Error() string { return "bitmap: incompatible dimensions" }
