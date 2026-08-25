package shard

import (
	"time"

	"github.com/LYH2263/go-bloomshard/internal/bitmap"
	"github.com/LYH2263/go-bloomshard/internal/hash"
)

type Shard struct {
	ID      string
	filter  *bitmap.Filter
	hasher  *hash.Hasher
	created time.Time
}

func New(id string, bits uint64, k uint8) *Shard {
	return &Shard{
		ID:      id,
		filter:  bitmap.New(bits, k),
		hasher:  hash.New(bits, k),
		created: time.Now(),
	}
}

func FromWire(id string, bits uint64, k uint8, words []uint64, inserted uint64) *Shard {
	s := &Shard{
		ID:      id,
		filter:  bitmap.FromWords(bits, k, words),
		hasher:  hash.New(bits, k),
		created: time.Now(),
	}
	// inserted tracked at filter level via Insert
	return s
}

func (s *Shard) Insert(key []byte) {
	pos := s.hasher.Positions(key)
	s.filter.InsertPositions(pos)
}

func (s *Shard) Contains(key []byte) bool {
	return s.filter.ContainsPositions(s.hasher.Positions(key))
}

func (s *Shard) Meta() Meta {
	return Meta{
		ID:        s.ID,
		BitCount:  s.filter.BitCount(),
		HashCount: s.filter.HashCount(),
		Inserted:  s.filter.InsertCount(),
		Created:   s.created,
	}
}

func (s *Shard) Words() []uint64 { return s.filter.Words() }

func (s *Shard) Filter() *bitmap.Filter { return s.filter }

func (s *Shard) MergeFrom(other *Shard) error {
	return s.filter.OrInPlace(other.filter)
}

type Meta struct {
	ID        string
	BitCount  uint64
	HashCount uint8
	Inserted  uint64
	Created   time.Time
}
