package merge

import (
    "github.com/LYH2263/go-bloomshard/internal/shard"
)

type Result struct {
    TargetID string
    Sources  []string
    Merged   bool
}

func MergeShard(target, source *shard.Shard) error {
    if target == nil || source == nil {
        return ErrNilShard
    }
    if target.Meta().BitCount != source.Meta().BitCount ||
        target.Meta().HashCount != source.Meta().HashCount {
        return ErrIncompatible
    }
    return target.MergeFrom(source)
}

func MergeAll(into *shard.Shard, sources []*shard.Shard) (Result, error) {
    res := Result{TargetID: into.ID}
    for _, s := range sources {
        if s.ID == into.ID {
            continue
        }
        if err := MergeShard(into, s); err != nil {
            return res, err
        }
        res.Sources = append(res.Sources, s.ID)
    }
    res.Merged = len(res.Sources) > 0
    return res, nil
}

var (
    ErrNilShard      = errNil{}
    ErrIncompatible  = errIncompat{}
)

type errNil struct{}
func (errNil) Error() string { return "merge: nil shard" }

type errIncompat struct{}
func (errIncompat) Error() string { return "merge: incompatible shard" }

func EstimateUnion(shards []*shard.Shard) float64 {
    if len(shards) == 0 {
        return 0
    }
    var max float64
    for _, s := range shards {
        est := s.Filter().EstimateItems()
        if est > max {
            max = est
        }
    }
    return max
}
