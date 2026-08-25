package bloomshard_test

import (
	"context"
	"testing"

	bs "github.com/LYH2263/go-bloomshard"
)

func newFilter(t *testing.T) *bs.Filter {
	t.Helper()
	f, err := bs.New(bs.Options{MaxShards: 32, DefaultBits: 1024, DefaultHash: 4})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func mustInsert(t *testing.T, f *bs.Filter, shard, key string) {
	t.Helper()
	if err := f.Insert(context.Background(), shard, []byte(key)); err != nil {
		t.Fatalf("insert: %v", err)
	}
}

func emptyShardData(wordCount int) []byte {
	out := make([]byte, 8+8*wordCount)
	for i := 0; i < 8; i++ {
		out[i] = byte(wordCount >> (8 * i))
	}
	return out
}
