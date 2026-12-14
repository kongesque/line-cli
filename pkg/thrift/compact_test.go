package thrift

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestWriteCallKnownBytes(t *testing.T) {
	got, err := WriteCall("getProfile", []Field{{ID: 1, Type: TypeI32, Value: int32(2)}})
	if err != nil {
		t.Fatal(err)
	}
	want, _ := hex.DecodeString("8221000a" + hex.EncodeToString([]byte("getProfile")) + "150400")
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestRoundTrip(t *testing.T) {
	fields := []Field{
		{ID: 1, Type: TypeString, Value: "mid"},
		{ID: 2, Type: TypeBool, Value: false},
		{ID: 3, Type: TypeBool, Value: true},
		{ID: 4, Type: TypeByte, Value: int8(-3)},
		{ID: 5, Type: TypeI16, Value: int16(-300)},
		{ID: 6, Type: TypeI32, Value: int32(math.MinInt32)},
		{ID: 7, Type: TypeI64, Value: int64(math.MaxInt64)},
		{ID: 8, Type: TypeDouble, Value: 35.5},
		{ID: 30, Type: TypeString, Value: []byte{0, 1, 2}},
		{ID: 31, Type: TypeList, Value: List{ElemType: TypeBool, Items: []any{true, false, true}}},
		{ID: 32, Type: TypeSet, Value: Set{ElemType: TypeString, Items: []any{"a", "b"}}},
		{ID: 33, Type: TypeMap, Value: Map{KeyType: TypeString, ValType: TypeString, Entries: []MapEntry{{Key: "k", Value: "v"}}}},
		{ID: 34, Type: TypeStruct, Value: []Field{{ID: 1, Type: TypeI64, Value: int64(-1)}}},
		{ID: 35, Type: TypeList, Value: List{ElemType: TypeI32, Items: make([]any, 0)}},
		{ID: 36, Type: TypeList, Value: List{ElemType: TypeI64, Items: []any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}}},
		{ID: 37, Type: TypeString, Value: nil},
	}
	body, err := WriteMessage("m", MessageReply, 7, fields)
	if err != nil {
		t.Fatal(err)
	}
	method, typ, st, err := ReadMessage(body)
	if err != nil || method != "m" || typ != MessageReply {
		t.Fatalf("method=%q type=%d err=%v", method, typ, err)
	}
	if st.Str(1) != "mid" || st.Bool(2) || !st.Bool(3) || st[4] != int8(-3) || st[5] != int16(-300) ||
		st.I32(6) != math.MinInt32 || st.I64(7) != math.MaxInt64 || st[8] != 35.5 || !bytes.Equal(st.Bytes(30), []byte{0, 1, 2}) {
		t.Fatalf("scalar mismatch: %#v", st)
	}
	if !reflect.DeepEqual(st.List(31), []any{true, false, true}) {
		t.Fatalf("bool list = %#v", st.List(31))
	}
	if !reflect.DeepEqual(st.StringList(32), []string{"a", "b"}) {
		t.Fatalf("set = %#v", st.List(32))
	}
	if !reflect.DeepEqual(st.StringMap(33), map[string]string{"k": "v"}) {
		t.Fatalf("map = %#v", st[33])
	}
	if st.Struct(34).I64(1) != -1 || len(st.List(35)) != 0 || len(st.List(36)) != 16 || st.Has(37) {
		t.Fatalf("nested mismatch: %#v", st)
	}
}

func TestReadMessageException(t *testing.T) {
	body, err := WriteMessage("x", MessageException, 0, []Field{{ID: 1, Type: TypeString, Value: "boom"}, {ID: 2, Type: TypeI32, Value: int32(6)}})
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, err = ReadMessage(body)
	var appErr *ApplicationException
	if !errors.As(err, &appErr) || appErr.Type != 6 || appErr.Message != "boom" {
		t.Fatalf("err = %v", err)
	}
}

func TestReadRejectsOversizedLengths(t *testing.T) {
	for name, data := range map[string][]byte{
		"string":   {0x18, 0xff, 0xff, 0x03},
		"list":     {0x19, 0xf8, 0xff, 0xff, 0xff, 0xff, 0x0f},
		"map":      {0x1b, 0xff, 0xff, 0x03, 0x88},
		"varint":   {0x15, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		"truncate": {0x15},
	} {
		if _, err := ReadStruct(data); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestWriteRejectsOutOfRange(t *testing.T) {
	if _, err := WriteStruct([]Field{{ID: 1, Type: TypeI32, Value: int64(math.MaxInt32) + 1}}); err == nil {
		t.Fatal("expected range error")
	}
	if _, err := WriteStruct([]Field{{ID: 1, Type: TypeString, Value: 3}}); err == nil {
		t.Fatal("expected type error")
	}
}

func FuzzReadMessage(f *testing.F) {
	seed, _ := WriteMessage("sync", MessageReply, 1, []Field{{ID: 0, Type: TypeStruct, Value: []Field{{ID: 1, Type: TypeList, Value: List{ElemType: TypeString, Items: []any{"a"}}}}}})
	f.Add(seed)
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _, _, _ = ReadMessage(data)
	})
}

func TestReadBoundsValueCount(t *testing.T) {
	// A list of 2M empty structs fits in ~2 MiB of input.
	const n = 2 << 20
	data := []byte{0x19, 0xfc}
	var tmp [10]byte
	data = append(data, tmp[:binary.PutUvarint(tmp[:], n)]...)
	data = append(data, make([]byte, n)...)
	data = append(data, 0)
	if _, err := ReadStruct(data); !errors.Is(err, ErrMalformed) {
		t.Fatalf("err = %v", err)
	}
	// Struct fields count too: 2M one-byte boolean fields.
	fields := []byte{0x01, 0xff, 0xff, 0x03} // bool field, id -32768
	for i := 0; i < 32; i++ {
		fields = append(fields, bytes.Repeat([]byte{0x11}, 65535)...)
		fields = append(fields, 0x01, 0xff, 0xff, 0x03)
	}
	if _, err := ReadStruct(append(fields, 0)); !errors.Is(err, ErrMalformed) {
		t.Fatalf("field count err = %v", err)
	}
	// Doubles need eight bytes each.
	if _, err := ReadStruct([]byte{0x19, 0xf7, 0x10, 1, 2, 3, 4, 5, 6, 7, 8}); !errors.Is(err, ErrMalformed) {
		t.Fatalf("double list err = %v", err)
	}
}
