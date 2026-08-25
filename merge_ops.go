package bloomshard

import (
    "context"

    "github.com/LYH2263/go-bloomshard/internal/merge"
    "github.com/LYH2263/go-bloomshard/internal/validate"
)

func (f *Filter) MergeShard(ctx context.Context, targetID, sourceID string) error {
    if err := ctx.Err(); err != nil {
        return err
    }
    if err := f.checkOpen(); err != nil {
        return err
    }
    if err := validate.ShardID(targetID); err != nil {
        return ErrBadInput
    }
    if err := validate.ShardID(sourceID); err != nil {
        return ErrBadInput
    }
    if targetID == sourceID {
        return ErrBadInput
    }
    target, err := f.store.MustGet(targetID)
    if err != nil {
        return mapStoreErr(err)
    }
    source, err := f.store.MustGet(sourceID)
    if err != nil {
        return mapStoreErr(err)
    }
    if err := merge.MergeShard(target, source); err != nil {
        return ErrIncompatible
    }
    f.mu.Lock()
    f.merges++
    f.mu.Unlock()
    if f.audit != nil {
        f.audit.Printf("merge target=%s source=%s", targetID, sourceID)
    }
    return nil
}

func (f *Filter) Estimate(ctx context.Context) (Estimate, error) {
    if err := ctx.Err(); err != nil {
        return Estimate{}, err
    }
    if err := f.checkOpen(); err != nil {
        return Estimate{}, err
    }
    shards := f.store.List()
    if len(shards) == 0 {
        return Estimate{}, nil
    }
    var fillSum float64
    var bits uint64
    var fp float64
    for _, s := range shards {
        fillSum += s.Filter().FillRatio()
        bits += s.Filter().BitCount()
        fp += s.Filter().FalsePositiveRate()
    }
    avgFill := fillSum / float64(len(shards))
    avgFP := fp / float64(len(shards))
    return Estimate{
        ItemsApprox:   merge.EstimateUnion(shards),
        FillRatio:     avgFill,
        BitCount:      bits,
        ShardCount:    len(shards),
        FalsePositive: avgFP,
    }, nil
}
