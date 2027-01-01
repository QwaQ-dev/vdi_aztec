package attestv2

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sort"
	"unicode/utf8"
)

// EncodeCanonicalCBOR encodes the VDI V2 deterministic-CBOR subset. Supported
// values: nil, bool, signed/unsigned integers, UTF-8 strings, byte strings,
// arrays, and string-keyed maps. Floats, tags, indefinite lengths, and other
// Go types are rejected rather than encoded ambiguously.
func EncodeCanonicalCBOR(v any) ([]byte, error) {
	var out bytes.Buffer
	if err := encodeCBOR(&out, v); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func encodeCBOR(out *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		out.WriteByte(0xf6)
	case bool:
		if x {
			out.WriteByte(0xf5)
		} else {
			out.WriteByte(0xf4)
		}
	case uint:
		writeCBORHead(out, 0, uint64(x))
	case uint8:
		writeCBORHead(out, 0, uint64(x))
	case uint16:
		writeCBORHead(out, 0, uint64(x))
	case uint32:
		writeCBORHead(out, 0, uint64(x))
	case uint64:
		writeCBORHead(out, 0, x)
	case int:
		return encodeSigned(out, int64(x))
	case int8:
		return encodeSigned(out, int64(x))
	case int16:
		return encodeSigned(out, int64(x))
	case int32:
		return encodeSigned(out, int64(x))
	case int64:
		return encodeSigned(out, x)
	case string:
		if !utf8.ValidString(x) {
			return errors.New("attestv2: invalid UTF-8 text string")
		}
		b := []byte(x)
		writeCBORHead(out, 3, uint64(len(b)))
		out.Write(b)
	case []byte:
		writeCBORHead(out, 2, uint64(len(x)))
		out.Write(x)
	case []any:
		writeCBORHead(out, 4, uint64(len(x)))
		for _, item := range x {
			if err := encodeCBOR(out, item); err != nil {
				return err
			}
		}
	case []string:
		writeCBORHead(out, 4, uint64(len(x)))
		for _, item := range x {
			if err := encodeCBOR(out, item); err != nil {
				return err
			}
		}
	case map[string]any:
		type entry struct {
			key   []byte
			value any
		}
		entries := make([]entry, 0, len(x))
		for k, value := range x {
			var key bytes.Buffer
			if err := encodeCBOR(&key, k); err != nil {
				return err
			}
			entries = append(entries, entry{key: key.Bytes(), value: value})
		}
		sort.Slice(entries, func(i, j int) bool {
			if len(entries[i].key) != len(entries[j].key) {
				return len(entries[i].key) < len(entries[j].key)
			}
			return bytes.Compare(entries[i].key, entries[j].key) < 0
		})
		writeCBORHead(out, 5, uint64(len(entries)))
		for _, e := range entries {
			out.Write(e.key)
			if err := encodeCBOR(out, e.value); err != nil {
				return err
			}
		}
	case float32, float64:
		return errors.New("attestv2: floating-point values are not allowed in deterministic VDI CBOR")
	default:
		return fmt.Errorf("attestv2: unsupported CBOR value type %T", v)
	}
	return nil
}

func encodeSigned(out *bytes.Buffer, v int64) error {
	if v >= 0 {
		writeCBORHead(out, 0, uint64(v))
		return nil
	}
	// -(v+1) avoids overflow for math.MinInt64.
	writeCBORHead(out, 1, uint64(-(v + 1)))
	return nil
}

func writeCBORHead(out *bytes.Buffer, major byte, n uint64) {
	prefix := major << 5
	switch {
	case n < 24:
		out.WriteByte(prefix | byte(n))
	case n <= math.MaxUint8:
		out.WriteByte(prefix | 24)
		out.WriteByte(byte(n))
	case n <= math.MaxUint16:
		out.WriteByte(prefix | 25)
		var b [2]byte
		binary.BigEndian.PutUint16(b[:], uint16(n))
		out.Write(b[:])
	case n <= math.MaxUint32:
		out.WriteByte(prefix | 26)
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], uint32(n))
		out.Write(b[:])
	default:
		out.WriteByte(prefix | 27)
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], n)
		out.Write(b[:])
	}
}

// DecodeCanonicalCBOR decodes the deterministic VDI CBOR subset and rejects
// non-canonical encodings by re-encoding the decoded value byte-for-byte.
func DecodeCanonicalCBOR(data []byte) (any, error) {
	if len(data) == 0 || len(data) > 1<<20 {
		return nil, errors.New("attestv2: CBOR input size outside allowed range")
	}
	d := cborDecoder{data: data}
	value, err := d.decodeAt(0)
	if err != nil {
		return nil, err
	}
	if d.off != len(data) {
		return nil, errors.New("attestv2: trailing bytes after CBOR value")
	}
	canonical, err := EncodeCanonicalCBOR(value)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(canonical, data) {
		return nil, errors.New("attestv2: non-canonical CBOR encoding")
	}
	return value, nil
}

type cborDecoder struct {
	data []byte
	off  int
}

func (d *cborDecoder) take(n int) ([]byte, error) {
	if n < 0 || n > len(d.data)-d.off {
		return nil, errors.New("attestv2: truncated CBOR value")
	}
	out := d.data[d.off : d.off+n]
	d.off += n
	return out, nil
}

func (d *cborDecoder) argument(ai byte) (uint64, error) {
	switch {
	case ai < 24:
		return uint64(ai), nil
	case ai == 24:
		b, err := d.take(1)
		if err != nil {
			return 0, err
		}
		return uint64(b[0]), nil
	case ai == 25:
		b, err := d.take(2)
		if err != nil {
			return 0, err
		}
		return uint64(binary.BigEndian.Uint16(b)), nil
	case ai == 26:
		b, err := d.take(4)
		if err != nil {
			return 0, err
		}
		return uint64(binary.BigEndian.Uint32(b)), nil
	case ai == 27:
		b, err := d.take(8)
		if err != nil {
			return 0, err
		}
		return binary.BigEndian.Uint64(b), nil
	default:
		return 0, errors.New("attestv2: indefinite or reserved CBOR length is not allowed")
	}
}

func (d *cborDecoder) decodeAt(depth int) (any, error) {
	if depth > 64 {
		return nil, errors.New("attestv2: CBOR nesting depth exceeds limit")
	}
	b, err := d.take(1)
	if err != nil {
		return nil, err
	}
	major, ai := b[0]>>5, b[0]&0x1f
	if major == 7 {
		switch ai {
		case 20:
			return false, nil
		case 21:
			return true, nil
		case 22:
			return nil, nil
		default:
			return nil, errors.New("attestv2: unsupported CBOR simple or floating-point value")
		}
	}
	arg, err := d.argument(ai)
	if err != nil {
		return nil, err
	}
	switch major {
	case 0:
		return arg, nil
	case 1:
		if arg > uint64(math.MaxInt64) {
			return nil, errors.New("attestv2: negative integer outside int64 range")
		}
		return -1 - int64(arg), nil
	case 2:
		if arg > uint64(len(d.data)-d.off) {
			return nil, errors.New("attestv2: byte string exceeds input")
		}
		v, err := d.take(int(arg))
		if err != nil {
			return nil, err
		}
		return append([]byte{}, v...), nil
	case 3:
		if arg > uint64(len(d.data)-d.off) {
			return nil, errors.New("attestv2: text string exceeds input")
		}
		v, err := d.take(int(arg))
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(v) {
			return nil, errors.New("attestv2: invalid UTF-8 text string")
		}
		return string(v), nil
	case 4:
		if arg > 1<<16 || arg > uint64(len(d.data)-d.off) {
			return nil, errors.New("attestv2: array length exceeds input")
		}
		out := make([]any, int(arg))
		for i := range out {
			out[i], err = d.decodeAt(depth + 1)
			if err != nil {
				return nil, err
			}
		}
		return out, nil
	case 5:
		if arg > 1<<16 || arg > uint64(len(d.data)-d.off) {
			return nil, errors.New("attestv2: map length exceeds input")
		}
		out := make(map[string]any, int(arg))
		for i := uint64(0); i < arg; i++ {
			keyValue, keyErr := d.decodeAt(depth + 1)
			if keyErr != nil {
				return nil, keyErr
			}
			key, ok := keyValue.(string)
			if !ok {
				return nil, errors.New("attestv2: map key must be text")
			}
			if _, exists := out[key]; exists {
				return nil, errors.New("attestv2: duplicate map key")
			}
			value, valueErr := d.decodeAt(depth + 1)
			if valueErr != nil {
				return nil, valueErr
			}
			out[key] = value
		}
		return out, nil
	default:
		return nil, errors.New("attestv2: CBOR tags and unsupported major types are not allowed")
	}
}
