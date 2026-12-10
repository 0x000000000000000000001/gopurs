package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
)

var hexUnitsPattern = regexp.MustCompile(`^([0-9a-f]{4})*$`)
var floatPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)
var integerPattern = regexp.MustCompile(`^(0|-?[1-9][0-9]*)$`)
var tagPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_./-]*$`)

// Lossless wire values have explicit, stable tags. Strings are UTF-16 code units
// (including isolated surrogates); Numbers are IEEE-754 bits, preserving -0/NaN.
// Domain codecs must additionally validate their named constructors before use.
// Accepts both compact GW2 binary-ASCII wire artifacts and legacy JSON v1 wire.
func validateWire(data []byte) error {
	if len(data) >= 4 && data[0] == 'G' && data[1] == 'W' && data[2] == '2' && data[3] == '\n' {
		return validateWireV2(data)
	}
	p := wireParser{b: data}
	ok, syntaxErr := p.value(0)
	if syntaxErr {
		return validateWireSlow(data)
	}
	if !ok {
		// Distinguish invalid JSON from valid JSON with bad wire shape.
		if !json.Valid(data) {
			return validateWireSlow(data)
		}
		return fmt.Errorf("wire-shape")
	}
	p.skipWS()
	if p.i != len(p.b) {
		return validateWireSlow(data)
	}
	return nil
}

var gw2DecodeTable = func() [128]int8 {
	var t [128]int8
	for i := range t {
		t[i] = -1
	}
	const alpha = "!#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[]^_`abcdefghijklmnopqrstuvwxyz{|}~"
	for i := 0; i < len(alpha); i++ {
		t[alpha[i]] = int8(i)
	}
	return t
}()

func validateWireV2(data []byte) error {
	pos := 4
	n := len(data)
	readUVarint := func() (uint32, bool) {
		var val uint64
		var mult uint64 = 1
		digits := 0
		for {
			if pos >= n {
				return 0, false
			}
			b := data[pos]
			pos++
			if b >= 128 {
				return 0, false
			}
			d := gw2DecodeTable[b]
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
		return fmt.Errorf("wire-v2-strings")
	}
	type span struct{ start, end int }
	strSpans := make([]span, numStrings)
	for s := 0; s < numStrings; s++ {
		if pos >= n {
			return fmt.Errorf("wire-v2-string-tag")
		}
		tag := data[pos]
		pos++
		switch tag {
		case 'a':
			length, ok := readCount()
			if !ok || pos+length > n {
				return fmt.Errorf("wire-v2-ascii-len")
			}
			for j := 0; j < length; j++ {
				b := data[pos+j]
				if b < 0x20 || b > 0x7e {
					return fmt.Errorf("wire-v2-ascii-byte")
				}
			}
			strSpans[s] = span{pos, pos + length}
			pos += length
		case 'h':
			units, ok := readCount()
			if !ok || units > (n-pos)/4 {
				return fmt.Errorf("wire-v2-hex-len")
			}
			allPrintableASCII := true
			for j := 0; j < units; j++ {
				var u uint16
				for k := 0; k < 4; k++ {
					b := data[pos+j*4+k]
					var nibble uint16
					switch {
					case b >= '0' && b <= '9':
						nibble = uint16(b - '0')
					case b >= 'a' && b <= 'f':
						nibble = uint16(b-'a') + 10
					default:
						return fmt.Errorf("wire-v2-hex-char")
					}
					u = (u << 4) | nibble
				}
				if u < 0x20 || u > 0x7e {
					allPrintableASCII = false
				}
			}
			if allPrintableASCII {
				return fmt.Errorf("wire-v2-hex-noncanonical")
			}
			strSpans[s] = span{pos, pos + units*4}
			pos += units * 4
		default:
			return fmt.Errorf("wire-v2-string-kind")
		}
	}
	numNodes, ok := readCount()
	if !ok {
		return fmt.Errorf("wire-v2-nodes")
	}
	var recFields []int
	for i := 0; i < numNodes; i++ {
		if pos >= n {
			return fmt.Errorf("wire-v2-node-tag")
		}
		tag := data[pos]
		pos++
		switch tag {
		case 'U', 'F', 'T':
		case 'I':
			if _, ok := readUVarint(); !ok {
				return fmt.Errorf("wire-v2-int")
			}
		case 'N':
			if pos+16 > n {
				return fmt.Errorf("wire-v2-num-len")
			}
			for j := 0; j < 16; j++ {
				b := data[pos+j]
				if !((b >= '0' && b <= '9') || (b >= 'a' && b <= 'f')) {
					return fmt.Errorf("wire-v2-num-hex")
				}
			}
			pos += 16
		case 'S':
			idx, ok := readCount()
			if !ok || idx >= numStrings {
				return fmt.Errorf("wire-v2-str-ref")
			}
		case 'A':
			count, ok := readCount()
			if !ok {
				return fmt.Errorf("wire-v2-arr-len")
			}
			for j := 0; j < count; j++ {
				ref, ok := readCount()
				if !ok || ref >= i {
					return fmt.Errorf("wire-v2-arr-ref")
				}
			}
		case 'C':
			tagIdx, ok := readCount()
			if !ok || tagIdx >= numStrings {
				return fmt.Errorf("wire-v2-ctor-tag")
			}
			if strSpans[tagIdx].start == strSpans[tagIdx].end {
				return fmt.Errorf("wire-v2-ctor-empty-tag")
			}
			count, ok := readCount()
			if !ok {
				return fmt.Errorf("wire-v2-ctor-arity")
			}
			for j := 0; j < count; j++ {
				ref, ok := readCount()
				if !ok || ref >= i {
					return fmt.Errorf("wire-v2-ctor-ref")
				}
			}
		case 'R':
			count, ok := readCount()
			if !ok {
				return fmt.Errorf("wire-v2-rec-len")
			}
			recFields = recFields[:0]
			for j := 0; j < count; j++ {
				fieldIdx, ok := readCount()
				if !ok || fieldIdx >= numStrings {
					return fmt.Errorf("wire-v2-rec-field")
				}
				sp := strSpans[fieldIdx]
				for _, prev := range recFields {
					if prev == fieldIdx || (prev >= 0 && bytes.Equal(data[strSpans[prev].start:strSpans[prev].end], data[sp.start:sp.end])) {
						return fmt.Errorf("wire-v2-rec-dup-field")
					}
				}
				recFields = append(recFields, fieldIdx)
				ref, ok := readCount()
				if !ok || ref >= i {
					return fmt.Errorf("wire-v2-rec-ref")
				}
			}
		default:
			return fmt.Errorf("wire-v2-node-kind")
		}
	}
	numTypes, ok := readCount()
	if !ok {
		return fmt.Errorf("wire-v2-types")
	}
	for t := 0; t < numTypes; t++ {
		ref, ok := readCount()
		if !ok || ref >= numNodes {
			return fmt.Errorf("wire-v2-type-ref")
		}
	}
	rootRef, ok := readCount()
	if !ok || rootRef >= numNodes || pos != n {
		return fmt.Errorf("wire-v2-root")
	}
	return nil
}

type wireParser struct {
	b []byte
	i int
}

func (p *wireParser) skipWS() {
	for p.i < len(p.b) {
		switch p.b[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

// readSimpleString reads a JSON string without escapes as a zero-copy byte slice.
// Returns (slice, ok, hasEscapeOrSyntaxErr).
func (p *wireParser) readSimpleString() ([]byte, bool, bool) {
	p.skipWS()
	if p.i >= len(p.b) || p.b[p.i] != '"' {
		return nil, false, false
	}
	p.i++
	start := p.i
	for p.i < len(p.b) {
		c := p.b[p.i]
		if c == '"' {
			s := p.b[start:p.i]
			p.i++
			return s, true, false
		}
		if c == '\\' || c < 0x20 || c >= 0x80 {
			return nil, false, true
		}
		p.i++
	}
	return nil, false, true
}

func isLowerHexBytes(s []byte) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func isHexUnitsBytes(s []byte) bool {
	return len(s)%4 == 0 && isLowerHexBytes(s)
}

func isIntegerBytes(s []byte) bool {
	if len(s) == 0 {
		return false
	}
	if len(s) == 1 && s[0] == '0' {
		return true
	}
	i := 0
	if s[0] == '-' {
		i = 1
		if len(s) < 2 {
			return false
		}
	}
	if s[i] < '1' || s[i] > '9' {
		return false
	}
	for j := i + 1; j < len(s); j++ {
		if s[j] < '0' || s[j] > '9' {
			return false
		}
	}
	_, err := strconv.ParseInt(string(s), 10, 64)
	return err == nil
}

func isTagBytes(s []byte) bool {
	if len(s) == 0 {
		return false
	}
	c0 := s[0]
	if !((c0 >= 'A' && c0 <= 'Z') || (c0 >= 'a' && c0 <= 'z')) {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '.' || c == '/' || c == '-') {
			return false
		}
	}
	return true
}

func (p *wireParser) expectByte(ch byte) bool {
	p.skipWS()
	if p.i < len(p.b) && p.b[p.i] == ch {
		p.i++
		return true
	}
	return false
}

func (p *wireParser) value(depth int) (bool, bool) {
	if depth > 4096 {
		return false, false
	}
	if !p.expectByte('[') {
		return false, false
	}
	tag, ok, esc := p.readSimpleString()
	if esc {
		return false, true
	}
	if !ok {
		return false, false
	}
	switch string(tag) {
	case "unit":
		return p.expectByte(']'), false
	case "boolean":
		if !p.expectByte(',') {
			return false, false
		}
		p.skipWS()
		if p.i+4 <= len(p.b) && string(p.b[p.i:p.i+4]) == "true" {
			p.i += 4
		} else if p.i+5 <= len(p.b) && string(p.b[p.i:p.i+5]) == "false" {
			p.i += 5
		} else {
			return false, false
		}
		return p.expectByte(']'), false
	case "int":
		if !p.expectByte(',') {
			return false, false
		}
		s, ok, esc := p.readSimpleString()
		if esc {
			return false, true
		}
		if !ok || !isIntegerBytes(s) {
			return false, false
		}
		return p.expectByte(']'), false
	case "number":
		if !p.expectByte(',') {
			return false, false
		}
		s, ok, esc := p.readSimpleString()
		if esc {
			return false, true
		}
		if !ok || len(s) != 16 || !isLowerHexBytes(s) {
			return false, false
		}
		return p.expectByte(']'), false
	case "string":
		if !p.expectByte(',') {
			return false, false
		}
		s, ok, esc := p.readSimpleString()
		if esc {
			return false, true
		}
		if !ok || !isHexUnitsBytes(s) {
			return false, false
		}
		return p.expectByte(']'), false
	case "array", "ctor":
		if !p.expectByte(',') {
			return false, false
		}
		if string(tag) == "ctor" {
			name, ok, esc := p.readSimpleString()
			if esc {
				return false, true
			}
			if !ok || !isTagBytes(name) || !p.expectByte(',') {
				return false, false
			}
		}
		if !p.expectByte('[') {
			return false, false
		}
		p.skipWS()
		if p.i < len(p.b) && p.b[p.i] == ']' {
			p.i++
			return p.expectByte(']'), false
		}
		for {
			itemOk, itemEsc := p.value(depth + 1)
			if itemEsc {
				return false, true
			}
			if !itemOk {
				return false, false
			}
			p.skipWS()
			if p.i >= len(p.b) {
				return false, false
			}
			if p.b[p.i] == ',' {
				p.i++
				continue
			}
			if p.b[p.i] == ']' {
				p.i++
				break
			}
			return false, false
		}
		return p.expectByte(']'), false
	case "record":
		if !p.expectByte(',') || !p.expectByte('[') {
			return false, false
		}
		p.skipWS()
		if p.i < len(p.b) && p.b[p.i] == ']' {
			p.i++
			return p.expectByte(']'), false
		}
		var last []byte
		first := true
		for {
			if !p.expectByte('[') {
				return false, false
			}
			key, ok, esc := p.readSimpleString()
			if esc {
				return false, true
			}
			if !ok || !isHexUnitsBytes(key) || (!first && string(key) <= string(last)) || !p.expectByte(',') {
				return false, false
			}
			valOk, valEsc := p.value(depth + 1)
			if valEsc {
				return false, true
			}
			if !valOk || !p.expectByte(']') {
				return false, false
			}
			first = false
			last = key
			p.skipWS()
			if p.i >= len(p.b) {
				return false, false
			}
			if p.b[p.i] == ',' {
				p.i++
				continue
			}
			if p.b[p.i] == ']' {
				p.i++
				break
			}
			return false, false
		}
		return p.expectByte(']'), false
	}
	return false, false
}

func validateWireSlow(data []byte) error {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("wire-json: %w", err)
	}
	var check func(any, int) bool
	check = func(v any, depth int) bool {
		if depth > 4096 {
			return false
		}
		a, ok := v.([]any)
		if !ok || len(a) == 0 {
			return false
		}
		tag, ok := a[0].(string)
		if !ok {
			return false
		}
		str := func(i int) string { s, _ := a[i].(string); return s }
		switch tag {
		case "unit":
			return len(a) == 1
		case "boolean":
			if len(a) != 2 {
				return false
			}
			_, ok := a[1].(bool)
			return ok
		case "int":
			if len(a) != 2 || !integerPattern.MatchString(str(1)) {
				return false
			}
			_, err := strconv.ParseInt(str(1), 10, 64)
			return err == nil
		case "number":
			return len(a) == 2 && floatPattern.MatchString(str(1))
		case "string":
			if len(a) != 2 {
				return false
			}
			s, ok := a[1].(string)
			return ok && hexUnitsPattern.MatchString(s)
		case "array", "ctor":
			i := 1
			if tag == "ctor" {
				if len(a) != 3 || !tagPattern.MatchString(str(1)) {
					return false
				}
				i = 2
			} else if len(a) != 2 {
				return false
			}
			items, ok := a[i].([]any)
			if !ok {
				return false
			}
			for _, item := range items {
				if !check(item, depth+1) {
					return false
				}
			}
			return true
		case "record":
			if len(a) != 2 {
				return false
			}
			items, ok := a[1].([]any)
			if !ok {
				return false
			}
			last := ""
			first := true
			for _, item := range items {
				pair, ok := item.([]any)
				if !ok || len(pair) != 2 {
					return false
				}
				key, ok := pair[0].(string)
				if !ok || !hexUnitsPattern.MatchString(key) || (!first && key <= last) || !check(pair[1], depth+1) {
					return false
				}
				first = false
				last = key
			}
			return true
		}
		return false
	}
	if !check(value, 0) {
		return fmt.Errorf("wire-shape")
	}
	return nil
}
