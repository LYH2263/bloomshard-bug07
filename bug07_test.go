package bloomshard_test

import (
	"context"
	"testing"

	bs "github.com/LYH2263/go-bloomshard"
)

func TestBug07_ImportSnapshotRoundtrip(t *testing.T) {
	src := newFilter(t)
	mustInsert(t, src, "m1", "roundtrip-key")
	snap, err := src.ExportSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	dst, err := bs.New(bs.Options{MaxShards: 32, DefaultBits: 1024, DefaultHash: 4})
	if err != nil {
		t.Fatal(err)
	}
	defer dst.Close()
	if err := dst.ImportSnapshot(snap); err != nil {
		t.Fatal(err)
	}
	ok, err := dst.Contains(context.Background(), "m1", []byte("roundtrip-key"))
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("import lost membership")
	}
}
