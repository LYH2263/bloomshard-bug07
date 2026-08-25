package bloomshard

import (
	"github.com/LYH2263/go-bloomshard/internal/shard"
)

func (f *Filter) ExportSnapshot() (Snapshot, error) {
	if err := f.checkOpen(); err != nil {
		return Snapshot{}, err
	}
	shards := f.store.Snapshot()
	views := make([]ShardView, len(shards))
	for i, s := range shards {
		views[i] = viewFromShard(s)
	}
	snap := Snapshot{NodeID: f.opts.NodeID, Shards: views}
	if f.audit != nil {
		f.audit.Printf("export shards=%d", len(views))
	}
	return snap, nil
}

func (f *Filter) ImportSnapshot(snap Snapshot) error {
	if err := f.checkOpen(); err != nil {
		return err
	}
	shards := make([]*shard.Shard, 0, len(snap.Shards))
	for _, v := range snap.Shards {
		words := unmarshalShardData(v.Data)
		s := shard.FromWire(v.Meta.ID, v.Meta.BitCount, v.Meta.HashCount, words, v.Meta.Inserted)
		shards = append(shards, s)
	}
	f.store.ReplaceAll(shards)
	if f.audit != nil {
		f.audit.Printf("import shards=%d", len(shards))
	}
	return nil
}

func unmarshalShardData(p []byte) []uint64 {
	if len(p) < 8 {
		return nil
	}
	n := getU64(p[:8])
	need := 8 + int(n)*8
	if len(p) < need {
		return nil
	}
	out := make([]uint64, n)
	for i := uint64(0); i < n; i++ {
		out[i] = getU64(p[8+i*8 : 8+i*8+8])
	}
	return out
}

func getU64(b []byte) uint64 {
	var v uint64
	for i := 0; i < 8 && i < len(b); i++ {
		v |= uint64(b[i]) << (8 * i)
	}
	return v
}
