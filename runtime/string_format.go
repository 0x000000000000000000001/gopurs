package gopurs_runtime

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ============================================================================
// Direct Builder Formatters for Closed-Record Show & ASCII-Fast CU Length
// ============================================================================

func AppendShowInt(b *strings.Builder, n int64) {
	var buf [24]byte
	b.Write(strconv.AppendInt(buf[:0], n, 10))
}

func AppendShowBool(b *strings.Builder, v bool) {
	if v {
		b.WriteString("true")
	} else {
		b.WriteString("false")
	}
}

func AppendShowChar(b *strings.Builder, c string) {
	b.WriteByte('\'')
	b.WriteString(c)
	b.WriteByte('\'')
}

func AppendShowNumber(b *strings.Builder, n float64) {
	if n == 0 {
		b.WriteString("0.0")
		return
	}
	if math.IsNaN(n) {
		b.WriteString("NaN")
		return
	}
	if math.IsInf(n, 1) {
		b.WriteString("Infinity")
		return
	}
	if math.IsInf(n, -1) {
		b.WriteString("-Infinity")
		return
	}
	absN := math.Abs(n)
	var buf [32]byte
	if absN >= 1e21 || absN < 1e-6 {
		out := strconv.AppendFloat(buf[:0], n, 'e', -1, 64)
		idx := -1
		for i, c := range out {
			if c == 'e' {
				idx = i
				break
			}
		}
		b.Write(out[:idx+2])
		exp := out[idx+2:]
		for len(exp) > 0 && exp[0] == '0' {
			exp = exp[1:]
		}
		b.Write(exp)
		return
	}
	out := strconv.AppendFloat(buf[:0], n, 'f', -1, 64)
	hasDot := false
	for _, c := range out {
		if c == '.' {
			hasDot = true
			break
		}
	}
	b.Write(out)
	if !hasDot {
		b.WriteString(".0")
	}
}

func AppendShowString(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 0x20 && c < 0x7f) || c == '\n' || c == '\r' || c == '\t') {
			b.WriteString(strconv.Quote(s))
			return
		}
	}
	b.WriteByte('"')
	start := 0
	for i := 0; i < len(s); i++ {
		var esc byte
		switch s[i] {
		case '"':
			esc = '"'
		case '\\':
			esc = '\\'
		case '\n':
			esc = 'n'
		case '\r':
			esc = 'r'
		case '\t':
			esc = 't'
		default:
			continue
		}
		if i > start {
			b.WriteString(s[start:i])
		}
		b.WriteByte('\\')
		b.WriteByte(esc)
		start = i + 1
	}
	if start < len(s) {
		b.WriteString(s[start:])
	}
	b.WriteByte('"')
}

func StringLengthCU(s string) int64 {
	if stringInCachedASCII(s) || isASCIIPrefix(s, len(s)) {
		return int64(len(s))
	}
	if ci := lookupCUIndex(s); ci != nil {
		return ci.cuLen
	}
	return stringLengthCUSlow(s)
}

//go:noinline
func stringLengthCUSlow(s string) int64 {
	units := int64(0)
	for i := 0; i < len(s); {
		if s[i] < 0x80 {
			units++
			i++
			continue
		}
		if len(s)-i >= 3 && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			units++
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xffff {
			units += 2
		} else {
			units++
		}
		i += size
	}
	return units
}

func ParseInt32(s string) (int64, bool) {
	n := len(s)
	if n == 0 {
		return 0, false
	}
	i := 0
	neg := false
	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	if i >= n {
		return 0, false
	}
	var acc uint64
	for ; i < n; i++ {
		d := s[i] - '0'
		if d > 9 {
			return 0, false
		}
		acc = acc*10 + uint64(d)
		if acc > 2147483648 {
			return 0, false
		}
	}
	if neg {
		if acc > 2147483648 {
			return 0, false
		}
		return -int64(acc), true
	}
	if acc > 2147483647 {
		return 0, false
	}
	return int64(acc), true
}

func ParseInt32Radix(radix int64, s string) (int64, bool) {
	if radix == 10 {
		return ParseInt32(s)
	}
	if radix < 2 || radix > 36 || len(s) == 0 {
		return 0, false
	}
	v, err := strconv.ParseInt(s, int(radix), 32)
	if err != nil {
		return 0, false
	}
	return v, true
}

var pow10Exact = [23]float64{
	1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10,
	1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
}

func ParseNumber(s string) (float64, bool) {
	n := len(s)
	if n == 0 {
		return 0, false
	}
	i := 0
	neg := false
	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	if i >= n {
		return 0, false
	}
	// Quick invalid first character rejection (avoids strconv.NumError heap alloc)
	c0 := s[i]
	if (c0 < '0' || c0 > '9') && c0 != '.' {
		return 0, false
	}

	var mant uint64
	sigDigits := 0
	totalDigits := 0
	fracDigits := 0
	seenDot := false
	exact := true

	for i < n {
		c := s[i]
		if c >= '0' && c <= '9' {
			totalDigits++
			d := uint64(c - '0')
			if sigDigits > 0 || d != 0 {
				sigDigits++
				if sigDigits <= 15 {
					mant = mant*10 + d
				} else {
					exact = false
				}
			}
			if seenDot {
				if sigDigits <= 15 {
					fracDigits++
				} else {
					exact = false
				}
			}
			i++
		} else if c == '.' && !seenDot {
			seenDot = true
			i++
		} else {
			break
		}
	}

	if totalDigits == 0 {
		return 0, false
	}

	expVal := 0
	if i < n && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNeg := false
		if i < n && (s[i] == '-' || s[i] == '+') {
			expNeg = s[i] == '-'
			i++
		}
		if i >= n || s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		for i < n && s[i] >= '0' && s[i] <= '9' {
			if expVal < 10000 {
				expVal = expVal*10 + int(s[i]-'0')
			}
			i++
		}
		if expNeg {
			expVal = -expVal
		}
	}

	if i != n {
		return 0, false
	}

	if exact {
		if mant == 0 {
			if neg {
				return math.Copysign(0, -1), true
			}
			return 0, true
		}
		exp10 := expVal - fracDigits
		if exp10 >= 0 && exp10 <= 22 {
			v := float64(mant) * pow10Exact[exp10]
			if neg {
				v = -v
			}
			return v, true
		}
		if exp10 < 0 && exp10 >= -22 {
			v := float64(mant) / pow10Exact[-exp10]
			if neg {
				v = -v
			}
			return v, true
		}
	}

	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}
