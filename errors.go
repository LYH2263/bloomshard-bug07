package bloomshard

import "errors"

var (
    ErrClosed      = errors.New("bloomshard: filter closed")
    ErrNotFound    = errors.New("bloomshard: shard not found")
    ErrDuplicate   = errors.New("bloomshard: duplicate shard id")
    ErrBadInput    = errors.New("bloomshard: bad input")
    ErrIncompatible = errors.New("bloomshard: incompatible shard")
)
