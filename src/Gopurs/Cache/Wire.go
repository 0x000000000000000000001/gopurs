// Handwritten FFI for Gopurs.Cache.Wire; keep in sync with the .purs foreign imports.
package Gopurs_Cache_Wire

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	wireKindInvalid uint8 = 0
	wireKindUnit    uint8 = 1
	wireKindBool    uint8 = 2
	wireKindInt     uint8 = 3
	wireKindNumber  uint8 = 4
	wireKindString  uint8 = 5
	wireKindArray   uint8 = 6
	wireKindCtor    uint8 = 7
	wireKindRecord  uint8 = 8
)

const wireGw2Alpha = "!#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[]^_`abcdefghijklmnopqrstuvwxyz{|}~"

var wireGw2Decode = func() [128]int8 {
	var t [128]int8
	for i := range t {
		t[i] = -1
	}
	for i := 0; i < len(wireGw2Alpha); i++ {
		t[wireGw2Alpha[i]] = int8(i)
	}
	return t
}()

func Hash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func Hex(text string) bool {
	for i := 0; i < len(text); i++ {
		c := text[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func CompareStrings(a, b string) int64 {
	// UTF-8 and UTF-16 have the same order until a supplementary scalar occurs.
	wide := func(s string) bool {
		for i := 0; i < len(s); i++ {
			if s[i] >= 0xf0 {
				return true
			}
		}
		return false
	}
	if wide(a) || wide(b) {
		a, b = StringUnits(a), StringUnits(b)
	}
	return int64(strings.Compare(a, b))
}

func StringUnits(text string) string {
	const digits = "0123456789abcdef"
	var b strings.Builder
	b.Grow(len(text) * 4)
	unit := func(v uint16) {
		b.WriteByte(digits[v>>12])
		b.WriteByte(digits[v>>8&15])
		b.WriteByte(digits[v>>4&15])
		b.WriteByte(digits[v&15])
	}
	for len(text) > 0 {
		r, n := utf8.DecodeRuneInString(text)
		if len(text) >= 3 && text[0] == 0xed && text[1] >= 0xa0 && text[1] <= 0xbf && text[2]&0xc0 == 0x80 {
			r, n = rune(text[0]&15)<<12|rune(text[1]&63)<<6|rune(text[2]&63), 3
		}
		if r > 0xffff {
			hi, lo := utf16.EncodeRune(r)
			unit(uint16(hi))
			unit(uint16(lo))
		} else {
			unit(uint16(r))
		}
		text = text[n:]
	}
	return b.String()
}

func UnitsString(text string) string {
	var b strings.Builder
	b.Grow(len(text) / 4)
	for i := 0; i < len(text); i += 4 {
		v, _ := strconv.ParseUint(text[i:i+4], 16, 16)
		if v >= 0xd800 && v <= 0xdbff && i+8 <= len(text) {
			lo, _ := strconv.ParseUint(text[i+4:i+8], 16, 16)
			if lo >= 0xdc00 && lo <= 0xdfff {
				b.WriteRune(utf16.DecodeRune(rune(v), rune(lo)))
				i += 4
				continue
			}
		}
		if v >= 0xd800 && v <= 0xdfff {
			b.WriteByte(0xed)
			b.WriteByte(0x80 | byte(v>>6&63))
			b.WriteByte(0x80 | byte(v&63))
		} else {
			b.WriteRune(rune(v))
		}
	}
	return b.String()
}

func NumberBits(value float64) string {
	text := strconv.FormatUint(math.Float64bits(value), 16)
	if len(text) < 16 {
		return strings.Repeat("0", 16-len(text)) + text
	}
	return text
}

func BitsNumber(text string) float64 {
	bits, _ := strconv.ParseUint(text, 16, 64)
	return math.Float64frombits(bits)
}

func isPrintableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

func appendUVarint(dst []byte, v uint32) []byte {
	for v >= 46 {
		dst = append(dst, wireGw2Alpha[46+v%46])
		v /= 46
	}
	return append(dst, wireGw2Alpha[v])
}

func appendHex16(dst []byte, v uint64) []byte {
	const digits = "0123456789abcdef"
	var tmp [16]byte
	for i := 15; i >= 0; i-- {
		tmp[i] = digits[v&15]
		v >>= 4
	}
	return append(dst, tmp[:]...)
}

type wireNode struct {
	kind  uint8
	boolV bool
	intV  int64
	numV  uint64
	start int32
	count int32
}

type wireKey3 struct{ a, b, c int32 }
type wireKey4 struct{ a, b, c, d int32 }

type wireEncoder struct {
	strings   []string
	strIndex  map[string]int32
	strNodes  []int32
	nodes     []wireNode
	refs      []int32
	types     []int32
	typeIndex map[int32]int32

	unitIdx    int32
	falseIdx   int32
	trueIdx    int32
	intIndex   map[int64]int32
	numIndex   map[uint64]int32
	ctor0Index map[int32]int32
	ctor1Index map[uint64]int32
	ctor2Index map[wireKey3]int32
	ctor3Index map[wireKey4]int32
	varIndex   map[string]int32
	keyBuf     []byte
}

func EncCreate() *wireEncoder {
	return &wireEncoder{
		strIndex:   make(map[string]int32, 64),
		typeIndex:  make(map[int32]int32, 32),
		unitIdx:    -1,
		falseIdx:   -1,
		trueIdx:    -1,
		intIndex:   make(map[int64]int32, 32),
		numIndex:   make(map[uint64]int32, 8),
		ctor0Index: make(map[int32]int32, 32),
		ctor1Index: make(map[uint64]int32, 64),
		ctor2Index: make(map[wireKey3]int32, 64),
		ctor3Index: make(map[wireKey4]int32, 32),
		varIndex:   make(map[string]int32, 64),
	}
}

func (e *wireEncoder) internStr(s string) int32 {
	if idx, ok := e.strIndex[s]; ok {
		return idx
	}
	idx := int32(len(e.strings))
	e.strings = append(e.strings, s)
	e.strNodes = append(e.strNodes, -1)
	e.strIndex[s] = idx
	return idx
}

func EncUnit(e *wireEncoder, _ any) int64 {
	if e.unitIdx >= 0 {
		return int64(e.unitIdx)
	}
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindUnit})
	e.unitIdx = idx
	return int64(idx)
}

func EncBool(e *wireEncoder, v bool, _ any) int64 {
	if v {
		if e.trueIdx >= 0 {
			return int64(e.trueIdx)
		}
		idx := int32(len(e.nodes))
		e.nodes = append(e.nodes, wireNode{kind: wireKindBool, boolV: true})
		e.trueIdx = idx
		return int64(idx)
	}
	if e.falseIdx >= 0 {
		return int64(e.falseIdx)
	}
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindBool, boolV: false})
	e.falseIdx = idx
	return int64(idx)
}

func EncInt(e *wireEncoder, v int64, _ any) int64 {
	if idx, ok := e.intIndex[v]; ok {
		return int64(idx)
	}
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindInt, intV: v})
	e.intIndex[v] = idx
	return int64(idx)
}

func EncNumber(e *wireEncoder, v float64, _ any) int64 {
	bits := math.Float64bits(v)
	if idx, ok := e.numIndex[bits]; ok {
		return int64(idx)
	}
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindNumber, numV: bits})
	e.numIndex[bits] = idx
	return int64(idx)
}

func EncString(e *wireEncoder, s string, _ any) int64 {
	sIdx := e.internStr(s)
	if nodeIdx := e.strNodes[sIdx]; nodeIdx >= 0 {
		return int64(nodeIdx)
	}
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindString, intV: int64(sIdx)})
	e.strNodes[sIdx] = idx
	return int64(idx)
}

func EncArray(e *wireEncoder, elems []int64, _ any) int64 {
	e.keyBuf = e.keyBuf[:0]
	e.keyBuf = append(e.keyBuf, wireKindArray)
	var b4 [4]byte
	binary.LittleEndian.PutUint32(b4[:], uint32(len(elems)))
	e.keyBuf = append(e.keyBuf, b4[:]...)
	for _, id := range elems {
		binary.LittleEndian.PutUint32(b4[:], uint32(id))
		e.keyBuf = append(e.keyBuf, b4[:]...)
	}
	if idx, ok := e.varIndex[string(e.keyBuf)]; ok {
		return int64(idx)
	}
	start := int32(len(e.refs))
	for _, id := range elems {
		e.refs = append(e.refs, int32(id))
	}
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindArray, start: start, count: int32(len(elems))})
	e.varIndex[string(e.keyBuf)] = idx
	return int64(idx)
}

func EncCtor0(e *wireEncoder, tag string, _ any) int64 {
	tIdx := e.internStr(tag)
	if idx, ok := e.ctor0Index[tIdx]; ok {
		return int64(idx)
	}
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindCtor, intV: int64(tIdx), start: 0, count: 0})
	e.ctor0Index[tIdx] = idx
	return int64(idx)
}

func EncCtor1(e *wireEncoder, tag string, a int64, _ any) int64 {
	tIdx := e.internStr(tag)
	k := uint64(uint32(tIdx))<<32 | uint64(uint32(a))
	if idx, ok := e.ctor1Index[k]; ok {
		return int64(idx)
	}
	start := int32(len(e.refs))
	e.refs = append(e.refs, int32(a))
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindCtor, intV: int64(tIdx), start: start, count: 1})
	e.ctor1Index[k] = idx
	return int64(idx)
}

func EncCtor2(e *wireEncoder, tag string, a, b int64, _ any) int64 {
	tIdx := e.internStr(tag)
	k := wireKey3{tIdx, int32(a), int32(b)}
	if idx, ok := e.ctor2Index[k]; ok {
		return int64(idx)
	}
	start := int32(len(e.refs))
	e.refs = append(e.refs, int32(a), int32(b))
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindCtor, intV: int64(tIdx), start: start, count: 2})
	e.ctor2Index[k] = idx
	return int64(idx)
}

func EncCtor3(e *wireEncoder, tag string, a, b, c int64, _ any) int64 {
	tIdx := e.internStr(tag)
	k := wireKey4{tIdx, int32(a), int32(b), int32(c)}
	if idx, ok := e.ctor3Index[k]; ok {
		return int64(idx)
	}
	start := int32(len(e.refs))
	e.refs = append(e.refs, int32(a), int32(b), int32(c))
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindCtor, intV: int64(tIdx), start: start, count: 3})
	e.ctor3Index[k] = idx
	return int64(idx)
}

func EncCtor4(e *wireEncoder, tag string, a, b, c, d int64, _ any) int64 {
	return e.internCtorVar(tag, []int32{int32(a), int32(b), int32(c), int32(d)})
}

func EncCtor5(e *wireEncoder, tag string, a, b, c, d, f int64, _ any) int64 {
	return e.internCtorVar(tag, []int32{int32(a), int32(b), int32(c), int32(d), int32(f)})
}

func EncCtorN(e *wireEncoder, tag string, args []int64, _ any) int64 {
	switch len(args) {
	case 0:
		return EncCtor0(e, tag, nil)
	case 1:
		return EncCtor1(e, tag, args[0], nil)
	case 2:
		return EncCtor2(e, tag, args[0], args[1], nil)
	case 3:
		return EncCtor3(e, tag, args[0], args[1], args[2], nil)
	}
	tmp := make([]int32, len(args))
	for i, v := range args {
		tmp[i] = int32(v)
	}
	return e.internCtorVar(tag, tmp)
}

func (e *wireEncoder) internCtorVar(tag string, args []int32) int64 {
	tIdx := e.internStr(tag)
	e.keyBuf = e.keyBuf[:0]
	e.keyBuf = append(e.keyBuf, wireKindCtor)
	var b4 [4]byte
	binary.LittleEndian.PutUint32(b4[:], uint32(tIdx))
	e.keyBuf = append(e.keyBuf, b4[:]...)
	binary.LittleEndian.PutUint32(b4[:], uint32(len(args)))
	e.keyBuf = append(e.keyBuf, b4[:]...)
	for _, id := range args {
		binary.LittleEndian.PutUint32(b4[:], uint32(id))
		e.keyBuf = append(e.keyBuf, b4[:]...)
	}
	if idx, ok := e.varIndex[string(e.keyBuf)]; ok {
		return int64(idx)
	}
	start := int32(len(e.refs))
	e.refs = append(e.refs, args...)
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindCtor, intV: int64(tIdx), start: start, count: int32(len(args))})
	e.varIndex[string(e.keyBuf)] = idx
	return int64(idx)
}

func EncRecord(e *wireEncoder, fields []string, vals []int64, _ any) int64 {
	e.keyBuf = e.keyBuf[:0]
	e.keyBuf = append(e.keyBuf, wireKindRecord)
	var b4 [4]byte
	binary.LittleEndian.PutUint32(b4[:], uint32(len(fields)))
	e.keyBuf = append(e.keyBuf, b4[:]...)
	start := int32(len(e.refs))
	for i, f := range fields {
		fIdx := e.internStr(f)
		vIdx := int32(vals[i])
		binary.LittleEndian.PutUint32(b4[:], uint32(fIdx))
		e.keyBuf = append(e.keyBuf, b4[:]...)
		binary.LittleEndian.PutUint32(b4[:], uint32(vIdx))
		e.keyBuf = append(e.keyBuf, b4[:]...)
		e.refs = append(e.refs, fIdx, vIdx)
	}
	if idx, ok := e.varIndex[string(e.keyBuf)]; ok {
		e.refs = e.refs[:start]
		return int64(idx)
	}
	idx := int32(len(e.nodes))
	e.nodes = append(e.nodes, wireNode{kind: wireKindRecord, start: start, count: int32(len(fields))})
	e.varIndex[string(e.keyBuf)] = idx
	return int64(idx)
}

func EncRecord2(e *wireEncoder, k0 string, v0 int64, k1 string, v1 int64, _ any) int64 {
	fields := [2]string{k0, k1}
	vals := [2]int64{v0, v1}
	return EncRecord(e, fields[:], vals[:], nil)
}

func EncRecord3(e *wireEncoder, k0 string, v0 int64, k1 string, v1 int64, k2 string, v2 int64, _ any) int64 {
	fields := [3]string{k0, k1, k2}
	vals := [3]int64{v0, v1, v2}
	return EncRecord(e, fields[:], vals[:], nil)
}

func EncRecord4(e *wireEncoder, k0 string, v0 int64, k1 string, v1 int64, k2 string, v2 int64, k3 string, v3 int64, _ any) int64 {
	fields := [4]string{k0, k1, k2, k3}
	vals := [4]int64{v0, v1, v2, v3}
	return EncRecord(e, fields[:], vals[:], nil)
}

func EncType(e *wireEncoder, nodeId int64, _ any) int64 {
	nid := int32(nodeId)
	if idx, ok := e.typeIndex[nid]; ok {
		return int64(idx)
	}
	idx := int32(len(e.types))
	e.types = append(e.types, nid)
	e.typeIndex[nid] = idx
	return int64(idx)
}

func (e *wireEncoder) buildV2Bytes(root int64) []byte {
	est := 16 + len(e.strings)*12 + len(e.nodes)*6 + len(e.refs)*2 + len(e.types)*2
	out := make([]byte, 0, est)
	out = append(out, 'G', 'W', '2', '\n')
	out = appendUVarint(out, uint32(len(e.strings)))
	for _, s := range e.strings {
		if isPrintableASCII(s) {
			out = append(out, 'a')
			out = appendUVarint(out, uint32(len(s)))
			out = append(out, s...)
		} else {
			units := StringUnits(s)
			out = append(out, 'h')
			out = appendUVarint(out, uint32(len(units)/4))
			out = append(out, units...)
		}
	}
	out = appendUVarint(out, uint32(len(e.nodes)))
	for _, node := range e.nodes {
		switch node.kind {
		case wireKindUnit:
			out = append(out, 'U')
		case wireKindBool:
			if node.boolV {
				out = append(out, 'T')
			} else {
				out = append(out, 'F')
			}
		case wireKindInt:
			out = append(out, 'I')
			v32 := int32(node.intV)
			zz := uint32((v32 << 1) ^ (v32 >> 31))
			out = appendUVarint(out, zz)
		case wireKindNumber:
			out = append(out, 'N')
			out = appendHex16(out, node.numV)
		case wireKindString:
			out = append(out, 'S')
			out = appendUVarint(out, uint32(node.intV))
		case wireKindArray:
			out = append(out, 'A')
			out = appendUVarint(out, uint32(node.count))
			for j := int32(0); j < node.count; j++ {
				out = appendUVarint(out, uint32(e.refs[node.start+j]))
			}
		case wireKindCtor:
			out = append(out, 'C')
			out = appendUVarint(out, uint32(node.intV))
			out = appendUVarint(out, uint32(node.count))
			for j := int32(0); j < node.count; j++ {
				out = appendUVarint(out, uint32(e.refs[node.start+j]))
			}
		case wireKindRecord:
			out = append(out, 'R')
			out = appendUVarint(out, uint32(node.count))
			for j := int32(0); j < node.count; j++ {
				out = appendUVarint(out, uint32(e.refs[node.start+j*2]))
				out = appendUVarint(out, uint32(e.refs[node.start+j*2+1]))
			}
		}
	}
	out = appendUVarint(out, uint32(len(e.types)))
	for _, tid := range e.types {
		out = appendUVarint(out, uint32(tid))
	}
	out = appendUVarint(out, uint32(root))
	return out
}

func EncFinishV2(e *wireEncoder, root int64, _ any) string {
	return string(e.buildV2Bytes(root))
}

func EncHashV2(e *wireEncoder, root int64, _ any) string {
	sum := sha256.Sum256(e.buildV2Bytes(root))
	return hex.EncodeToString(sum[:])
}

func appendV1Ref(dst []byte, id int32) []byte {
	dst = append(dst, `["int","`...)
	dst = strconv.AppendInt(dst, int64(id), 10)
	return append(dst, '"', ']')
}

func EncFinishV1(e *wireEncoder, root int64, _ any) string {
	var out bytes.Buffer
	out.Grow(64 + len(e.nodes)*24)
	buf := make([]byte, 0, 64)
	out.WriteString(`["ctor","WithGraph",[["array",[`)
	for i, node := range e.nodes {
		if i > 0 {
			out.WriteByte(',')
		}
		switch node.kind {
		case wireKindUnit:
			out.WriteString(`["unit"]`)
		case wireKindBool:
			if node.boolV {
				out.WriteString(`["boolean",true]`)
			} else {
				out.WriteString(`["boolean",false]`)
			}
		case wireKindInt:
			buf = buf[:0]
			buf = append(buf, `["int","`...)
			buf = strconv.AppendInt(buf, node.intV, 10)
			buf = append(buf, '"', ']')
			out.Write(buf)
		case wireKindNumber:
			buf = buf[:0]
			buf = append(buf, `["number","`...)
			buf = appendHex16(buf, node.numV)
			buf = append(buf, '"', ']')
			out.Write(buf)
		case wireKindString:
			out.WriteString(`["string","`)
			out.WriteString(StringUnits(e.strings[node.intV]))
			out.WriteString(`"]`)
		case wireKindArray:
			out.WriteString(`["array",[`)
			for j := int32(0); j < node.count; j++ {
				if j > 0 {
					out.WriteByte(',')
				}
				buf = appendV1Ref(buf[:0], e.refs[node.start+j])
				out.Write(buf)
			}
			out.WriteString(`]]`)
		case wireKindCtor:
			out.WriteString(`["ctor","`)
			out.WriteString(e.strings[node.intV])
			out.WriteString(`",[`)
			for j := int32(0); j < node.count; j++ {
				if j > 0 {
					out.WriteByte(',')
				}
				buf = appendV1Ref(buf[:0], e.refs[node.start+j])
				out.Write(buf)
			}
			out.WriteString(`]]`)
		case wireKindRecord:
			out.WriteString(`["record",[`)
			for j := int32(0); j < node.count; j++ {
				if j > 0 {
					out.WriteByte(',')
				}
				out.WriteString(`["`)
				out.WriteString(StringUnits(e.strings[e.refs[node.start+j*2]]))
				out.WriteString(`",`)
				buf = appendV1Ref(buf[:0], e.refs[node.start+j*2+1])
				out.Write(buf)
				out.WriteByte(']')
			}
			out.WriteString(`]]`)
		}
	}
	out.WriteString(`]],["ctor","WithTypes",[["array",[`)
	for i, tid := range e.types {
		if i > 0 {
			out.WriteByte(',')
		}
		buf = appendV1Ref(buf[:0], tid)
		out.Write(buf)
	}
	out.WriteString(`]],`)
	buf = appendV1Ref(buf[:0], int32(root))
	out.Write(buf)
	out.WriteString(`]]]`)
	return out.String()
}

type wireDecoder struct {
	ok      bool
	strings []string
	nodes   []wireNode
	refs    []int32
	types   []int32
	root    int32
}

var wireInvalidDecoder = &wireDecoder{ok: false}

func DecParse(text string) *wireDecoder {
	if len(text) >= 4 && text[0] == 'G' && text[1] == 'W' && text[2] == '2' && text[3] == '\n' {
		return parseGW2(text)
	}
	return parseJsonV1(text)
}

func parseGW2(text string) *wireDecoder {
	pos := 4
	n := len(text)
	readUVarint := func() (uint32, bool) {
		var val uint64
		var mult uint64 = 1
		digits := 0
		for {
			if pos >= n {
				return 0, false
			}
			b := text[pos]
			pos++
			if b >= 128 {
				return 0, false
			}
			d := wireGw2Decode[b]
			if d < 0 {
				return 0, false
			}
			if d < 46 {
				if digits > 0 && d == 0 {
					return 0, false
				}
				val += uint64(d) * mult
				if val > 0xffffffff {
					return 0, false
				}
				return uint32(val), true
			}
			val += uint64(d-46) * mult
			if val > 0xffffffff || digits >= 5 {
				return 0, false
			}
			mult *= 46
			digits++
		}
	}
	readCount := func() (int, bool) {
		v, ok := readUVarint()
		if !ok || v > 0x7fffffff {
			return 0, false
		}
		return int(v), true
	}
	numStrings, ok := readCount()
	if !ok {
		return wireInvalidDecoder
	}
	strs := make([]string, numStrings)
	for s := 0; s < numStrings; s++ {
		if pos >= n {
			return wireInvalidDecoder
		}
		tag := text[pos]
		pos++
		switch tag {
		case 'a':
			length, ok := readCount()
			if !ok || pos+length > n {
				return wireInvalidDecoder
			}
			sub := text[pos : pos+length]
			if !isPrintableASCII(sub) {
				return wireInvalidDecoder
			}
			strs[s] = sub
			pos += length
		case 'h':
			units, ok := readCount()
			if !ok || units > (n-pos)/4 {
				return wireInvalidDecoder
			}
			hexStr := text[pos : pos+units*4]
			if !Hex(hexStr) {
				return wireInvalidDecoder
			}
			decoded := UnitsString(hexStr)
			if isPrintableASCII(decoded) {
				return wireInvalidDecoder
			}
			strs[s] = decoded
			pos += units * 4
		default:
			return wireInvalidDecoder
		}
	}
	numNodes, ok := readCount()
	if !ok {
		return wireInvalidDecoder
	}
	nodes := make([]wireNode, numNodes)
	refs := make([]int32, 0, numNodes*2)
	for i := 0; i < numNodes; i++ {
		if pos >= n {
			return wireInvalidDecoder
		}
		tag := text[pos]
		pos++
		switch tag {
		case 'U':
			nodes[i] = wireNode{kind: wireKindUnit}
		case 'F':
			nodes[i] = wireNode{kind: wireKindBool, boolV: false}
		case 'T':
			nodes[i] = wireNode{kind: wireKindBool, boolV: true}
		case 'I':
			u, ok := readUVarint()
			if !ok {
				return wireInvalidDecoder
			}
			v := int32((u >> 1) ^ -(u & 1))
			nodes[i] = wireNode{kind: wireKindInt, intV: int64(v)}
		case 'N':
			if pos+16 > n {
				return wireInvalidDecoder
			}
			hexStr := text[pos : pos+16]
			if !Hex(hexStr) {
				return wireInvalidDecoder
			}
			bits, err := strconv.ParseUint(hexStr, 16, 64)
			if err != nil {
				return wireInvalidDecoder
			}
			nodes[i] = wireNode{kind: wireKindNumber, numV: bits}
			pos += 16
		case 'S':
			idx, ok := readCount()
			if !ok || idx >= numStrings {
				return wireInvalidDecoder
			}
			nodes[i] = wireNode{kind: wireKindString, intV: int64(idx)}
		case 'A':
			count, ok := readCount()
			if !ok {
				return wireInvalidDecoder
			}
			start := int32(len(refs))
			for j := 0; j < count; j++ {
				ref, ok := readCount()
				if !ok || ref >= i {
					return wireInvalidDecoder
				}
				refs = append(refs, int32(ref))
			}
			nodes[i] = wireNode{kind: wireKindArray, start: start, count: int32(count)}
		case 'C':
			tagIdx, ok := readCount()
			if !ok || tagIdx >= numStrings || strs[tagIdx] == "" {
				return wireInvalidDecoder
			}
			count, ok := readCount()
			if !ok {
				return wireInvalidDecoder
			}
			start := int32(len(refs))
			for j := 0; j < count; j++ {
				ref, ok := readCount()
				if !ok || ref >= i {
					return wireInvalidDecoder
				}
				refs = append(refs, int32(ref))
			}
			nodes[i] = wireNode{kind: wireKindCtor, intV: int64(tagIdx), start: start, count: int32(count)}
		case 'R':
			count, ok := readCount()
			if !ok {
				return wireInvalidDecoder
			}
			start := int32(len(refs))
			for j := 0; j < count; j++ {
				fieldIdx, ok := readCount()
				if !ok || fieldIdx >= numStrings {
					return wireInvalidDecoder
				}
				ref, ok := readCount()
				if !ok || ref >= i {
					return wireInvalidDecoder
				}
				refs = append(refs, int32(fieldIdx), int32(ref))
			}
			nodes[i] = wireNode{kind: wireKindRecord, start: start, count: int32(count)}
		default:
			return wireInvalidDecoder
		}
	}
	numTypes, ok := readCount()
	if !ok {
		return wireInvalidDecoder
	}
	types := make([]int32, numTypes)
	for t := 0; t < numTypes; t++ {
		ref, ok := readCount()
		if !ok || ref >= numNodes {
			return wireInvalidDecoder
		}
		types[t] = int32(ref)
	}
	rootRef, ok := readCount()
	if !ok || rootRef >= numNodes || pos != n {
		return wireInvalidDecoder
	}
	return &wireDecoder{
		ok:      true,
		strings: strs,
		nodes:   nodes,
		refs:    refs,
		types:   types,
		root:    int32(rootRef),
	}
}

func parseV1Ref(raw any, limit int) (int32, bool) {
	arr, ok := raw.([]any)
	if !ok || len(arr) != 2 {
		return 0, false
	}
	tag, ok := arr[0].(string)
	if !ok || tag != "int" {
		return 0, false
	}
	s, ok := arr[1].(string)
	if !ok || len(s) == 0 {
		return 0, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil || v < 0 || v > 0x7fffffff || strconv.FormatInt(v, 10) != s || int(v) >= limit {
		return 0, false
	}
	return int32(v), true
}

func parseJsonV1(text string) *wireDecoder {
	var top any
	if err := json.Unmarshal([]byte(text), &top); err != nil {
		return wireInvalidDecoder
	}
	rawCtor := func(v any, name string) ([]any, bool) {
		arr, ok := v.([]any)
		if !ok || len(arr) != 3 {
			return nil, false
		}
		k, ok1 := arr[0].(string)
		n, ok2 := arr[1].(string)
		args, ok3 := arr[2].([]any)
		if !ok1 || !ok2 || !ok3 || k != "ctor" || n != name {
			return nil, false
		}
		return args, true
	}
	rawArr := func(v any) ([]any, bool) {
		arr, ok := v.([]any)
		if !ok || len(arr) != 2 {
			return nil, false
		}
		k, ok1 := arr[0].(string)
		vals, ok2 := arr[1].([]any)
		if !ok1 || !ok2 || k != "array" {
			return nil, false
		}
		return vals, true
	}
	graphArgs, ok := rawCtor(top, "WithGraph")
	if !ok || len(graphArgs) != 2 {
		return wireInvalidDecoder
	}
	rawNodes, ok := rawArr(graphArgs[0])
	if !ok {
		return wireInvalidDecoder
	}
	typeArgs, ok := rawCtor(graphArgs[1], "WithTypes")
	if !ok || len(typeArgs) != 2 {
		return wireInvalidDecoder
	}
	rawTypes, ok := rawArr(typeArgs[0])
	if !ok {
		return wireInvalidDecoder
	}

	numNodes := len(rawNodes)
	nodes := make([]wireNode, numNodes)
	var strs []string
	var refs []int32
	addStr := func(s string) int32 {
		idx := int32(len(strs))
		strs = append(strs, s)
		return idx
	}
	for i, rn := range rawNodes {
		arr, ok := rn.([]any)
		if !ok || len(arr) == 0 {
			return wireInvalidDecoder
		}
		tag, ok := arr[0].(string)
		if !ok {
			return wireInvalidDecoder
		}
		switch tag {
		case "unit":
			if len(arr) != 1 {
				return wireInvalidDecoder
			}
			nodes[i] = wireNode{kind: wireKindUnit}
		case "boolean":
			if len(arr) != 2 {
				return wireInvalidDecoder
			}
			b, ok := arr[1].(bool)
			if !ok {
				return wireInvalidDecoder
			}
			nodes[i] = wireNode{kind: wireKindBool, boolV: b}
		case "int":
			if len(arr) != 2 {
				return wireInvalidDecoder
			}
			s, ok := arr[1].(string)
			if !ok {
				return wireInvalidDecoder
			}
			v, err := strconv.ParseInt(s, 10, 32)
			if err != nil || strconv.FormatInt(v, 10) != s {
				return wireInvalidDecoder
			}
			nodes[i] = wireNode{kind: wireKindInt, intV: v}
		case "number":
			if len(arr) != 2 {
				return wireInvalidDecoder
			}
			s, ok := arr[1].(string)
			if !ok || len(s) != 16 || !Hex(s) {
				return wireInvalidDecoder
			}
			bits, err := strconv.ParseUint(s, 16, 64)
			if err != nil {
				return wireInvalidDecoder
			}
			nodes[i] = wireNode{kind: wireKindNumber, numV: bits}
		case "string":
			if len(arr) != 2 {
				return wireInvalidDecoder
			}
			s, ok := arr[1].(string)
			if !ok || len(s)%4 != 0 || !Hex(s) {
				return wireInvalidDecoder
			}
			decoded := UnitsString(s)
			if StringUnits(decoded) != s {
				return wireInvalidDecoder
			}
			sIdx := addStr(decoded)
			nodes[i] = wireNode{kind: wireKindString, intV: int64(sIdx)}
		case "array":
			if len(arr) != 2 {
				return wireInvalidDecoder
			}
			elems, ok := arr[1].([]any)
			if !ok {
				return wireInvalidDecoder
			}
			start := int32(len(refs))
			for _, elem := range elems {
				ref, ok := parseV1Ref(elem, i)
				if !ok {
					return wireInvalidDecoder
				}
				refs = append(refs, ref)
			}
			nodes[i] = wireNode{kind: wireKindArray, start: start, count: int32(len(elems))}
		case "ctor":
			if len(arr) != 3 {
				return wireInvalidDecoder
			}
			name, ok1 := arr[1].(string)
			args, ok2 := arr[2].([]any)
			if !ok1 || !ok2 {
				return wireInvalidDecoder
			}
			tIdx := addStr(name)
			start := int32(len(refs))
			for _, arg := range args {
				ref, ok := parseV1Ref(arg, i)
				if !ok {
					return wireInvalidDecoder
				}
				refs = append(refs, ref)
			}
			nodes[i] = wireNode{kind: wireKindCtor, intV: int64(tIdx), start: start, count: int32(len(args))}
		case "record":
			if len(arr) != 2 {
				return wireInvalidDecoder
			}
			fields, ok := arr[1].([]any)
			if !ok {
				return wireInvalidDecoder
			}
			start := int32(len(refs))
			for _, field := range fields {
				pair, ok := field.([]any)
				if !ok || len(pair) != 2 {
					return wireInvalidDecoder
				}
				fHex, ok := pair[0].(string)
				if !ok || len(fHex)%4 != 0 || !Hex(fHex) {
					return wireInvalidDecoder
				}
				fName := UnitsString(fHex)
				if StringUnits(fName) != fHex {
					return wireInvalidDecoder
				}
				ref, ok := parseV1Ref(pair[1], i)
				if !ok {
					return wireInvalidDecoder
				}
				fIdx := addStr(fName)
				refs = append(refs, fIdx, ref)
			}
			nodes[i] = wireNode{kind: wireKindRecord, start: start, count: int32(len(fields))}
		default:
			return wireInvalidDecoder
		}
	}
	types := make([]int32, len(rawTypes))
	for i, rt := range rawTypes {
		ref, ok := parseV1Ref(rt, numNodes)
		if !ok {
			return wireInvalidDecoder
		}
		types[i] = ref
	}
	rootRef, ok := parseV1Ref(typeArgs[1], numNodes)
	if !ok {
		return wireInvalidDecoder
	}
	return &wireDecoder{
		ok:      true,
		strings: strs,
		nodes:   nodes,
		refs:    refs,
		types:   types,
		root:    rootRef,
	}
}

func DecOk(d *wireDecoder) bool                { return d != nil && d.ok }
func DecRoot(d *wireDecoder) int64             { return int64(d.root) }
func DecTypeCount(d *wireDecoder) int64        { return int64(len(d.types)) }
func DecTypeNode(d *wireDecoder, i int64) int64 { return int64(d.types[i]) }
func DecNodeCount(d *wireDecoder) int64        { return int64(len(d.nodes)) }

func DecKind(d *wireDecoder, id int64) int64 {
	if id < 0 || int(id) >= len(d.nodes) {
		return 0
	}
	return int64(d.nodes[id].kind)
}

func DecBoolVal(d *wireDecoder, id int64) bool      { return d.nodes[id].boolV }
func DecIntVal(d *wireDecoder, id int64) int64      { return d.nodes[id].intV }
func DecNumberVal(d *wireDecoder, id int64) float64 { return math.Float64frombits(d.nodes[id].numV) }
func DecStringVal(d *wireDecoder, id int64) string  { return d.strings[d.nodes[id].intV] }
func DecArrayLen(d *wireDecoder, id int64) int64    { return int64(d.nodes[id].count) }
func DecArrayElem(d *wireDecoder, id, i int64) int64 {
	return int64(d.refs[d.nodes[id].start+int32(i)])
}
func DecCtorTag(d *wireDecoder, id int64) string { return d.strings[d.nodes[id].intV] }
func DecCtorArity(d *wireDecoder, id int64) int64 { return int64(d.nodes[id].count) }
func DecCtorArg(d *wireDecoder, id, i int64) int64 {
	return int64(d.refs[d.nodes[id].start+int32(i)])
}
func DecRecordLen(d *wireDecoder, id int64) int64 { return int64(d.nodes[id].count) }
func DecRecordField(d *wireDecoder, id, i int64) string {
	return d.strings[d.refs[d.nodes[id].start+int32(i)*2]]
}
func DecRecordVal(d *wireDecoder, id, i int64) int64 {
	return int64(d.refs[d.nodes[id].start+int32(i)*2+1])
}
