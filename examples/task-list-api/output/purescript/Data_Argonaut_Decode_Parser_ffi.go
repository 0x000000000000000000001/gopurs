package purescript

import (
	"encoding/binary"
	"math/bits"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"gopurs/output/gopurs_runtime"
)

var Data_Argonaut_Decode_Parser_TextDecoderABI1 = 1
var Data_Argonaut_Decode_Parser_StreamDecoderABI1 = 1
var Data_Argonaut_Decode_Parser_StreamDecoderABI2 = 1

type argonautTextWorker func(*recordDecodePlan, *fieldKind, argonautTextCursor) argonautSchemaResult

// The ordinary worker and its dictionary checks are retained. The stricter
// text guard requires every method to match a proven operation; opaque callback
// trees use the complete ordinary composition, preserving Json argument aliases.
func argonautCompileTextSchema(original gopurs_runtime.Value, worker argonautTextWorker, accepts func(*fieldKind) bool) gopurs_runtime.Value {
	tag, ok := gopurs_runtime.FunctionData[*typedKind](original)
	if !ok || tag == nil || tag.worker == nil || !accepts(tag.kind) {
		return original
	}
	compiled := *tag
	compiled.textWorker = worker
	return gopurs_runtime.WithFunctionData(original, &compiled)
}

func Data_Argonaut_Decode_Parser_DecodeJsonStringImpl(_ int64, fallback, decoder gopurs_runtime.Value, text string) gopurs_runtime.Value {
	tag, ok := gopurs_runtime.FunctionData[*typedKind](decoder)
	if !ok || tag == nil {
		return gopurs_runtime.Apply(fallback, gopurs_runtime.Str(text))
	}
	var worker argonautTextWorker
	switch implementation := tag.textWorker.(type) {
	case argonautTextWorker:
		worker = implementation
	case argonautStreamingDecoder:
		worker = implementation.fallback
		if worker != nil && implementation.stream != nil {
			if value, accepted := argonautTryStreaming(implementation.stream, tag.errors, tag.kind, text); accepted {
				return gopurs_runtime.Apply(tag.errors.right, value)
			}
		}
	}
	if worker == nil {
		return gopurs_runtime.Apply(fallback, gopurs_runtime.Str(text))
	}
	input, ok := argonautTextIndex(text)
	if !ok {
		return gopurs_runtime.Apply(fallback, gopurs_runtime.Str(text))
	}
	defer input.document.release()
	result := worker(tag.errors, tag.kind, input)
	if !result.ok {
		return gopurs_runtime.Apply(tag.errors.left, result.err)
	}
	return gopurs_runtime.Apply(tag.errors.right, result.value)
}

// Validate all syntax, including ignored fields, before invoking any decoder.
// This call-local index contains offsets only. No cursor is published as Json;
// all strings entering a final value own their storage. The scanner follows
// the validated single-pass TAST implementation's grammar and numeric rules.
type argonautTextToken struct{ start, end, next uint32 }

var argonautTextTokenPool = sync.Pool{}

const (
	argonautMaxPoolTokens  = 2 << 20
	argonautStringArenaCap = 16384
)

type argonautTextDocument struct {
	text        string
	tokens      []argonautTextToken
	pooled      *[]argonautTextToken
	stringChunk []byte
}

func (d *argonautTextDocument) release() {
	if d == nil || d.pooled == nil {
		return
	}
	buf := d.tokens
	d.tokens = nil
	p := d.pooled
	d.pooled = nil
	if cap(buf) <= argonautMaxPoolTokens {
		*p = buf[:0]
		argonautTextTokenPool.Put(p)
	}
}

func argonautArenaClone(chunk *[]byte, s string, hint int) string {
	n := len(s)
	if n == 0 {
		return ""
	}
	b := *chunk
	if cap(b)-len(b) >= n {
		off := len(b)
		b = append(b, s...)
		*chunk = b
		return unsafe.String(&b[off], n)
	}
	return argonautArenaCloneSlow(chunk, s, hint)
}

func argonautArenaCloneSlow(chunk *[]byte, s string, hint int) string {
	n := len(s)
	if n > argonautStringArenaCap/2 {
		return strings.Clone(s)
	}
	allocCap := argonautStringArenaCap
	if *chunk == nil && hint > 0 {
		allocCap = hint / 4
		if allocCap < 256 {
			allocCap = 256
		} else if allocCap > argonautStringArenaCap {
			allocCap = argonautStringArenaCap
		}
		if allocCap < n {
			allocCap = n
		}
	}
	b := make([]byte, n, allocCap)
	copy(b, s)
	*chunk = b
	return unsafe.String(&b[0], n)
}

type argonautTextCursor struct {
	document *argonautTextDocument
	index    uint32
}
type argonautTextParser struct {
	document argonautTextDocument
	pos      int
}

const argonautTextNormalize uint32 = 1 << 31

func argonautTextIndex(text string) (argonautTextCursor, bool) {
	if uint64(len(text)) >= uint64(argonautTextNormalize) {
		return argonautTextCursor{}, false
	}
	wantCap := len(text)/6 + 8
	var pooled *[]argonautTextToken
	var tokens []argonautTextToken
	if v := argonautTextTokenPool.Get(); v != nil {
		pooled = v.(*[]argonautTextToken)
		tokens = (*pooled)[:0]
	}
	if cap(tokens) < wantCap {
		tokens = make([]argonautTextToken, 0, wantCap)
		pooled = &tokens
	}
	p := argonautTextParser{document: argonautTextDocument{text: text, tokens: tokens, pooled: pooled}}
	if !p.value(0) {
		p.document.release()
		return argonautTextCursor{}, false
	}
	p.space()
	if p.pos != len(text) {
		p.document.release()
		return argonautTextCursor{}, false
	}
	return argonautTextCursor{&p.document, 0}, true
}

func (p *argonautTextParser) space() {
	pos := p.pos
	text := p.document.text
	if pos < len(text) && text[pos] > ' ' {
		return
	}
	for pos < len(text) {
		switch text[pos] {
		case ' ', '\t', '\n', '\r':
			pos++
		default:
			p.pos = pos
			return
		}
	}
	p.pos = pos
}

func (p *argonautTextParser) take(c byte) bool {
	if p.pos < len(p.document.text) && p.document.text[p.pos] == c {
		p.pos++
		return true
	}
	return false
}

func (p *argonautTextParser) value(depth int) bool {
	p.space()
	text := p.document.text
	if p.pos == len(text) {
		return false
	}
	index, start := len(p.document.tokens), p.pos
	switch text[start] {
	case '{', '[':
		if depth >= 10000 {
			return false
		}
		object := text[start] == '{'
		end := byte(']')
		if object {
			end = '}'
		}
		p.pos++
		p.document.tokens = append(p.document.tokens, argonautTextToken{start: uint32(start)})
		p.space()
		var count, lastKey uint32
		if !p.take(end) {
			for {
				if object {
					key := uint32(len(p.document.tokens))
					if !p.string() {
						return false
					}
					p.document.tokens[key].next = lastKey
					lastKey = key
					p.space()
					if !p.take(':') {
						return false
					}
				}
				if !p.value(depth + 1) {
					return false
				}
				count++
				p.space()
				if p.take(end) {
					break
				}
				if !p.take(',') {
					return false
				}
				p.space()
			}
		}
		if object {
			count = lastKey
		}
		p.document.tokens[index].end = count
		p.document.tokens[index].next = uint32(len(p.document.tokens))
		return true
	case '"':
		return p.string()
	case 't':
		if !strings.HasPrefix(text[start:], "true") {
			return false
		}
		p.pos += 4
	case 'f':
		if !strings.HasPrefix(text[start:], "false") {
			return false
		}
		p.pos += 5
	case 'n':
		if !strings.HasPrefix(text[start:], "null") {
			return false
		}
		p.pos += 4
	default:
		if !p.number() {
			return false
		}
	}
	p.document.tokens = append(p.document.tokens, argonautTextToken{uint32(start), uint32(p.pos), uint32(index + 1)})
	return true
}

func (p *argonautTextParser) string() bool {
	text, start := p.document.text, p.pos
	if !p.take('"') {
		return false
	}
	escaped, nonASCII := false, false
	for p.pos < len(text) {
		c := text[p.pos]
		p.pos++
		if c >= 0x20 && c != '"' && c != '\\' && c < utf8.RuneSelf {
			continue
		}
		if c == '"' {
			end := uint32(p.pos)
			if escaped || (nonASCII && !utf8.ValidString(text[start+1:p.pos-1])) {
				end |= argonautTextNormalize
			}
			p.document.tokens = append(p.document.tokens, argonautTextToken{uint32(start), end, uint32(len(p.document.tokens) + 1)})
			return true
		}
		if c < 0x20 {
			return false
		}
		if c >= utf8.RuneSelf {
			nonASCII = true
			for p.pos < len(text) && text[p.pos] >= utf8.RuneSelf {
				p.pos++
			}
			continue
		}
		escaped = true
		if p.pos == len(text) {
			return false
		}
		escape := text[p.pos]
		p.pos++
		switch escape {
		case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
		case 'u':
			if _, ok := argonautJSONHex4(text, p.pos); !ok {
				return false
			}
			p.pos += 4
		default:
			return false
		}
	}
	return false
}

func (p *argonautTextParser) number() bool {
	text, start := p.document.text, p.pos
	p.take('-')
	if p.pos == len(text) {
		return false
	}
	if !p.take('0') {
		if text[p.pos] < '1' || text[p.pos] > '9' {
			return false
		}
		for p.pos < len(text) && text[p.pos] >= '0' && text[p.pos] <= '9' {
			p.pos++
		}
	}
	integer := true
	if p.take('.') {
		integer = false
		digits := p.pos
		for p.pos < len(text) && text[p.pos] >= '0' && text[p.pos] <= '9' {
			p.pos++
		}
		if digits == p.pos {
			return false
		}
	}
	if p.pos < len(text) && (text[p.pos] == 'e' || text[p.pos] == 'E') {
		integer = false
		p.pos++
		if !p.take('+') {
			p.take('-')
		}
		digits := p.pos
		for p.pos < len(text) && text[p.pos] >= '0' && text[p.pos] <= '9' {
			p.pos++
		}
		if digits == p.pos {
			return false
		}
	}
	if !integer || p.pos-start > 15 {
		if _, err := strconv.ParseFloat(text[start:p.pos], 64); err != nil {
			return false
		}
	}
	return true
}

func (c argonautTextCursor) kind() byte {
	if c.document == nil {
		return 0
	}
	return c.document.text[c.document.tokens[c.index].start]
}

func (c argonautTextCursor) string(owned bool) string {
	token := c.document.tokens[c.index]
	text := c.document.text[token.start+1 : (token.end&^argonautTextNormalize)-1]
	if token.end&argonautTextNormalize != 0 {
		value, ok := argonautUnquoteJSON(text)
		if !ok {
			panic("validated JSON string")
		}
		return value
	}
	if owned {
		return argonautArenaClone(&c.document.stringChunk, text, len(c.document.text))
	}
	return text
}

func (c argonautTextCursor) Lookup(key string) (argonautTextCursor, bool) {
	if c.kind() == '{' {
		for at := c.document.tokens[c.index].end; at != 0; at = c.document.tokens[at].next {
			if (argonautTextCursor{c.document, at}).string(false) == key {
				return argonautTextCursor{c.document, at + 1}, true
			}
		}
	}
	return argonautTextCursor{}, false
}

// Escaping Json values use the ordinary owned parser's representation,
// including object insertion order and duplicate-key handling.
func (c argonautTextCursor) materialize() any {
	p := argonautJSONParser{text: c.document.text, pos: int(c.document.tokens[c.index].start)}
	value, ok := p.value(0)
	if !ok {
		panic("validated JSON subtree")
	}
	return value
}

func argonautTextObject(c argonautTextCursor) (argonautTextCursor, bool) { return c, c.kind() == '{' }
func argonautTextNull(c argonautTextCursor) bool                         { return c.kind() == 'n' }
func argonautTextBool(c argonautTextCursor) (bool, bool) {
	return c.kind() == 't', c.kind() == 't' || c.kind() == 'f'
}
func argonautTextString(c argonautTextCursor) (string, bool) {
	if c.kind() != '"' {
		return "", false
	}
	return c.string(true), true
}

func argonautTextNumber(c argonautTextCursor) (float64, bool) {
	k := c.kind()
	if k != '-' && (k < '0' || k > '9') {
		return 0, false
	}
	token := c.document.tokens[c.index]
	text := c.document.text[token.start:token.end]
	// Exactly representable short integers need no floating-point conversion
	// parser. Keep the sign of zero and use ParseFloat for all other tokens.
	if len(text) <= 15 {
		at, negative := 0, text[0] == '-'
		if negative {
			at++
		}
		var integer int64
		for at < len(text) && text[at] >= '0' && text[at] <= '9' {
			integer = integer*10 + int64(text[at]-'0')
			at++
		}
		if at == len(text) {
			value := float64(integer)
			if negative {
				value = -value
			}
			return value, true
		}
	}
	value, err := strconv.ParseFloat(text, 64)
	return value, err == nil
}

type argonautTextArray struct{ count int }

func (a argonautTextArray) length() int { return a.count }
func argonautTextArrayValues(c argonautTextCursor) (argonautTextArray, bool) {
	if c.kind() != '[' {
		return argonautTextArray{}, false
	}
	return argonautTextArray{int(c.document.tokens[c.index].end)}, true
}

// Streaming is a separately versioned, optional implementation. It is installed
// only after the existing text-schema admission has proved every decoder pure.
// The typedKind layout and the original text/index ABI remain unchanged.
type argonautStreamingDecoder struct {
	stream   argonautStreamWorker
	fallback argonautTextWorker
}

func argonautCompileStreamSchema(original gopurs_runtime.Value, worker argonautStreamWorker) gopurs_runtime.Value {
	tag, ok := gopurs_runtime.FunctionData[*typedKind](original)
	if !ok || tag == nil || tag.worker == nil || worker == nil {
		return original
	}
	fallback, ok := tag.textWorker.(argonautTextWorker)
	if !ok || fallback == nil {
		return original
	}
	compiled := *tag
	compiled.textWorker = argonautStreamingDecoder{worker, fallback}
	return gopurs_runtime.WithFunctionData(original, &compiled)
}

// Each attempt has private state. Failure discards every partial result and
// resumes the original decoder from the complete source. Generated workers
// never call opaque decoders or error constructors during the attempt.
type argonautStreamParser struct {
	text                 string
	pos, depth           int
	lastRaw, lastDecoded string
	stringChunk          []byte
	unquoteScratch       []byte
	rec1Chunk            []gopurs_runtime.RecordData1
	rec2Chunk            []gopurs_runtime.RecordData2
	rec3Chunk            []gopurs_runtime.RecordData3
	rec4Chunk            []gopurs_runtime.RecordData4
	rec5Chunk            []gopurs_runtime.RecordData5
	justChunk            []argonautJustCell
	valHdrs              [][]gopurs_runtime.Value
	valSlab              []gopurs_runtime.Value
	fltHdrs              [][]float64
	fltSlab              []float64
	strHdrs              [][]string
	strSlab              []string
	i32Hdrs              [][]int32
	i32Slab              []int32
	i64Slab              []int64
}

type argonautStreamWorker func(*recordDecodePlan, *fieldKind, *argonautStreamParser) (gopurs_runtime.Value, bool)

//go:noinline
func (p *argonautStreamParser) spaceSlow() {
	pos := p.pos
	text := p.text
	for pos < len(text) {
		switch text[pos] {
		case ' ', '\t', '\n', '\r':
			pos++
		default:
			p.pos = pos
			return
		}
	}
	p.pos = pos
}
func (p *argonautStreamParser) space() {
	if p.pos < len(p.text) && p.text[p.pos] > ' ' {
		return
	}
	p.spaceSlow()
}

//go:noinline
func (p *argonautStreamParser) peekSlow() byte {
	p.spaceSlow()
	if p.pos == len(p.text) {
		return 0
	}
	return p.text[p.pos]
}
func (p *argonautStreamParser) peek() byte {
	if p.pos < len(p.text) && p.text[p.pos] > ' ' {
		return p.text[p.pos]
	}
	return p.peekSlow()
}

//go:noinline
func (p *argonautStreamParser) takeSlow(c byte) bool {
	p.spaceSlow()
	if p.pos < len(p.text) && p.text[p.pos] == c {
		p.pos++
		return true
	}
	return false
}
func (p *argonautStreamParser) take(c byte) bool {
	if p.pos < len(p.text) && p.text[p.pos] == c {
		p.pos++
		return true
	}
	return p.takeSlow(c)
}

func (p *argonautStreamParser) int64() (int64, bool) {
	text := p.text
	pos := p.pos
	n := len(text)
	if pos < n && text[pos] <= ' ' {
		p.spaceSlow()
		pos = p.pos
	}
	if pos >= n {
		return 0, false
	}
	start := pos
	neg := text[pos] == '-'
	if neg {
		pos++
		if pos >= n {
			return 0, false
		}
	}
	var mag int64
	digits := 0
	if text[pos] == '0' {
		pos++
		digits = 1
	} else if text[pos] >= '1' && text[pos] <= '9' {
		for pos < n && text[pos] >= '0' && text[pos] <= '9' {
			mag = mag*10 + int64(text[pos]-'0')
			digits++
			pos++
		}
	} else {
		return 0, false
	}
	if digits <= 15 && (pos == n || (text[pos] != '.' && text[pos] != 'e' && text[pos] != 'E')) {
		if pos < n && text[pos] >= '0' && text[pos] <= '9' {
			return 0, false
		}
		p.pos = pos
		if neg {
			return -mag, true
		}
		return mag, true
	}
	end, f, ok := argonautStreamScanNumber(text, start)
	if !ok {
		return 0, false
	}
	v, ok := intFromNumber(f)
	if !ok {
		return 0, false
	}
	p.pos = end
	return v, true
}

func (p *argonautStreamParser) slabCap(minCap, maxCap, bytesPerElem int) int {
	rem := len(p.text) - p.pos
	if rem <= 0 {
		return minCap
	}
	est := rem / bytesPerElem
	if est < minCap {
		return minCap
	}
	if est > maxCap {
		return maxCap
	}
	return est
}

//go:noinline
func (p *argonautStreamParser) justRefill() {
	p.justChunk = make([]argonautJustCell, p.slabCap(8, 256, 64))
}

func (p *argonautStreamParser) just(plan *recordDecodePlan, value gopurs_runtime.Value) gopurs_runtime.Value {
	if !plan.justSlabOK {
		return plan.mkJust(value)
	}
	if len(p.justChunk) == 0 {
		p.justRefill()
	}
	slot := &p.justChunk[0]
	p.justChunk = p.justChunk[1:]
	*slot = argonautJustCell{Rc: 1, V0: value}
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeConstructor, IntVal: plan.justTag, UnsafePtr: unsafe.Pointer(slot)}
}

//go:noinline
func (p *argonautStreamParser) rec1Refill() {
	p.rec1Chunk = make([]gopurs_runtime.RecordData1, p.slabCap(8, 256, 48))
}

func (p *argonautStreamParser) record1(keys *gopurs_runtime.RecordKeys1, v0 gopurs_runtime.Value) gopurs_runtime.Value {
	if len(p.rec1Chunk) == 0 {
		p.rec1Refill()
	}
	slot := &p.rec1Chunk[0]
	p.rec1Chunk = p.rec1Chunk[1:]
	*slot = gopurs_runtime.RecordData1{RecordKeys1: keys, V0: v0}
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeRecord1, UnsafePtr: unsafe.Pointer(slot)}
}

//go:noinline
func (p *argonautStreamParser) rec2Refill() {
	p.rec2Chunk = make([]gopurs_runtime.RecordData2, p.slabCap(8, 256, 64))
}

func (p *argonautStreamParser) record2(keys *gopurs_runtime.RecordKeys2, v0, v1 gopurs_runtime.Value) gopurs_runtime.Value {
	if len(p.rec2Chunk) == 0 {
		p.rec2Refill()
	}
	slot := &p.rec2Chunk[0]
	p.rec2Chunk = p.rec2Chunk[1:]
	*slot = gopurs_runtime.RecordData2{RecordKeys2: keys, V0: v0, V1: v1}
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeRecord2, UnsafePtr: unsafe.Pointer(slot)}
}

//go:noinline
func (p *argonautStreamParser) rec3Refill() {
	p.rec3Chunk = make([]gopurs_runtime.RecordData3, p.slabCap(8, 256, 96))
}

func (p *argonautStreamParser) record3(keys *gopurs_runtime.RecordKeys3, v0, v1, v2 gopurs_runtime.Value) gopurs_runtime.Value {
	if len(p.rec3Chunk) == 0 {
		p.rec3Refill()
	}
	slot := &p.rec3Chunk[0]
	p.rec3Chunk = p.rec3Chunk[1:]
	*slot = gopurs_runtime.RecordData3{RecordKeys3: keys, V0: v0, V1: v1, V2: v2}
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeRecord3, UnsafePtr: unsafe.Pointer(slot)}
}

//go:noinline
func (p *argonautStreamParser) rec4Refill() {
	p.rec4Chunk = make([]gopurs_runtime.RecordData4, p.slabCap(4, 128, 128))
}

func (p *argonautStreamParser) record4(keys *gopurs_runtime.RecordKeys4, v0, v1, v2, v3 gopurs_runtime.Value) gopurs_runtime.Value {
	if len(p.rec4Chunk) == 0 {
		p.rec4Refill()
	}
	slot := &p.rec4Chunk[0]
	p.rec4Chunk = p.rec4Chunk[1:]
	*slot = gopurs_runtime.RecordData4{RecordKeys4: keys, V0: v0, V1: v1, V2: v2, V3: v3}
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeRecord4, UnsafePtr: unsafe.Pointer(slot)}
}

//go:noinline
func (p *argonautStreamParser) rec5Refill() {
	p.rec5Chunk = make([]gopurs_runtime.RecordData5, p.slabCap(8, 256, 128))
}

func (p *argonautStreamParser) record5(keys *gopurs_runtime.RecordKeys5, v0, v1, v2, v3, v4 gopurs_runtime.Value) gopurs_runtime.Value {
	if len(p.rec5Chunk) == 0 {
		p.rec5Refill()
	}
	slot := &p.rec5Chunk[0]
	p.rec5Chunk = p.rec5Chunk[1:]
	*slot = gopurs_runtime.RecordData5{RecordKeys5: keys, V0: v0, V1: v1, V2: v2, V3: v3, V4: v4}
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeRecord5, UnsafePtr: unsafe.Pointer(slot)}
}

func (p *argonautStreamParser) arrayValueOwned(out []gopurs_runtime.Value) gopurs_runtime.Value {
	if len(out) == 0 {
		return gopurs_runtime.Array(nil)
	}
	return gopurs_runtime.Array(out)
}

func (p *argonautStreamParser) arrayValueCopy(src []gopurs_runtime.Value) gopurs_runtime.Value {
	n := len(src)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	if len(p.valSlab) < n {
		capN := p.slabCap(32, 512, 64)
		if n > capN {
			capN = n
		}
		p.valSlab = make([]gopurs_runtime.Value, capN)
	}
	out := p.valSlab[:n:n]
	p.valSlab = p.valSlab[n:]
	copy(out, src)
	return p.arrayValueOwned(out)
}

func (p *argonautStreamParser) copyFloat64s(src []float64) []float64 {
	n := len(src)
	if n == 0 {
		return nil
	}
	if len(p.fltSlab) < n {
		capN := p.slabCap(64, 512, 32)
		if n > capN {
			capN = n
		}
		p.fltSlab = make([]float64, capN)
	}
	out := p.fltSlab[:n:n]
	p.fltSlab = p.fltSlab[n:]
	copy(out, src)
	return out
}

func (p *argonautStreamParser) floatArrayOwned(out []float64) gopurs_runtime.Value {
	if len(out) == 0 {
		return gopurs_runtime.FloatArray(nil)
	}
	return gopurs_runtime.FloatArray(out)
}

func (p *argonautStreamParser) floatArrayCopy(src []float64) gopurs_runtime.Value {
	return p.floatArrayOwned(p.copyFloat64s(src))
}

func (p *argonautStreamParser) copyStrings(src []string) []string {
	n := len(src)
	if n == 0 {
		return nil
	}
	if len(p.strSlab) < n {
		capN := p.slabCap(32, 512, 64)
		if n > capN {
			capN = n
		}
		p.strSlab = make([]string, capN)
	}
	out := p.strSlab[:n:n]
	p.strSlab = p.strSlab[n:]
	copy(out, src)
	return out
}

func (p *argonautStreamParser) stringArrayOwned(out []string) gopurs_runtime.Value {
	if len(out) == 0 {
		return gopurs_runtime.StringArray(nil)
	}
	return gopurs_runtime.StringArray(out)
}

func (p *argonautStreamParser) stringArrayCopy(src []string) gopurs_runtime.Value {
	return p.stringArrayOwned(p.copyStrings(src))
}

func (p *argonautStreamParser) copyInt64s(src []int64) []int64 {
	n := len(src)
	if n == 0 {
		return nil
	}
	if len(p.i64Slab) < n {
		capN := p.slabCap(64, 512, 32)
		if n > capN {
			capN = n
		}
		p.i64Slab = make([]int64, capN)
	}
	out := p.i64Slab[:n:n]
	p.i64Slab = p.i64Slab[n:]
	copy(out, src)
	return out
}

func (p *argonautStreamParser) intArrayOwned(src []int64) gopurs_runtime.Value {
	return gopurs_runtime.IntArray(src)
}

func (p *argonautStreamParser) intArrayCopy(src []int64) gopurs_runtime.Value {
	n := len(src)
	if n == 0 {
		return gopurs_runtime.Int32Array(nil)
	}
	all32 := true
	for _, x := range src {
		if int64(int32(x)) != x {
			all32 = false
			break
		}
	}
	if all32 {
		if len(p.i32Slab) < n {
			capN := p.slabCap(64, 512, 32)
			if n > capN {
				capN = n
			}
			p.i32Slab = make([]int32, capN)
		}
		out := p.i32Slab[:n:n]
		p.i32Slab = p.i32Slab[n:]
		for i, x := range src {
			out[i] = int32(x)
		}
		return gopurs_runtime.Int32Array(out)
	}
	return gopurs_runtime.IntArray(p.copyInt64s(src))
}
func (p *argonautStreamParser) enter() bool {
	if p.depth >= 10000 {
		return false
	}
	p.depth++
	return true
}
func (p *argonautStreamParser) leave() { p.depth-- }
func (p *argonautStreamParser) key() (string, bool) {
	text := p.text
	pos := p.pos
	n := len(text)
	if pos < n && text[pos] != '"' {
		p.spaceSlow()
		pos = p.pos
	}
	if pos >= n || text[pos] != '"' {
		return "", false
	}
	pos++
	start := pos
	for pos < n {
		c := text[pos]
		if c == '"' {
			k := text[start:pos]
			pos++
			if pos < n && text[pos] == ':' {
				p.pos = pos + 1
				return k, true
			}
			p.pos = pos
			if !p.takeSlow(':') {
				return "", false
			}
			return k, true
		}
		if c < 0x20 || c == '\\' || c >= utf8.RuneSelf {
			k, ok := p.stringSlow(false, start-1, pos)
			if !ok || !p.take(':') {
				return "", false
			}
			return k, true
		}
		pos++
	}
	return "", false
}

func (p *argonautStreamParser) string(owned bool) (string, bool) {
	text := p.text
	pos := p.pos
	n := len(text)
	if pos < n && text[pos] != '"' {
		p.spaceSlow()
		pos = p.pos
	}
	if pos >= n || text[pos] != '"' {
		return "", false
	}
	start := pos + 1
	pos = start
	for pos < n {
		c := text[pos]
		if c == '"' {
			raw := text[start:pos]
			p.pos = pos + 1
			if !owned {
				return raw, true
			}
			rn := len(raw)
			if rn == 0 {
				return "", true
			}
			if cap(p.stringChunk)-len(p.stringChunk) >= rn {
				off := len(p.stringChunk)
				p.stringChunk = append(p.stringChunk, raw...)
				return unsafe.String(&p.stringChunk[off], rn), true
			}
			return argonautArenaCloneSlow(&p.stringChunk, raw, n), true
		}
		if c < 0x20 || c == '\\' || c >= utf8.RuneSelf {
			return p.stringSlow(owned, start-1, pos)
		}
		pos++
	}
	return "", false
}

//go:noinline
func (p *argonautStreamParser) stringSlow(owned bool, start, pos int) (string, bool) {
	text := p.text
	n := len(text)
	contentStart := start + 1
	if owned && len(p.lastRaw) > 0 && contentStart+len(p.lastRaw) < n &&
		text[contentStart+len(p.lastRaw)] == '"' &&
		text[contentStart:contentStart+len(p.lastRaw)] == p.lastRaw {
		p.pos = contentStart + len(p.lastRaw) + 1
		return p.lastDecoded, true
	}
	if text[pos] < 0x20 {
		return "", false
	}
	nonASCII := false
	if text[pos] >= utf8.RuneSelf {
		nonASCII = true
		for pos < n {
			c := text[pos]
			if c == '"' {
				raw := text[contentStart:pos]
				p.pos = pos + 1
				if utf8.ValidString(raw) {
					if !owned {
						return raw, true
					}
					rn := len(raw)
					if cap(p.stringChunk)-len(p.stringChunk) >= rn {
						off := len(p.stringChunk)
						p.stringChunk = append(p.stringChunk, raw...)
						return unsafe.String(&p.stringChunk[off], rn), true
					}
					return argonautArenaCloneSlow(&p.stringChunk, raw, n), true
				}
				decoded, ok := p.unquoteOwned(raw)
				if ok && owned {
					p.lastRaw = raw
					p.lastDecoded = decoded
				}
				return decoded, ok
			}
			if c == '\\' {
				break
			}
			if c < 0x20 {
				return "", false
			}
			pos++
		}
		if pos >= n {
			return "", false
		}
	}
	// Single-pass escape decoding starting from the first backslash at pos.
	buf := p.unquoteScratch[:0]
	prefix := text[contentStart:pos]
	if !nonASCII || utf8.ValidString(prefix) {
		buf = append(buf, prefix...)
	} else {
		for k := 0; k < len(prefix); {
			r, size := utf8.DecodeRuneInString(prefix[k:])
			buf = utf8.AppendRune(buf, r)
			k += size
		}
	}
	i := pos
	for i < n {
		segStart := i
		for i < n {
			b := text[i]
			if b == '"' || b == '\\' || b < 0x20 || b >= utf8.RuneSelf {
				break
			}
			i++
		}
		if i > segStart {
			buf = append(buf, text[segStart:i]...)
		}
		if i == n {
			return "", false
		}
		c := text[i]
		if c == '"' {
			p.pos = i + 1
			p.unquoteScratch = buf
			var decoded string
			if bn := len(buf); bn > 0 {
				if cap(p.stringChunk)-len(p.stringChunk) >= bn {
					off := len(p.stringChunk)
					p.stringChunk = append(p.stringChunk, buf...)
					decoded = unsafe.String(&p.stringChunk[off], bn)
				} else {
					decoded = argonautArenaCloneSlow(&p.stringChunk, unsafe.String(unsafe.SliceData(buf), bn), n)
				}
			}
			if owned {
				p.lastRaw = text[contentStart:i]
				p.lastDecoded = decoded
			}
			return decoded, true
		}
		if c < 0x20 {
			return "", false
		}
		if c >= utf8.RuneSelf {
			j := i + 1
			for j < n && text[j] >= utf8.RuneSelf {
				j++
			}
			if utf8.ValidString(text[i:j]) {
				buf = append(buf, text[i:j]...)
				i = j
				continue
			}
			r, size := utf8.DecodeRuneInString(text[i:])
			buf = utf8.AppendRune(buf, r)
			i += size
			continue
		}
		i++ // backslash
		if i == n {
			return "", false
		}
		escape := text[i]
		i++
		switch escape {
		case '"', '\\', '/':
			buf = append(buf, escape)
		case 'b':
			buf = append(buf, '\b')
		case 'f':
			buf = append(buf, '\f')
		case 'n':
			buf = append(buf, '\n')
		case 'r':
			buf = append(buf, '\r')
		case 't':
			buf = append(buf, '\t')
		case 'u':
			r, ok := argonautJSONHex4(text, i)
			if !ok {
				return "", false
			}
			i += 4
			if r >= 0xd800 && r <= 0xdbff {
				if i+6 <= n && text[i] == '\\' && text[i+1] == 'u' {
					low, valid := argonautJSONHex4(text, i+2)
					if valid && low >= 0xdc00 && low <= 0xdfff {
						r = utf16.DecodeRune(r, low)
						i += 6
					} else {
						r = utf8.RuneError
					}
				} else {
					r = utf8.RuneError
				}
			} else if r >= 0xdc00 && r <= 0xdfff {
				r = utf8.RuneError
			}
			buf = utf8.AppendRune(buf, r)
		default:
			return "", false
		}
	}
	return "", false
}

func (p *argonautStreamParser) unquoteOwned(text string) (string, bool) {
	buf := p.unquoteScratch[:0]
	for i := 0; i < len(text); {
		start := i
		for i < len(text) {
			b := text[i]
			if b == '\\' || b < 0x20 || b >= utf8.RuneSelf {
				break
			}
			i++
		}
		if i > start {
			buf = append(buf, text[start:i]...)
		}
		if i == len(text) {
			break
		}
		c := text[i]
		if c < 0x20 {
			return "", false
		}
		if c >= utf8.RuneSelf {
			j := i + 1
			for j < len(text) && text[j] >= utf8.RuneSelf {
				j++
			}
			if utf8.ValidString(text[i:j]) {
				buf = append(buf, text[i:j]...)
				i = j
				continue
			}
			r, size := utf8.DecodeRuneInString(text[i:])
			buf = utf8.AppendRune(buf, r)
			i += size
			continue
		}
		i++ // backslash
		if i == len(text) {
			return "", false
		}
		escape := text[i]
		i++
		switch escape {
		case '"', '\\', '/':
			buf = append(buf, escape)
		case 'b':
			buf = append(buf, '\b')
		case 'f':
			buf = append(buf, '\f')
		case 'n':
			buf = append(buf, '\n')
		case 'r':
			buf = append(buf, '\r')
		case 't':
			buf = append(buf, '\t')
		case 'u':
			r, ok := argonautJSONHex4(text, i)
			if !ok {
				return "", false
			}
			i += 4
			if r >= 0xd800 && r <= 0xdbff {
				if i+6 <= len(text) && text[i] == '\\' && text[i+1] == 'u' {
					low, valid := argonautJSONHex4(text, i+2)
					if valid && low >= 0xdc00 && low <= 0xdfff {
						r = utf16.DecodeRune(r, low)
						i += 6
					} else {
						r = utf8.RuneError
					}
				} else {
					r = utf8.RuneError
				}
			} else if r >= 0xdc00 && r <= 0xdfff {
				r = utf8.RuneError
			}
			buf = utf8.AppendRune(buf, r)
		default:
			return "", false
		}
	}
	p.unquoteScratch = buf
	return argonautArenaClone(&p.stringChunk, unsafe.String(unsafe.SliceData(buf), len(buf)), len(p.text)), true
}
func (p *argonautStreamParser) number() (float64, bool) {
	if p.pos < len(p.text) && p.text[p.pos] <= ' ' {
		p.spaceSlow()
	}
	if p.pos == len(p.text) {
		return 0, false
	}
	end, value, ok := argonautStreamScanNumber(p.text, p.pos)
	if ok {
		p.pos = end
	}
	return value, ok
}
func (p *argonautStreamParser) boolean() (bool, bool) {
	p.space()
	if strings.HasPrefix(p.text[p.pos:], "true") {
		p.pos += 4
		return true, true
	}
	if strings.HasPrefix(p.text[p.pos:], "false") {
		p.pos += 5
		return false, true
	}
	return false, false
}
func (p *argonautStreamParser) null() bool {
	p.space()
	if !strings.HasPrefix(p.text[p.pos:], "null") {
		return false
	}
	p.pos += 4
	return true
}

func argonautTryStreaming(worker argonautStreamWorker, plan *recordDecodePlan, kind *fieldKind, text string) (gopurs_runtime.Value, bool) {
	if uint64(len(text)) >= uint64(argonautTextNormalize) {
		return gopurs_runtime.Value{}, false
	}
	p := argonautStreamParser{text: text}
	value, ok := worker(plan, kind, &p)
	if !ok {
		return gopurs_runtime.Value{}, false
	}
	p.space()
	if p.pos != len(text) || p.depth != 0 {
		return gopurs_runtime.Value{}, false
	}
	return value, true
}

func argonautStreamScanString(text string, start int) (int, uint32, bool) {
	if start < 0 || start >= len(text) || text[start] != '"' {
		return start, 0, false
	}
	pos := start + 1
	n := len(text)
	rawBytes := unsafe.Slice(unsafe.StringData(text), n)
	escaped, nonASCII := false, false
	for pos < n {
		for pos+8 <= n {
			w := binary.LittleEndian.Uint64(rawBytes[pos:])
			ctrlOrHi := ((w - 0x2020202020202020) | w) & 0x8080808080808080
			q := w ^ 0x2222222222222222
			isQuote := (q - 0x0101010101010101) & ^q & 0x8080808080808080
			s := w ^ 0x5c5c5c5c5c5c5c5c
			isSlash := (s - 0x0101010101010101) & ^s & 0x8080808080808080
			if mask := ctrlOrHi | isQuote | isSlash; mask != 0 {
				pos += bits.TrailingZeros64(mask) >> 3
				goto special
			}
			pos += 8
		}
		for pos < n {
			c := text[pos]
			if c >= 0x20 && c != '"' && c != '\\' && c < utf8.RuneSelf {
				pos++
				continue
			}
			goto special
		}
		return pos, 0, false
	special:
		c := text[pos]
		pos++
		if c == '"' {
			end := uint32(pos)
			if escaped || (nonASCII && !utf8.ValidString(text[start+1:pos-1])) {
				end |= argonautTextNormalize
			}
			return pos, end, true
		}
		if c < 0x20 {
			return pos, 0, false
		}
		if c >= utf8.RuneSelf {
			nonASCII = true
			for pos < n && text[pos] >= utf8.RuneSelf {
				pos++
			}
			continue
		}
		escaped = true
		if pos == n {
			return pos, 0, false
		}
		escape := text[pos]
		pos++
		switch escape {
		case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
		case 'u':
			if _, ok := argonautJSONHex4(text, pos); !ok {
				return pos, 0, false
			}
			pos += 4
		default:
			return pos, 0, false
		}
	}
	return pos, 0, false
}

// The same exact powers and conservative rounding conditions as Go 1.27's
// internal/strconv.atof64exact. This subset accepts at most fifteen digits
// and an exponent between -22 and 22, retaining ParseFloat for all others.
var argonautStreamDecimalPowers = [...]float64{
	1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9,
	1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
}

func argonautStreamScanNumber(text string, start int) (int, float64, bool) {
	if start < 0 || start >= len(text) {
		return start, 0, false
	}
	pos := start
	negative := text[pos] == '-'
	if negative {
		pos++
	}
	if pos == len(text) {
		return pos, 0, false
	}
	var magnitude uint64
	digits := 0
	if text[pos] == '0' {
		pos++
		digits++
	} else {
		if text[pos] < '1' || text[pos] > '9' {
			return pos, 0, false
		}
		for pos < len(text) && text[pos] >= '0' && text[pos] <= '9' {
			magnitude = magnitude*10 + uint64(text[pos]-'0')
			digits++
			pos++
		}
	}
	fractionDigits := 0
	if pos < len(text) && text[pos] == '.' {
		pos++
		first := pos
		for pos < len(text) && text[pos] >= '0' && text[pos] <= '9' {
			magnitude = magnitude*10 + uint64(text[pos]-'0')
			digits++
			pos++
		}
		fractionDigits = pos - first
		if fractionDigits == 0 {
			return pos, 0, false
		}
	}
	exponent := 0
	if pos < len(text) && (text[pos] == 'e' || text[pos] == 'E') {
		pos++
		exponentNegative := false
		if pos < len(text) && (text[pos] == '+' || text[pos] == '-') {
			exponentNegative = text[pos] == '-'
			pos++
		}
		first := pos
		for pos < len(text) && text[pos] >= '0' && text[pos] <= '9' {
			// Saturation only affects fast-path admission; ParseFloat receives the
			// complete source for every exponent outside the admitted interval.
			if exponent < 1000000 {
				exponent = exponent*10 + int(text[pos]-'0')
			}
			pos++
		}
		if pos == first {
			return pos, 0, false
		}
		if exponentNegative {
			exponent = -exponent
		}
	}
	exponent -= fractionDigits
	if digits <= 15 && magnitude>>52 == 0 && exponent >= -22 && exponent <= 22 {
		value := float64(magnitude)
		if negative {
			value = -value
		}
		if exponent < 0 {
			value /= argonautStreamDecimalPowers[-exponent]
		} else if exponent > 0 {
			value *= argonautStreamDecimalPowers[exponent]
		}
		return pos, value, true
	}
	value, err := strconv.ParseFloat(text[start:pos], 64)
	return pos, value, err == nil
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Argonaut_Decode_Parser_DecodeJsonStringImpl = // TAST: (ForAll [a] (Func [Int, (Func [String] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (TypeVar a)])), (Func [(ADT ["Data","Argonaut","Core","Json"] [])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (TypeVar a)])), String] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (TypeVar a)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := gopurs_runtime.Unbox[string](arg3)
	go_res := Data_Argonaut_Decode_Parser_DecodeJsonStringImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Data_Argonaut_Decode_Parser_StreamDecoderABI1 = // TAST: Int
gopurs_runtime.Box(Data_Argonaut_Decode_Parser_StreamDecoderABI1)
var _Gopurs_Data_Argonaut_Decode_Parser_StreamDecoderABI2 = // TAST: Int
gopurs_runtime.Box(Data_Argonaut_Decode_Parser_StreamDecoderABI2)
var _Gopurs_Data_Argonaut_Decode_Parser_TextDecoderABI1 = // TAST: Int
gopurs_runtime.Box(Data_Argonaut_Decode_Parser_TextDecoderABI1)
