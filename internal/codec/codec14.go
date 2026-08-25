package codec

import (
    "bytes"
    "encoding/base64"
    "encoding/binary"
    "encoding/hex"
    "fmt"
    "strconv"
    "strings"
)

const codec14Magic = "BS14"

func EncodeShard14(s ShardWire) ([]byte, error) {
    if s.ID == "" {
        return nil, fmt.Errorf("codec14: empty shard id")
    }
    var buf bytes.Buffer
    buf.WriteString(codec14Magic)
    buf.WriteByte(':')
    buf.WriteString(s.ID)
    buf.WriteByte(':')
    buf.WriteString(strconv.FormatUint(s.Bits, 10))
    buf.WriteByte(':')
    buf.WriteString(strconv.Itoa(int(s.Hashes)))
    buf.WriteByte(':')
    enc := base64.StdEncoding.EncodeToString(s.Data)
    buf.WriteString(enc)
    return buf.Bytes(), nil
}

func DecodeShard14(p []byte) (ShardWire, error) {
    if len(p) == 0 {
        return ShardWire{}, fmt.Errorf("codec14: empty payload")
    }
    parts := strings.SplitN(string(p), ":", 5)
    if len(parts) != 5 || parts[0] != codec14Magic {
        return ShardWire{}, fmt.Errorf("codec14: bad wire")
    }
    bits, err := strconv.ParseUint(parts[2], 10, 64)
    if err != nil {
        return ShardWire{}, fmt.Errorf("codec14: bad bits")
    }
    hashes, err := strconv.Atoi(parts[3])
    if err != nil || hashes <= 0 {
        return ShardWire{}, fmt.Errorf("codec14: bad hashes")
    }
    data, err := base64.StdEncoding.DecodeString(parts[4])
    if err != nil {
        return ShardWire{}, fmt.Errorf("codec14: bad data")
    }
    return ShardWire{ID: parts[1], Bits: bits, Hashes: uint8(hashes), Data: data}, nil
}

func PackSnapshot14(shards []ShardWire) ([]byte, error) {
    var buf bytes.Buffer
    if err := binary.Write(&buf, binary.LittleEndian, uint32(len(shards))); err != nil {
        return nil, err
    }
    for _, s := range shards {
        wire, err := EncodeShard14(s)
        if err != nil {
            return nil, err
        }
        if err := binary.Write(&buf, binary.LittleEndian, uint32(len(wire))); err != nil {
            return nil, err
        }
        buf.Write(wire)
    }
    return buf.Bytes(), nil
}

func UnpackSnapshot14(p []byte) ([]ShardWire, error) {
    if len(p) < 4 {
        return nil, fmt.Errorf("codec14: short snapshot")
    }
    r := bytes.NewReader(p)
    var count uint32
    if err := binary.Read(r, binary.LittleEndian, &count); err != nil {
        return nil, err
    }
    out := make([]ShardWire, 0, count)
    for i := uint32(0); i < count; i++ {
        var wlen uint32
        if err := binary.Read(r, binary.LittleEndian, &wlen); err != nil {
            return nil, err
        }
        wire := make([]byte, wlen)
        if _, err := r.Read(wire); err != nil {
            return nil, err
        }
        s, err := DecodeShard14(wire)
        if err != nil {
            return nil, err
        }
        out = append(out, s)
    }
    return out, nil
}

func HexDigest14(b []byte) string {
    return hex.EncodeToString(b)
}

func CloneBytes14(src []byte) []byte {
    if src == nil {
        return nil
    }
    out := make([]byte, len(src))
    copy(out, src)
    return out
}

func ValidateID14(id string) error {
    if id == "" || len(id) > 128 {
        return fmt.Errorf("codec14: bad id")
    }
    if strings.ContainsAny(id, "\n\r\x00") {
        return fmt.Errorf("codec14: illegal id")
    }
    return nil
}
