package line

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/kongesque/line-cli/pkg/thrift"
)

//go:embed legy_schema.thrift
var legySchemaSource string

// errLEGYSchema marks a request or reply that does not fit the LEGY schema.
// Requests that fail here are never sent.
var errLEGYSchema = errors.New("LEGY schema mismatch")

type schemaKind int

const (
	kindBool schemaKind = iota
	kindByte
	kindI16
	kindI32
	kindI64
	kindDouble
	kindString
	kindBinary
	kindStruct
	kindList
	kindSet
	kindMap
	kindVoid
)

type schemaType struct {
	kind   schemaKind
	name   string // struct name
	st     *schemaStruct
	elem   *schemaType // list, set, map value
	key    *schemaType // map key
	source string
}

type schemaField struct {
	id   int16
	name string
	typ  *schemaType
}

type schemaStruct struct {
	name   string
	fields []schemaField
	byID   map[int16]*schemaField
	byName map[string]*schemaField
}

type schemaMethod struct {
	service string
	name    string
	args    *schemaStruct
	result  *schemaType
}

type legySchema struct {
	structs map[string]*schemaStruct
	methods map[string]*schemaMethod // "Service/method"
}

var (
	legySchemaOnce   sync.Once
	legySchemaParsed *legySchema
	legySchemaErr    error
)

func loadLEGYSchema() (*legySchema, error) {
	legySchemaOnce.Do(func() {
		legySchemaParsed, legySchemaErr = parseLEGYSchema(legySchemaSource)
	})
	return legySchemaParsed, legySchemaErr
}

// --- parser for the Thrift IDL subset in legy_schema.thrift ---

type idlParser struct {
	toks []string
	pos  int
}

func tokenizeIDL(src string) []string {
	var toks []string
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case unicode.IsSpace(rune(c)):
			i++
		case strings.IndexByte("{}()<>,;:", c) >= 0:
			toks = append(toks, string(c))
			i++
		default:
			j := i
			for j < len(src) && (unicode.IsLetter(rune(src[j])) || unicode.IsDigit(rune(src[j])) || src[j] == '_') {
				j++
			}
			if j == i {
				j = i + 1
			}
			toks = append(toks, src[i:j])
			i = j
		}
	}
	return toks
}

func (p *idlParser) next() (string, error) {
	if p.pos >= len(p.toks) {
		return "", errors.New("unexpected end of schema")
	}
	t := p.toks[p.pos]
	p.pos++
	return t, nil
}

func (p *idlParser) expect(want string) error {
	t, err := p.next()
	if err != nil {
		return err
	}
	if t != want {
		return fmt.Errorf("schema: expected %q, got %q", want, t)
	}
	return nil
}

func (p *idlParser) peek() string {
	if p.pos >= len(p.toks) {
		return ""
	}
	return p.toks[p.pos]
}

func (p *idlParser) parseType() (*schemaType, error) {
	name, err := p.next()
	if err != nil {
		return nil, err
	}
	t := &schemaType{source: name}
	switch name {
	case "bool":
		t.kind = kindBool
	case "byte":
		t.kind = kindByte
	case "i16":
		t.kind = kindI16
	case "i32":
		t.kind = kindI32
	case "i64":
		t.kind = kindI64
	case "double":
		t.kind = kindDouble
	case "string":
		t.kind = kindString
	case "binary":
		t.kind = kindBinary
	case "void":
		t.kind = kindVoid
	case "list", "set":
		t.kind = kindList
		if name == "set" {
			t.kind = kindSet
		}
		if err := p.expect("<"); err != nil {
			return nil, err
		}
		if t.elem, err = p.parseType(); err != nil {
			return nil, err
		}
		if err := p.expect(">"); err != nil {
			return nil, err
		}
	case "map":
		t.kind = kindMap
		if err := p.expect("<"); err != nil {
			return nil, err
		}
		if t.key, err = p.parseType(); err != nil {
			return nil, err
		}
		if err := p.expect(","); err != nil {
			return nil, err
		}
		if t.elem, err = p.parseType(); err != nil {
			return nil, err
		}
		if err := p.expect(">"); err != nil {
			return nil, err
		}
	default:
		t.kind = kindStruct
		t.name = name
	}
	return t, nil
}

// parseFields parses "id: type name" entries up to the closing token.
func (p *idlParser) parseFields(owner, closing, sep string) (*schemaStruct, error) {
	st := &schemaStruct{name: owner, byID: map[int16]*schemaField{}, byName: map[string]*schemaField{}}
	for p.peek() != closing {
		idTok, err := p.next()
		if err != nil {
			return nil, err
		}
		id, err := strconv.ParseInt(idTok, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("schema %s: bad field id %q", owner, idTok)
		}
		if err := p.expect(":"); err != nil {
			return nil, err
		}
		typ, err := p.parseType()
		if err != nil {
			return nil, err
		}
		name, err := p.next()
		if err != nil {
			return nil, err
		}
		if _, dup := st.byID[int16(id)]; dup {
			return nil, fmt.Errorf("schema %s: duplicate field id %d", owner, id)
		}
		if _, dup := st.byName[name]; dup {
			return nil, fmt.Errorf("schema %s: duplicate field %s", owner, name)
		}
		st.fields = append(st.fields, schemaField{id: int16(id), name: name, typ: typ})
		if p.peek() == sep {
			p.pos++
		}
	}
	p.pos++
	for i := range st.fields {
		st.byID[st.fields[i].id] = &st.fields[i]
		st.byName[st.fields[i].name] = &st.fields[i]
	}
	return st, nil
}

func parseLEGYSchema(src string) (*legySchema, error) {
	p := &idlParser{toks: tokenizeIDL(src)}
	s := &legySchema{structs: map[string]*schemaStruct{}, methods: map[string]*schemaMethod{}}
	for p.pos < len(p.toks) {
		kw, _ := p.next()
		name, err := p.next()
		if err != nil {
			return nil, err
		}
		if err := p.expect("{"); err != nil {
			return nil, err
		}
		switch kw {
		case "struct":
			st, err := p.parseFields(name, "}", ";")
			if err != nil {
				return nil, err
			}
			if _, dup := s.structs[name]; dup {
				return nil, fmt.Errorf("schema: duplicate struct %s", name)
			}
			s.structs[name] = st
		case "service":
			for p.peek() != "}" {
				result, err := p.parseType()
				if err != nil {
					return nil, err
				}
				method, err := p.next()
				if err != nil {
					return nil, err
				}
				if err := p.expect("("); err != nil {
					return nil, err
				}
				args, err := p.parseFields(method+"_args", ")", ",")
				if err != nil {
					return nil, err
				}
				if err := p.expect(";"); err != nil {
					return nil, err
				}
				s.methods[name+"/"+method] = &schemaMethod{service: name, name: method, args: args, result: result}
			}
			p.pos++
		default:
			return nil, fmt.Errorf("schema: unexpected %q", kw)
		}
	}
	var resolve func(*schemaType) error
	resolve = func(t *schemaType) error {
		if t == nil {
			return nil
		}
		if t.kind == kindStruct {
			st, ok := s.structs[t.name]
			if !ok {
				return fmt.Errorf("schema: unknown type %s", t.name)
			}
			t.st = st
		}
		if t.kind == kindMap && !isScalarKey(t.key.kind) {
			return fmt.Errorf("schema: unsupported map key %s", t.key.source)
		}
		if err := resolve(t.key); err != nil {
			return err
		}
		return resolve(t.elem)
	}
	for _, st := range s.structs {
		for _, f := range st.fields {
			if err := resolve(f.typ); err != nil {
				return nil, err
			}
		}
	}
	for _, m := range s.methods {
		if err := resolve(m.result); err != nil {
			return nil, err
		}
		for _, f := range m.args.fields {
			if err := resolve(f.typ); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

func isScalarKey(k schemaKind) bool {
	switch k {
	case kindString, kindByte, kindI16, kindI32, kindI64:
		return true
	}
	return false
}

func wireType(t *schemaType) thrift.Type {
	switch t.kind {
	case kindBool:
		return thrift.TypeBool
	case kindByte:
		return thrift.TypeByte
	case kindI16:
		return thrift.TypeI16
	case kindI32:
		return thrift.TypeI32
	case kindI64:
		return thrift.TypeI64
	case kindDouble:
		return thrift.TypeDouble
	case kindString, kindBinary:
		return thrift.TypeString
	case kindStruct:
		return thrift.TypeStruct
	case kindList:
		return thrift.TypeList
	case kindSet:
		return thrift.TypeSet
	case kindMap:
		return thrift.TypeMap
	}
	return thrift.TypeStop
}

// --- JSON arguments to Thrift ---

// encodeLEGYArgs converts gateway-style positional JSON arguments into the
// method's argument fields.
func encodeLEGYArgs(m *schemaMethod, args []any) ([]thrift.Field, error) {
	if len(args) > len(m.args.fields) {
		return nil, fmt.Errorf("%w: %s takes %d arguments, got %d", errLEGYSchema, m.name, len(m.args.fields), len(args))
	}
	raw, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var values []any
	if err := dec.Decode(&values); err != nil {
		return nil, err
	}
	fields := make([]thrift.Field, 0, len(values))
	for i, v := range values {
		f := m.args.fields[i]
		if v == nil {
			continue
		}
		wv, err := toThrift(f.typ, v, m.name+"."+f.name, 0)
		if err != nil {
			return nil, err
		}
		fields = append(fields, thrift.Field{ID: f.id, Type: wireType(f.typ), Value: wv})
	}
	return fields, nil
}

func toThrift(t *schemaType, v any, path string, depth int) (any, error) {
	if depth > 32 {
		return nil, fmt.Errorf("%w: %s nests too deeply", errLEGYSchema, path)
	}
	bad := func() (any, error) {
		return nil, fmt.Errorf("%w: %s cannot be %T", errLEGYSchema, path, v)
	}
	switch t.kind {
	case kindBool:
		b, ok := v.(bool)
		if !ok {
			return bad()
		}
		return b, nil
	case kindByte, kindI16, kindI32, kindI64:
		n, err := jsonInt(v)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", errLEGYSchema, path, err)
		}
		lo, hi := int64(math.MinInt64), int64(math.MaxInt64)
		switch t.kind {
		case kindByte:
			lo, hi = math.MinInt8, math.MaxInt8
		case kindI16:
			lo, hi = math.MinInt16, math.MaxInt16
		case kindI32:
			lo, hi = math.MinInt32, math.MaxInt32
		}
		if n < lo || n > hi {
			return nil, fmt.Errorf("%w: %s out of range", errLEGYSchema, path)
		}
		return n, nil
	case kindDouble:
		num, ok := v.(json.Number)
		if !ok {
			return bad()
		}
		f, err := num.Float64()
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", errLEGYSchema, path, err)
		}
		return f, nil
	case kindString:
		s, ok := v.(string)
		if !ok {
			return bad()
		}
		return s, nil
	case kindBinary:
		s, ok := v.(string)
		if !ok {
			return bad()
		}
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, fmt.Errorf("%w: %s is not base64", errLEGYSchema, path)
		}
		return b, nil
	case kindStruct:
		obj, ok := v.(map[string]any)
		if !ok {
			return bad()
		}
		names := make([]string, 0, len(obj))
		for name := range obj {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if _, known := t.st.byName[name]; !known && obj[name] != nil {
				return nil, fmt.Errorf("%w: %s has no field %s", errLEGYSchema, path, name)
			}
		}
		fields := make([]thrift.Field, 0, len(obj))
		for _, f := range t.st.fields {
			fv, ok := obj[f.name]
			if !ok || fv == nil {
				continue
			}
			wv, err := toThrift(f.typ, fv, path+"."+f.name, depth+1)
			if err != nil {
				return nil, err
			}
			fields = append(fields, thrift.Field{ID: f.id, Type: wireType(f.typ), Value: wv})
		}
		return fields, nil
	case kindList, kindSet:
		arr, ok := v.([]any)
		if !ok {
			return bad()
		}
		items := make([]any, 0, len(arr))
		for i, item := range arr {
			wv, err := toThrift(t.elem, item, path+"["+strconv.Itoa(i)+"]", depth+1)
			if err != nil {
				return nil, err
			}
			items = append(items, wv)
		}
		if t.kind == kindSet {
			return thrift.Set{ElemType: wireType(t.elem), Items: items}, nil
		}
		return thrift.List{ElemType: wireType(t.elem), Items: items}, nil
	case kindMap:
		obj, ok := v.(map[string]any)
		if !ok {
			return bad()
		}
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		entries := make([]thrift.MapEntry, 0, len(obj))
		for _, k := range keys {
			kv, err := toThrift(t.key, mapKeyJSON(t.key, k), path+"{key}", depth+1)
			if err != nil {
				return nil, err
			}
			vv, err := toThrift(t.elem, obj[k], path+"{"+k+"}", depth+1)
			if err != nil {
				return nil, err
			}
			entries = append(entries, thrift.MapEntry{Key: kv, Value: vv})
		}
		return thrift.Map{KeyType: wireType(t.key), ValType: wireType(t.elem), Entries: entries}, nil
	}
	return nil, fmt.Errorf("%w: %s has unsupported type %s", errLEGYSchema, path, t.source)
}

func mapKeyJSON(t *schemaType, k string) any {
	if t.kind == kindString {
		return k
	}
	return json.Number(k)
}

// jsonInt accepts JSON numbers and decimal strings, as the gateway did for
// i64 values such as message IDs.
func jsonInt(v any) (int64, error) {
	switch x := v.(type) {
	case json.Number:
		return strconv.ParseInt(string(x), 10, 64)
	case string:
		return strconv.ParseInt(x, 10, 64)
	}
	return 0, fmt.Errorf("expected integer, got %T", v)
}

// --- Thrift reply to JSON ---

// fromThrift converts a decoded value into gateway-style JSON: i64 values as
// decimal strings, binary as base64, and unknown struct fields dropped.
func fromThrift(t *schemaType, v any, path string) (any, error) {
	bad := func() (any, error) {
		return nil, fmt.Errorf("%w: reply %s has %T", errLEGYSchema, path, v)
	}
	switch t.kind {
	case kindBool:
		b, ok := v.(bool)
		if !ok {
			return bad()
		}
		return b, nil
	case kindByte, kindI16, kindI32:
		switch v.(type) {
		case int8, int16, int32:
			return thrift.AsI64(v), nil
		}
		return bad()
	case kindI64:
		n, ok := v.(int64)
		if !ok {
			return bad()
		}
		return strconv.FormatInt(n, 10), nil
	case kindDouble:
		f, ok := v.(float64)
		if !ok {
			return bad()
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, nil
		}
		return f, nil
	case kindString:
		b, ok := v.([]byte)
		if !ok {
			return bad()
		}
		return string(b), nil
	case kindBinary:
		b, ok := v.([]byte)
		if !ok {
			return bad()
		}
		return base64.StdEncoding.EncodeToString(b), nil
	case kindStruct:
		st, ok := v.(thrift.Struct)
		if !ok {
			return bad()
		}
		out := make(map[string]any, min(len(st), len(t.st.fields)))
		for id, fv := range st {
			f, known := t.st.byID[id]
			if !known {
				continue
			}
			jv, err := fromThrift(f.typ, fv, path+"."+f.name)
			if err != nil {
				return nil, err
			}
			out[f.name] = jv
		}
		return out, nil
	case kindList, kindSet:
		items, ok := v.([]any)
		if !ok {
			return bad()
		}
		out := make([]any, 0, len(items))
		for i, item := range items {
			jv, err := fromThrift(t.elem, item, path+"["+strconv.Itoa(i)+"]")
			if err != nil {
				return nil, err
			}
			out = append(out, jv)
		}
		return out, nil
	case kindMap:
		entries, ok := v.([]thrift.MapEntry)
		if !ok {
			return bad()
		}
		out := make(map[string]any, len(entries))
		for _, e := range entries {
			var key string
			switch k := e.Key.(type) {
			case []byte:
				if t.key.kind != kindString {
					return bad()
				}
				key = string(k)
			case int8, int16, int32, int64:
				if t.key.kind == kindString {
					return bad()
				}
				key = strconv.FormatInt(thrift.AsI64(k), 10)
			default:
				return bad()
			}
			jv, err := fromThrift(t.elem, e.Value, path+"{"+key+"}")
			if err != nil {
				return nil, err
			}
			out[key] = jv
		}
		return out, nil
	}
	return bad()
}

// DecodeLEGYRequest decodes a LEGY call posted to path into its method name
// and gateway-style positional JSON arguments: IDL field names, i64 values as
// decimal strings, and binary as base64. Absent arguments are null. Opt-in
// live tests use it to inspect sealed envelopes the same way on both
// transports; ordinary requests never call it.
func DecodeLEGYRequest(path string, body []byte) (string, []json.RawMessage, error) {
	schema, err := loadLEGYSchema()
	if err != nil {
		return "", nil, err
	}
	method, msgType, args, err := thrift.ReadMessage(body)
	if err != nil {
		return "", nil, err
	}
	if msgType != thrift.MessageCall {
		return "", nil, fmt.Errorf("%w: message type %d is not a call", errLEGYSchema, msgType)
	}
	var m *schemaMethod
	for service, svc := range legyServices {
		key := service + "/" + method
		route, routed := legyRoutes[key]
		if routed && route.path == path || !routed && svc.path == path {
			if m = schema.methods[key]; m != nil {
				break
			}
		}
	}
	if m == nil {
		return "", nil, fmt.Errorf("%w: %s on %s is not in the schema", errLEGYSchema, method, path)
	}
	decoded, err := fromThrift(&schemaType{kind: kindStruct, st: m.args}, args, method)
	if err != nil {
		return "", nil, err
	}
	values := decoded.(map[string]any)
	out := make([]json.RawMessage, len(m.args.fields))
	for i, f := range m.args.fields {
		if out[i], err = json.Marshal(values[f.name]); err != nil {
			return "", nil, err
		}
	}
	return method, out, nil
}
