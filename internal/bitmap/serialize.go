package bitmap

import (
    "encoding/binary"
    "errors"
)

var ErrBadWire = errors.New("bitmap: bad wire format")

func MarshalWords(words []uint64) []byte {
    buf := make([]byte, 8+len(words)*8)
    binary.LittleEndian.PutUint64(buf[:8], uint64(len(words)))
    for i, w := range words {
        binary.LittleEndian.PutUint64(buf[8+i*8:], w)
    }
    return buf
}

func UnmarshalWords(p []byte) ([]uint64, error) {
    if len(p) < 8 {
        return nil, ErrBadWire
    }
    n := binary.LittleEndian.Uint64(p[:8])
    need := 8 + int(n)*8
    if len(p) < need {
        return nil, ErrBadWire
    }
    out := make([]uint64, n)
    for i := uint64(0); i < n; i++ {
        out[i] = binary.LittleEndian.Uint64(p[8+i*8:])
    }
    return out, nil
}

func CloneWords(src []uint64) []uint64 {
    if src == nil {
        return nil
    }
    out := make([]uint64, len(src))
    copy(out, src)
    return out
}
