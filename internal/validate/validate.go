package validate

import (
    "errors"
    "strings"
)

var ErrBad = errors.New("validate: bad input")

func ShardID(id string) error {
    if id == "" || len(id) > 128 {
        return ErrBad
    }
    if strings.ContainsAny(id, "/\\ \t\n") {
        return ErrBad
    }
    return nil
}

func Key(key []byte) error {
    if len(key) == 0 {
        return ErrBad
    }
    if len(key) > 4096 {
        return ErrBad
    }
    return nil
}

func BloomParams(bits uint64, k uint8) error {
    if bits < 64 {
        return ErrBad
    }
    if k == 0 || k > 16 {
        return ErrBad
    }
    return nil
}

type ShardInput struct {
    ID   string
    Bits uint64
    K    uint8
}

func Shard(in ShardInput) error {
    if err := ShardID(in.ID); err != nil {
        return err
    }
    return BloomParams(in.Bits, in.K)
}
