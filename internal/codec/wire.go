package codec

type ShardWire struct {
    ID     string
    Bits   uint64
    Hashes uint8
    Data   []byte
}
