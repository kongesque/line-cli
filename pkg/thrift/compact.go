// Package thrift implements the Apache Thrift compact protocol used by LINE's
// LEGY endpoints. It has no dependencies outside the standard library.
//
// Adapted from beeper/line PR #372 (pkg/thrift at d9e01e1, MIT, Copyright (c)
// 2024 Tulir Asokan). Changes: compact protocol only, collection booleans use
// the compact encoding (1 = true, 2 = false), and decoding bounds every length
// against the remaining input.
package thrift

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

type Type byte

const (
	TypeStop   Type = 0
	TypeBool   Type = 2
	TypeByte   Type = 3
	TypeDouble Type = 4
	TypeI16    Type = 6
	TypeI32    Type = 8
	TypeI64    Type = 10
	TypeString Type = 11
	TypeStruct Type = 12
	TypeMap    Type = 13
	TypeSet    Type = 14
	TypeList   Type = 15
)

const (
	MessageCall      byte = 1
	MessageReply     byte = 2
	MessageException byte = 3

	compactProtocolID byte = 0x82
	compactVersion    byte = 0x01

	maxNestingDepth = 64

	// maxValues bounds the values one decode may allocate, so a small
	// hostile reply (for example a list of empty structs) cannot expand into
	// gigabytes of maps. LINE replies line-cli reads stay far below it.
	maxValues = 1 << 20
	// maxPrealloc caps capacity reserved from an untrusted collection size.
	maxPrealloc = 1024
)

// ErrMalformed marks input that is not valid compact-protocol data.
var ErrMalformed = errors.New("thrift: malformed compact data")

// Field is one struct member to encode. A nil Value omits the field.
type Field struct {
	ID    int16
	Type  Type
	Value any
}

// List and Set encode collections; Items hold values of ElemType.
type List struct {
	ElemType Type
	Items    []any
}

type Set struct {
	ElemType Type
	Items    []any
}

type MapEntry struct {
	Key   any
	Value any
}

type Map struct {
	KeyType Type
	ValType Type
	Entries []MapEntry
}

// Struct is a decoded struct keyed by field ID. Values are bool, int8, int16,
// int32, int64, float64, []byte, Struct, []any (list or set) or []MapEntry.
type Struct map[int16]any

func (s Struct) Has(id int16) bool {
	_, ok := s[id]
	return ok
}

func (s Struct) Bytes(id int16) []byte { return AsBytes(s[id]) }
func (s Struct) Str(id int16) string   { return string(AsBytes(s[id])) }

func (s Struct) Bool(id int16) bool {
	b, _ := s[id].(bool)
	return b
}

func (s Struct) I32(id int16) int32 { return int32(AsI64(s[id])) }
func (s Struct) I64(id int16) int64 { return AsI64(s[id]) }

func (s Struct) Struct(id int16) Struct {
	st, _ := s[id].(Struct)
	return st
}

func (s Struct) List(id int16) []any {
	l, _ := s[id].([]any)
	return l
}

func (s Struct) StringList(id int16) []string {
	items := s.List(id)
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, string(AsBytes(item)))
	}
	return out
}

func (s Struct) StringMap(id int16) map[string]string {
	entries, _ := s[id].([]MapEntry)
	if entries == nil {
		return nil
	}
	out := make(map[string]string, len(entries))
	for _, e := range entries {
		out[string(AsBytes(e.Key))] = string(AsBytes(e.Value))
	}
	return out
}

func AsBytes(v any) []byte {
	switch x := v.(type) {
	case []byte:
		return x
	case string:
		return []byte(x)
	}
	return nil
}

func AsI64(v any) int64 {
	switch x := v.(type) {
	case int8:
		return int64(x)
	case int16:
		return int64(x)
	case int32:
		return int64(x)
	case int64:
		return x
	}
	return 0
}

// ApplicationException is a TApplicationException reply.
type ApplicationException struct {
	Message string
	Type    int32
}

func (e *ApplicationException) Error() string {
	return fmt.Sprintf("thrift application exception (type %d)", e.Type)
}

func compactType(t Type) (byte, error) {
	switch t {
	case TypeBool:
		return 1, nil
	case TypeByte:
		return 3, nil
	case TypeI16:
		return 4, nil
	case TypeI32:
		return 5, nil
	case TypeI64:
		return 6, nil
	case TypeDouble:
		return 7, nil
	case TypeString:
		return 8, nil
	case TypeList:
		return 9, nil
	case TypeSet:
		return 10, nil
	case TypeMap:
		return 11, nil
	case TypeStruct:
		return 12, nil
	}
	return 0, fmt.Errorf("thrift: unsupported type %d", t)
}

func typeFromCompact(ct byte) (Type, error) {
	switch ct {
	case 1, 2:
		return TypeBool, nil
	case 3:
		return TypeByte, nil
	case 4:
		return TypeI16, nil
	case 5:
		return TypeI32, nil
	case 6:
		return TypeI64, nil
	case 7:
		return TypeDouble, nil
	case 8:
		return TypeString, nil
	case 9:
		return TypeList, nil
	case 10:
		return TypeSet, nil
	case 11:
		return TypeMap, nil
	case 12:
		return TypeStruct, nil
	}
	return 0, fmt.Errorf("%w: unknown compact type %d", ErrMalformed, ct)
}

func zigzag32(n int32) uint64   { return uint64(uint32((n << 1) ^ (n >> 31))) }
func zigzag64(n int64) uint64   { return uint64((n << 1) ^ (n >> 63)) }
func unzigzag32(n uint32) int32 { return int32((n >> 1) ^ -(n & 1)) }
func unzigzag64(n uint64) int64 { return int64((n >> 1) ^ -(n & 1)) }

// --- writer ---

type writer struct{ buf bytes.Buffer }

// WriteMessage encodes a compact-protocol message with the given argument or
// result struct.
func WriteMessage(method string, msgType byte, seqID int32, fields []Field) ([]byte, error) {
	var w writer
	w.buf.WriteByte(compactProtocolID)
	w.buf.WriteByte(msgType<<5 | compactVersion)
	w.uvarint(uint64(uint32(seqID)))
	w.uvarint(uint64(len(method)))
	w.buf.WriteString(method)
	if err := w.writeStruct(fields, 0); err != nil {
		return nil, err
	}
	return w.buf.Bytes(), nil
}

// WriteCall encodes a call message.
func WriteCall(method string, fields []Field) ([]byte, error) {
	return WriteMessage(method, MessageCall, 0, fields)
}

// WriteStruct encodes a bare struct.
func WriteStruct(fields []Field) ([]byte, error) {
	var w writer
	if err := w.writeStruct(fields, 0); err != nil {
		return nil, err
	}
	return w.buf.Bytes(), nil
}

func (w *writer) uvarint(v uint64) {
	var tmp [binary.MaxVarintLen64]byte
	w.buf.Write(tmp[:binary.PutUvarint(tmp[:], v)])
}

func (w *writer) writeStruct(fields []Field, depth int) error {
	if depth > maxNestingDepth {
		return errors.New("thrift: max nesting depth exceeded")
	}
	var last int16
	for _, f := range fields {
		if f.Value == nil {
			continue
		}
		var ct byte
		if f.Type == TypeBool {
			b, ok := f.Value.(bool)
			if !ok {
				return fmt.Errorf("thrift: field %d expects bool, got %T", f.ID, f.Value)
			}
			ct = 2
			if b {
				ct = 1
			}
		} else {
			var err error
			if ct, err = compactType(f.Type); err != nil {
				return err
			}
		}
		if delta := int32(f.ID) - int32(last); delta > 0 && delta <= 15 {
			w.buf.WriteByte(byte(delta)<<4 | ct)
		} else {
			w.buf.WriteByte(ct)
			w.uvarint(zigzag32(int32(f.ID)))
		}
		last = f.ID
		if f.Type == TypeBool {
			continue
		}
		if err := w.writeValue(f.Type, f.Value, depth); err != nil {
			return fmt.Errorf("thrift: field %d: %w", f.ID, err)
		}
	}
	w.buf.WriteByte(0)
	return nil
}

func (w *writer) writeValue(t Type, v any, depth int) error {
	switch t {
	case TypeBool:
		b, ok := v.(bool)
		if !ok {
			return fmt.Errorf("expected bool, got %T", v)
		}
		if b {
			w.buf.WriteByte(1)
		} else {
			w.buf.WriteByte(2)
		}
	case TypeByte:
		n, ok := toInt64(v)
		if !ok || n < math.MinInt8 || n > math.MaxInt8 {
			return fmt.Errorf("expected byte, got %T", v)
		}
		w.buf.WriteByte(byte(int8(n)))
	case TypeI16, TypeI32:
		n, ok := toInt64(v)
		if !ok || n < math.MinInt32 || n > math.MaxInt32 || (t == TypeI16 && (n < math.MinInt16 || n > math.MaxInt16)) {
			return fmt.Errorf("integer %v out of range", v)
		}
		w.uvarint(zigzag32(int32(n)))
	case TypeI64:
		n, ok := toInt64(v)
		if !ok {
			return fmt.Errorf("expected integer, got %T", v)
		}
		w.uvarint(zigzag64(n))
	case TypeDouble:
		f, ok := v.(float64)
		if !ok {
			return fmt.Errorf("expected float64, got %T", v)
		}
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], math.Float64bits(f))
		w.buf.Write(b[:])
	case TypeString:
		switch x := v.(type) {
		case string:
			w.uvarint(uint64(len(x)))
			w.buf.WriteString(x)
		case []byte:
			w.uvarint(uint64(len(x)))
			w.buf.Write(x)
		default:
			return fmt.Errorf("expected string, got %T", v)
		}
	case TypeStruct:
		fields, ok := v.([]Field)
		if !ok {
			return fmt.Errorf("expected []Field, got %T", v)
		}
		return w.writeStruct(fields, depth+1)
	case TypeList:
		l, ok := v.(List)
		if !ok {
			return fmt.Errorf("expected List, got %T", v)
		}
		return w.writeCollection(l.ElemType, l.Items, depth)
	case TypeSet:
		s, ok := v.(Set)
		if !ok {
			return fmt.Errorf("expected Set, got %T", v)
		}
		return w.writeCollection(s.ElemType, s.Items, depth)
	case TypeMap:
		m, ok := v.(Map)
		if !ok {
			return fmt.Errorf("expected Map, got %T", v)
		}
		w.uvarint(uint64(len(m.Entries)))
		if len(m.Entries) == 0 {
			return nil
		}
		kt, err := compactType(m.KeyType)
		if err != nil {
			return err
		}
		vt, err := compactType(m.ValType)
		if err != nil {
			return err
		}
		w.buf.WriteByte(kt<<4 | vt)
		for _, e := range m.Entries {
			if err := w.writeValue(m.KeyType, e.Key, depth+1); err != nil {
				return err
			}
			if err := w.writeValue(m.ValType, e.Value, depth+1); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported type %d", t)
	}
	return nil
}

func (w *writer) writeCollection(elem Type, items []any, depth int) error {
	et, err := compactType(elem)
	if err != nil {
		return err
	}
	if len(items) < 15 {
		w.buf.WriteByte(byte(len(items))<<4 | et)
	} else {
		w.buf.WriteByte(0xf0 | et)
		w.uvarint(uint64(len(items)))
	}
	for _, it := range items {
		if err := w.writeValue(elem, it, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func toInt64(v any) (int64, bool) {
	switch x := v.(type) {
	case int:
		return int64(x), true
	case int8:
		return int64(x), true
	case int16:
		return int64(x), true
	case int32:
		return int64(x), true
	case int64:
		return x, true
	case uint8:
		return int64(x), true
	case uint16:
		return int64(x), true
	case uint32:
		return int64(x), true
	}
	return 0, false
}

// --- reader ---

type reader struct {
	data   []byte
	pos    int
	values int
}

// spend charges n decoded values against the budget.
func (r *reader) spend(n uint64) error {
	if n > maxValues || uint64(r.values)+n > maxValues {
		return fmt.Errorf("%w: too many values", ErrMalformed)
	}
	r.values += int(n)
	return nil
}

// minWireSize is the fewest bytes one encoded value of t can occupy.
func minWireSize(t Type) uint64 {
	switch t {
	case TypeDouble:
		return 8
	}
	return 1
}

// ReadMessage decodes a compact-protocol message. An exception message is
// returned as *ApplicationException.
func ReadMessage(data []byte) (method string, msgType byte, st Struct, err error) {
	r := &reader{data: data}
	pid, err := r.byte()
	if err != nil {
		return "", 0, nil, err
	}
	if pid != compactProtocolID {
		return "", 0, nil, fmt.Errorf("%w: protocol id 0x%02x", ErrMalformed, pid)
	}
	vt, err := r.byte()
	if err != nil {
		return "", 0, nil, err
	}
	if vt&0x1f != compactVersion {
		return "", 0, nil, fmt.Errorf("%w: version %d", ErrMalformed, vt&0x1f)
	}
	msgType = vt >> 5
	if _, err := r.uvarint(); err != nil {
		return "", 0, nil, err
	}
	name, err := r.bytes()
	if err != nil {
		return "", 0, nil, err
	}
	st, err = r.readStruct(0)
	if err != nil {
		return string(name), msgType, nil, err
	}
	if msgType == MessageException {
		return string(name), msgType, nil, &ApplicationException{Message: st.Str(1), Type: st.I32(2)}
	}
	return string(name), msgType, st, nil
}

// ReadStruct decodes a bare struct.
func ReadStruct(data []byte) (Struct, error) {
	r := &reader{data: data}
	return r.readStruct(0)
}

func (r *reader) byte() (byte, error) {
	if r.pos >= len(r.data) {
		return 0, fmt.Errorf("%w: unexpected end of input", ErrMalformed)
	}
	b := r.data[r.pos]
	r.pos++
	return b, nil
}

func (r *reader) uvarint() (uint64, error) {
	v, n := binary.Uvarint(r.data[r.pos:])
	if n <= 0 {
		return 0, fmt.Errorf("%w: invalid varint", ErrMalformed)
	}
	r.pos += n
	return v, nil
}

func (r *reader) remaining() uint64 { return uint64(len(r.data) - r.pos) }

func (r *reader) bytes() ([]byte, error) {
	n, err := r.uvarint()
	if err != nil {
		return nil, err
	}
	if n > r.remaining() {
		return nil, fmt.Errorf("%w: length %d exceeds input", ErrMalformed, n)
	}
	out := bytes.Clone(r.data[r.pos : r.pos+int(n)])
	if out == nil {
		out = []byte{}
	}
	r.pos += int(n)
	return out, nil
}

func (r *reader) readStruct(depth int) (Struct, error) {
	if depth > maxNestingDepth {
		return nil, fmt.Errorf("%w: nesting too deep", ErrMalformed)
	}
	if err := r.spend(1); err != nil {
		return nil, err
	}
	out := make(Struct)
	var last int16
	for {
		hdr, err := r.byte()
		if err != nil {
			return nil, err
		}
		if hdr == 0 {
			return out, nil
		}
		if err := r.spend(1); err != nil {
			return nil, err
		}
		ct := hdr & 0x0f
		var id int16
		if delta := int32(hdr >> 4); delta != 0 {
			next := int32(last) + delta
			if next > math.MaxInt16 {
				return nil, fmt.Errorf("%w: field id overflow", ErrMalformed)
			}
			id = int16(next)
		} else {
			zz, err := r.uvarint()
			if err != nil {
				return nil, err
			}
			if zz > math.MaxUint32 {
				return nil, fmt.Errorf("%w: field id overflow", ErrMalformed)
			}
			n := unzigzag32(uint32(zz))
			if n < math.MinInt16 || n > math.MaxInt16 {
				return nil, fmt.Errorf("%w: field id overflow", ErrMalformed)
			}
			id = int16(n)
		}
		last = id
		switch ct {
		case 1:
			out[id] = true
			continue
		case 2:
			out[id] = false
			continue
		}
		t, err := typeFromCompact(ct)
		if err != nil {
			return nil, err
		}
		v, err := r.readValue(t, depth+1)
		if err != nil {
			return nil, err
		}
		out[id] = v
	}
}

func (r *reader) readValue(t Type, depth int) (any, error) {
	if depth > maxNestingDepth {
		return nil, fmt.Errorf("%w: nesting too deep", ErrMalformed)
	}
	switch t {
	case TypeBool:
		b, err := r.byte()
		if err != nil {
			return nil, err
		}
		return b == 1, nil
	case TypeByte:
		b, err := r.byte()
		return int8(b), err
	case TypeI16, TypeI32:
		v, err := r.uvarint()
		if err != nil {
			return nil, err
		}
		if v > math.MaxUint32 {
			return nil, fmt.Errorf("%w: i32 overflow", ErrMalformed)
		}
		n := unzigzag32(uint32(v))
		if t == TypeI16 {
			if n < math.MinInt16 || n > math.MaxInt16 {
				return nil, fmt.Errorf("%w: i16 overflow", ErrMalformed)
			}
			return int16(n), nil
		}
		return n, nil
	case TypeI64:
		v, err := r.uvarint()
		if err != nil {
			return nil, err
		}
		return unzigzag64(v), nil
	case TypeDouble:
		if r.remaining() < 8 {
			return nil, fmt.Errorf("%w: short double", ErrMalformed)
		}
		bits := binary.LittleEndian.Uint64(r.data[r.pos:])
		r.pos += 8
		return math.Float64frombits(bits), nil
	case TypeString:
		return r.bytes()
	case TypeStruct:
		return r.readStruct(depth)
	case TypeList, TypeSet:
		hdr, err := r.byte()
		if err != nil {
			return nil, err
		}
		size := uint64(hdr >> 4)
		if size == 15 {
			if size, err = r.uvarint(); err != nil {
				return nil, err
			}
		}
		if size == 0 {
			return []any{}, nil
		}
		et, err := typeFromCompact(hdr & 0x0f)
		if err != nil {
			return nil, err
		}
		if size > r.remaining()/minWireSize(et) {
			return nil, fmt.Errorf("%w: collection size %d exceeds input", ErrMalformed, size)
		}
		if err := r.spend(size); err != nil {
			return nil, err
		}
		items := make([]any, 0, min(size, maxPrealloc))
		for range size {
			v, err := r.readValue(et, depth+1)
			if err != nil {
				return nil, err
			}
			items = append(items, v)
		}
		return items, nil
	case TypeMap:
		size, err := r.uvarint()
		if err != nil {
			return nil, err
		}
		if size == 0 {
			return []MapEntry{}, nil
		}
		kv, err := r.byte()
		if err != nil {
			return nil, err
		}
		kt, err := typeFromCompact(kv >> 4)
		if err != nil {
			return nil, err
		}
		vt, err := typeFromCompact(kv & 0x0f)
		if err != nil {
			return nil, err
		}
		if size > r.remaining()/(minWireSize(kt)+minWireSize(vt)) {
			return nil, fmt.Errorf("%w: map size %d exceeds input", ErrMalformed, size)
		}
		if err := r.spend(2 * size); err != nil {
			return nil, err
		}
		entries := make([]MapEntry, 0, min(size, maxPrealloc))
		for range size {
			k, err := r.readValue(kt, depth+1)
			if err != nil {
				return nil, err
			}
			v, err := r.readValue(vt, depth+1)
			if err != nil {
				return nil, err
			}
			entries = append(entries, MapEntry{Key: k, Value: v})
		}
		return entries, nil
	}
	return nil, fmt.Errorf("%w: unsupported type %d", ErrMalformed, t)
}
