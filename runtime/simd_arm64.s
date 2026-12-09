//go:build arm64 && go1.27

#include "textflag.h"

// func sumInt32Asm(ptr *int32, n int) int32
// Wrapping int32 sum using 128-bit NEON vector additions (32 int32s / 128 B per iteration).
TEXT ·sumInt32Asm(SB), NOSPLIT, $0-20
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	VEOR	V0.B16, V0.B16, V0.B16
	SUBS	$32, R1, R1
	BLT	sum_restore32

	VEOR	V1.B16, V1.B16, V1.B16
	VEOR	V2.B16, V2.B16, V2.B16
	VEOR	V3.B16, V3.B16, V3.B16
	VEOR	V16.B16, V16.B16, V16.B16
	VEOR	V17.B16, V17.B16, V17.B16
	VEOR	V18.B16, V18.B16, V18.B16
	VEOR	V19.B16, V19.B16, V19.B16

sum_loop32:
	VLD1.P	64(R0), [V4.S4, V5.S4, V6.S4, V7.S4]
	VLD1.P	64(R0), [V20.S4, V21.S4, V22.S4, V23.S4]
	VADD	V4.S4, V0.S4, V0.S4
	VADD	V5.S4, V1.S4, V1.S4
	VADD	V6.S4, V2.S4, V2.S4
	VADD	V7.S4, V3.S4, V3.S4
	VADD	V20.S4, V16.S4, V16.S4
	VADD	V21.S4, V17.S4, V17.S4
	VADD	V22.S4, V18.S4, V18.S4
	VADD	V23.S4, V19.S4, V19.S4
	SUBS	$32, R1, R1
	BGE	sum_loop32

	VADD	V16.S4, V0.S4, V0.S4
	VADD	V17.S4, V1.S4, V1.S4
	VADD	V18.S4, V2.S4, V2.S4
	VADD	V19.S4, V3.S4, V3.S4
	VADD	V1.S4, V0.S4, V0.S4
	VADD	V3.S4, V2.S4, V2.S4
	VADD	V2.S4, V0.S4, V0.S4

sum_restore32:
	ADD	$32, R1
	CMP	$16, R1
	BLT	sum_tail4_check

	VLD1.P	64(R0), [V4.S4, V5.S4, V6.S4, V7.S4]
	VADD	V4.S4, V0.S4, V0.S4
	VADD	V5.S4, V6.S4, V5.S4
	VADD	V7.S4, V0.S4, V0.S4
	VADD	V5.S4, V0.S4, V0.S4
	SUB	$16, R1

sum_tail4_check:
	CMP	$4, R1
	BLT	sum_reduce

sum_loop4:
	VLD1.P	16(R0), [V4.S4]
	VADD	V4.S4, V0.S4, V0.S4
	SUB	$4, R1
	CMP	$4, R1
	BGE	sum_loop4

sum_reduce:
	VMOV	V0.S[0], R2
	VMOV	V0.S[1], R3
	VMOV	V0.S[2], R4
	VMOV	V0.S[3], R5
	ADDW	R3, R2, R2
	ADDW	R5, R4, R4
	ADDW	R4, R2, R2

sum_tail1:
	CBZ	R1, sum_done
	MOVW.P	4(R0), R4
	ADDW	R4, R2, R2
	SUB	$1, R1
	B	sum_tail1

sum_done:
	MOVW	R2, ret+16(FP)
	RET

// func isNonIncreasingInt32Asm(ptr *int32, n int) bool
// Returns true iff xs[i] >= xs[i+1] for all 0 <= i < n-1.
TEXT ·isNonIncreasingInt32Asm(SB), NOSPLIT, $0-17
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	CMP	$2, R1
	BLT	ni_true

	MOVW	(R0), R2
	MOVW	4(R0), R3
	CMPW	R2, R3
	BGT	ni_false

	CMP	$20, R1
	BLT	ni_scalar_from_1

	MOVW	8(R0), R4
	CMPW	R3, R4
	BGT	ni_false
	MOVW	12(R0), R5
	CMPW	R4, R5
	BGT	ni_false

	VLD1.P	16(R0), [V0.S4]
	SUB	$4, R1
	VEOR	V17.B16, V17.B16, V17.B16

	CMP	$64, R1
	BLT	ni_check16

ni_loop64:
	MOVD	$4, R6
ni_loop16_in64:
	VLD1.P	64(R0), [V1.S4, V2.S4, V3.S4, V4.S4]
	VEXT	$4, V1.B16, V0.B16, V5.B16
	VEXT	$4, V2.B16, V1.B16, V6.B16
	VEXT	$4, V3.B16, V2.B16, V7.B16
	VEXT	$4, V4.B16, V3.B16, V16.B16
	VCMGT	V0.S4, V5.S4, V5.S4
	VCMGT	V1.S4, V6.S4, V6.S4
	VCMGT	V2.S4, V7.S4, V7.S4
	VCMGT	V3.S4, V16.S4, V16.S4
	VORR	V5.B16, V6.B16, V5.B16
	VORR	V7.B16, V16.B16, V7.B16
	VORR	V5.B16, V7.B16, V5.B16
	VORR	V5.B16, V17.B16, V17.B16
	VORR	V4.B16, V4.B16, V0.B16
	SUBS	$1, R6, R6
	BNE	ni_loop16_in64
	VMOV	V17.D[0], R2
	VMOV	V17.D[1], R3
	ORR	R2, R3, R2
	CBNZ	R2, ni_false
	SUB	$64, R1
	CMP	$64, R1
	BGE	ni_loop64

ni_check16:
	CMP	$16, R1
	BLT	ni_tail_setup

ni_loop16:
	VLD1.P	64(R0), [V1.S4, V2.S4, V3.S4, V4.S4]
	VEXT	$4, V1.B16, V0.B16, V5.B16
	VEXT	$4, V2.B16, V1.B16, V6.B16
	VEXT	$4, V3.B16, V2.B16, V7.B16
	VEXT	$4, V4.B16, V3.B16, V16.B16
	VCMGT	V0.S4, V5.S4, V5.S4
	VCMGT	V1.S4, V6.S4, V6.S4
	VCMGT	V2.S4, V7.S4, V7.S4
	VCMGT	V3.S4, V16.S4, V16.S4
	VORR	V5.B16, V6.B16, V5.B16
	VORR	V7.B16, V16.B16, V7.B16
	VORR	V5.B16, V7.B16, V5.B16
	VORR	V5.B16, V17.B16, V17.B16
	VORR	V4.B16, V4.B16, V0.B16
	SUB	$16, R1
	CMP	$16, R1
	BGE	ni_loop16

	VMOV	V17.D[0], R2
	VMOV	V17.D[1], R3
	ORR	R2, R3, R2
	CBNZ	R2, ni_false

ni_tail_setup:
	SUB	$16, R0
	ADD	$4, R1
	MOVW.P	4(R0), R2
	SUB	$1, R1
	B	ni_scalar_loop

ni_scalar_from_1:
	MOVW	R3, R2
	ADD	$8, R0
	SUB	$2, R1

ni_scalar_loop:
	CBZ	R1, ni_true
	MOVW.P	4(R0), R3
	CMPW	R2, R3
	BGT	ni_false
	MOVW	R3, R2
	SUB	$1, R1
	B	ni_scalar_loop

ni_true:
	MOVD	$1, R2
	MOVB	R2, ret+16(FP)
	RET

ni_false:
	MOVB	ZR, ret+16(FP)
	RET

// func isNonDecreasingInt32Asm(ptr *int32, n int) bool
// Returns true iff xs[i] <= xs[i+1] for all 0 <= i < n-1.
TEXT ·isNonDecreasingInt32Asm(SB), NOSPLIT, $0-17
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	CMP	$2, R1
	BLT	nd_true

	MOVW	(R0), R2
	MOVW	4(R0), R3
	CMPW	R2, R3
	BLT	nd_false

	CMP	$20, R1
	BLT	nd_scalar_from_1

	MOVW	8(R0), R4
	CMPW	R3, R4
	BLT	nd_false
	MOVW	12(R0), R5
	CMPW	R4, R5
	BLT	nd_false

	VLD1.P	16(R0), [V0.S4]
	SUB	$4, R1
	VEOR	V17.B16, V17.B16, V17.B16

	CMP	$64, R1
	BLT	nd_check16

nd_loop64:
	MOVD	$4, R6
nd_loop16_in64:
	VLD1.P	64(R0), [V1.S4, V2.S4, V3.S4, V4.S4]
	VEXT	$4, V1.B16, V0.B16, V5.B16
	VEXT	$4, V2.B16, V1.B16, V6.B16
	VEXT	$4, V3.B16, V2.B16, V7.B16
	VEXT	$4, V4.B16, V3.B16, V16.B16
	VCMGT	V5.S4, V0.S4, V5.S4
	VCMGT	V6.S4, V1.S4, V6.S4
	VCMGT	V7.S4, V2.S4, V7.S4
	VCMGT	V16.S4, V3.S4, V16.S4
	VORR	V5.B16, V6.B16, V5.B16
	VORR	V7.B16, V16.B16, V7.B16
	VORR	V5.B16, V7.B16, V5.B16
	VORR	V5.B16, V17.B16, V17.B16
	VORR	V4.B16, V4.B16, V0.B16
	SUBS	$1, R6, R6
	BNE	nd_loop16_in64
	VMOV	V17.D[0], R2
	VMOV	V17.D[1], R3
	ORR	R2, R3, R2
	CBNZ	R2, nd_false
	SUB	$64, R1
	CMP	$64, R1
	BGE	nd_loop64

nd_check16:
	CMP	$16, R1
	BLT	nd_tail_setup

nd_loop16:
	VLD1.P	64(R0), [V1.S4, V2.S4, V3.S4, V4.S4]
	VEXT	$4, V1.B16, V0.B16, V5.B16
	VEXT	$4, V2.B16, V1.B16, V6.B16
	VEXT	$4, V3.B16, V2.B16, V7.B16
	VEXT	$4, V4.B16, V3.B16, V16.B16
	VCMGT	V5.S4, V0.S4, V5.S4
	VCMGT	V6.S4, V1.S4, V6.S4
	VCMGT	V7.S4, V2.S4, V7.S4
	VCMGT	V16.S4, V3.S4, V16.S4
	VORR	V5.B16, V6.B16, V5.B16
	VORR	V7.B16, V16.B16, V7.B16
	VORR	V5.B16, V7.B16, V5.B16
	VORR	V5.B16, V17.B16, V17.B16
	VORR	V4.B16, V4.B16, V0.B16
	SUB	$16, R1
	CMP	$16, R1
	BGE	nd_loop16

	VMOV	V17.D[0], R2
	VMOV	V17.D[1], R3
	ORR	R2, R3, R2
	CBNZ	R2, nd_false

nd_tail_setup:
	SUB	$16, R0
	ADD	$4, R1
	MOVW.P	4(R0), R2
	SUB	$1, R1
	B	nd_scalar_loop

nd_scalar_from_1:
	MOVW	R3, R2
	ADD	$8, R0
	SUB	$2, R1

nd_scalar_loop:
	CBZ	R1, nd_true
	MOVW.P	4(R0), R3
	CMPW	R2, R3
	BLT	nd_false
	MOVW	R3, R2
	SUB	$1, R1
	B	nd_scalar_loop

nd_true:
	MOVD	$1, R2
	MOVB	R2, ret+16(FP)
	RET

nd_false:
	MOVB	ZR, ret+16(FP)
	RET

// func indexOfInt32Asm(ptr *int32, n int, target int32) int
// Returns the lowest index i in [0, n) with ptr[i] == target, or -1.
TEXT ·indexOfInt32Asm(SB), NOSPLIT, $0-32
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVW	target+16(FP), R2

	MOVD	R0, R10
	VDUP	R2, V0.S4

	CMP	$16, R1
	BLT	io_tail4_check

io_loop16:
	VLD1.P	64(R0), [V1.S4, V2.S4, V3.S4, V4.S4]
	VCMEQ	V0.S4, V1.S4, V1.S4
	VCMEQ	V0.S4, V2.S4, V2.S4
	VCMEQ	V0.S4, V3.S4, V3.S4
	VCMEQ	V0.S4, V4.S4, V4.S4
	VORR	V2.B16, V1.B16, V1.B16
	VORR	V4.B16, V3.B16, V3.B16
	VORR	V3.B16, V1.B16, V1.B16
	VMOV	V1.D[0], R3
	VMOV	V1.D[1], R4
	ORR	R3, R4, R3
	CBNZ	R3, io_hit16
	SUB	$16, R1
	CMP	$16, R1
	BGE	io_loop16

io_tail4_check:
	CMP	$4, R1
	BLT	io_tail1

io_loop4:
	VLD1.P	16(R0), [V1.S4]
	VCMEQ	V0.S4, V1.S4, V1.S4
	VMOV	V1.D[0], R3
	VMOV	V1.D[1], R4
	ORR	R3, R4, R3
	CBNZ	R3, io_hit4
	SUB	$4, R1
	CMP	$4, R1
	BGE	io_loop4

io_tail1:
	CBZ	R1, io_miss
	MOVW.P	4(R0), R3
	CMPW	R2, R3
	BEQ	io_found
	SUB	$1, R1
	B	io_tail1

io_hit16:
	SUB	$64, R0
io_scan:
	MOVW.P	4(R0), R3
	CMPW	R2, R3
	BNE	io_scan
	B	io_found

io_hit4:
	SUB	$16, R0
	B	io_scan

io_found:
	SUB	$4, R0
	SUB	R10, R0, R0
	LSR	$2, R0, R0
	MOVD	R0, ret+24(FP)
	RET

io_miss:
	MOVD	$-1, R0
	MOVD	R0, ret+24(FP)
	RET

// Contiguous 128-byte constant block for 16-byte NEON RFC 3629 UTF-8 validation:
//   +0:   0xBF   +16:  0xDF   +32:  0xEF   +48:  0xC0   +64:  0x0F
//   +80:  p1_hi  +96:  p1_lo  +112: cur_hi
DATA utf8_consts<>+0(SB)/8, $0xbfbfbfbfbfbfbfbf
DATA utf8_consts<>+8(SB)/8, $0xbfbfbfbfbfbfbfbf
DATA utf8_consts<>+16(SB)/8, $0xdfdfdfdfdfdfdfdf
DATA utf8_consts<>+24(SB)/8, $0xdfdfdfdfdfdfdfdf
DATA utf8_consts<>+32(SB)/8, $0xefefefefefefefef
DATA utf8_consts<>+40(SB)/8, $0xefefefefefefefef
DATA utf8_consts<>+48(SB)/8, $0xc0c0c0c0c0c0c0c0
DATA utf8_consts<>+56(SB)/8, $0xc0c0c0c0c0c0c0c0
DATA utf8_consts<>+64(SB)/8, $0x0f0f0f0f0f0f0f0f
DATA utf8_consts<>+72(SB)/8, $0x0f0f0f0f0f0f0f0f
DATA utf8_consts<>+80(SB)/8, $0x0000000000000000
DATA utf8_consts<>+88(SB)/8, $0x5806002000000000
DATA utf8_consts<>+96(SB)/8, $0x404040100000202a
DATA utf8_consts<>+104(SB)/8, $0x4040444040404040
DATA utf8_consts<>+112(SB)/8, $0x6060606060606060
DATA utf8_consts<>+120(SB)/8, $0x606060607474726a
GLOBL utf8_consts<>(SB), RODATA, $128

// func countUTF8Asm(ptr *byte, n int) (count int64, consumed int)
// Validates RFC 3629 UTF-8 (bailing on surrogates 0xED 0xA0..0xBF or invalid
// bytes) in 16-byte NEON chunks (with a 64-byte pure-ASCII fast path) and
// returns (non-continuation count, bytes consumed).
TEXT ·countUTF8Asm(SB), NOSPLIT, $0-32
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	MOVD	$0, R2		// total count
	MOVD	$0, R3		// total consumed

	CMP	$64, R1
	BLT	u8c_utf8_setup

	MOVD	$0x8080808080808080, R9
	VLD1	(R0), [V1.B16, V2.B16, V3.B16, V4.B16]
	VORR	V2.B16, V1.B16, V5.B16
	VORR	V4.B16, V3.B16, V6.B16
	VORR	V6.B16, V5.B16, V5.B16
	VMOV	V5.D[0], R4
	VMOV	V5.D[1], R7
	ORR	R4, R7, R4
	TST	R9, R4
	BNE	u8c_utf8_setup

u8c_ascii_block:
	LSR	$6, R1, R5
	CBZ	R5, u8c_utf8_setup
	CMP	$256, R5
	BLE	u8c_ascii_start
	MOVD	$256, R5

u8c_ascii_start:
	MOVD	R0, R10
	MOVD	R5, R6
	VEOR	V28.B16, V28.B16, V28.B16

u8c_ascii_loop:
	VLD1.P	64(R0), [V1.B16, V2.B16, V3.B16, V4.B16]
	VORR	V2.B16, V1.B16, V5.B16
	VORR	V4.B16, V3.B16, V6.B16
	VORR	V6.B16, V5.B16, V5.B16
	VORR	V5.B16, V28.B16, V28.B16
	SUBS	$1, R5, R5
	BNE	u8c_ascii_loop

	VMOV	V28.D[0], R4
	VMOV	V28.D[1], R7
	ORR	R4, R7, R4
	TST	R9, R4
	BNE	u8c_ascii_bail

	LSL	$6, R6, R7
	ADD	R7, R2, R2
	ADD	R7, R3, R3
	SUB	R7, R1, R1
	B	u8c_ascii_block

u8c_ascii_bail:
	MOVD	R10, R0

u8c_utf8_setup:
	CMP	$16, R1
	BLT	u8c_done

	MOVD	$utf8_consts<>(SB), R4
	VLD1.P	48(R4), [V16.B16, V17.B16, V18.B16]
	VLD1.P	32(R4), [V20.B16, V21.B16]
	VLD1	(R4), [V22.B16, V23.B16, V24.B16]

	VEOR	V0.B16, V0.B16, V0.B16		// prev = 0
	VEOR	V26.B16, V26.B16, V26.B16	// prev_hi = 0

u8c_block:
	MOVD	R1, R5
	LSR	$5, R5			// pairs of 16 bytes (32 bytes/iter)
	CBZ	R5, u8c_check16
	CMP	$120, R5
	BLE	u8c_block_start
	MOVD	$120, R5

u8c_block_start:
	MOVD	R5, R6
	VEOR	V29.B16, V29.B16, V29.B16	// errAcc
	VEOR	V30.B16, V30.B16, V30.B16	// contAcc

u8c_loop32:
	// Chunk A: cur = V1, prev = V0, prev_hi = V26
	VLD1.P	16(R0), [V1.B16]
	VUSHR	$4, V1.B16, V10.B16

	VEXT	$15, V1.B16, V0.B16, V2.B16
	VEXT	$14, V1.B16, V0.B16, V3.B16
	VEXT	$13, V1.B16, V0.B16, V4.B16
	VEXT	$15, V10.B16, V26.B16, V11.B16

	VCMGT	V1.B16, V20.B16, V5.B16
	VSUB	V5.B16, V30.B16, V30.B16

	VCMHI	V16.B16, V2.B16, V6.B16
	VCMHI	V17.B16, V3.B16, V7.B16
	VCMHI	V18.B16, V4.B16, V8.B16
	VORR	V7.B16, V6.B16, V6.B16
	VORR	V8.B16, V6.B16, V6.B16
	VEOR	V5.B16, V6.B16, V6.B16

	VAND	V21.B16, V2.B16, V12.B16
	VTBL	V11.B16, [V22.B16], V7.B16
	VTBL	V12.B16, [V23.B16], V8.B16
	VTBL	V10.B16, [V24.B16], V9.B16
	VAND	V8.B16, V7.B16, V7.B16
	VAND	V9.B16, V7.B16, V7.B16
	VORR	V7.B16, V6.B16, V6.B16
	VORR	V6.B16, V29.B16, V29.B16

	// Chunk B: cur = V0 (becomes next prev), cur_hi = V26 (becomes next prev_hi)
	VLD1.P	16(R0), [V0.B16]
	VUSHR	$4, V0.B16, V26.B16

	VEXT	$15, V0.B16, V1.B16, V2.B16
	VEXT	$14, V0.B16, V1.B16, V3.B16
	VEXT	$13, V0.B16, V1.B16, V4.B16
	VEXT	$15, V26.B16, V10.B16, V11.B16

	VCMGT	V0.B16, V20.B16, V5.B16
	VSUB	V5.B16, V30.B16, V30.B16

	VCMHI	V16.B16, V2.B16, V6.B16
	VCMHI	V17.B16, V3.B16, V7.B16
	VCMHI	V18.B16, V4.B16, V8.B16
	VORR	V7.B16, V6.B16, V6.B16
	VORR	V8.B16, V6.B16, V6.B16
	VEOR	V5.B16, V6.B16, V6.B16

	VAND	V21.B16, V2.B16, V12.B16
	VTBL	V11.B16, [V22.B16], V7.B16
	VTBL	V12.B16, [V23.B16], V8.B16
	VTBL	V26.B16, [V24.B16], V9.B16
	VAND	V8.B16, V7.B16, V7.B16
	VAND	V9.B16, V7.B16, V7.B16
	VORR	V7.B16, V6.B16, V6.B16
	VORR	V6.B16, V29.B16, V29.B16

	SUBS	$1, R5, R5
	BNE	u8c_loop32

	VMOV	V29.D[0], R4
	VMOV	V29.D[1], R7
	ORR	R4, R7, R4
	CBNZ	R4, u8c_done

	VUADDLV	V30.B16, V7
	VMOV	V7.H[0], R4

	LSL	$5, R6, R7
	SUB	R4, R7, R4
	ADD	R4, R2, R2
	ADD	R7, R3, R3
	SUB	R7, R1, R1
	B	u8c_block

u8c_check16:
	CMP	$16, R1
	BLT	u8c_done

	VLD1.P	16(R0), [V1.B16]
	VUSHR	$4, V1.B16, V10.B16

	VEXT	$15, V1.B16, V0.B16, V2.B16
	VEXT	$14, V1.B16, V0.B16, V3.B16
	VEXT	$13, V1.B16, V0.B16, V4.B16
	VEXT	$15, V10.B16, V26.B16, V11.B16

	VCMGT	V1.B16, V20.B16, V5.B16
	VEOR	V30.B16, V30.B16, V30.B16
	VSUB	V5.B16, V30.B16, V30.B16

	VCMHI	V16.B16, V2.B16, V6.B16
	VCMHI	V17.B16, V3.B16, V7.B16
	VCMHI	V18.B16, V4.B16, V8.B16
	VORR	V7.B16, V6.B16, V6.B16
	VORR	V8.B16, V6.B16, V6.B16
	VEOR	V5.B16, V6.B16, V6.B16

	VAND	V21.B16, V2.B16, V12.B16
	VTBL	V11.B16, [V22.B16], V7.B16
	VTBL	V12.B16, [V23.B16], V8.B16
	VTBL	V10.B16, [V24.B16], V9.B16
	VAND	V8.B16, V7.B16, V7.B16
	VAND	V9.B16, V7.B16, V7.B16
	VORR	V7.B16, V6.B16, V6.B16

	VMOV	V6.D[0], R4
	VMOV	V6.D[1], R7
	ORR	R4, R7, R4
	CBNZ	R4, u8c_done

	VUADDLV	V30.B16, V7
	VMOV	V7.H[0], R4
	MOVD	$16, R7
	SUB	R4, R7, R4
	ADD	R4, R2, R2
	ADD	$16, R3, R3

u8c_done:
	MOVD	R2, count+16(FP)
	MOVD	R3, consumed+24(FP)
	RET

// func indexByteASCIIAsm(ptr *byte, n int, c byte) (idx int, prefixASCII bool)
// Single-pass 64-byte/iter NEON byte search that simultaneously checks whether
// all bytes strictly before the match index are pure ASCII (< 0x80).
TEXT ·indexByteASCIIAsm(SB), NOSPLIT, $0-33
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVBU	c+16(FP), R2

	MOVD	R0, R10
	VDUP	R2, V0.B16
	VEOR	V16.B16, V16.B16, V16.B16

	CMP	$64, R1
	BLT	iba_check16

iba_loop64:
	VLD1.P	64(R0), [V1.B16, V2.B16, V3.B16, V4.B16]
	VCMEQ	V0.B16, V1.B16, V5.B16
	VCMEQ	V0.B16, V2.B16, V6.B16
	VCMEQ	V0.B16, V3.B16, V7.B16
	VCMEQ	V0.B16, V4.B16, V8.B16
	VORR	V6.B16, V5.B16, V5.B16
	VORR	V8.B16, V7.B16, V7.B16
	VORR	V7.B16, V5.B16, V5.B16
	VMOV	V5.D[0], R3
	VMOV	V5.D[1], R4
	ORR	R3, R4, R3
	CBNZ	R3, iba_hit64
	VORR	V2.B16, V1.B16, V1.B16
	VORR	V4.B16, V3.B16, V3.B16
	VORR	V3.B16, V1.B16, V1.B16
	VORR	V1.B16, V16.B16, V16.B16
	SUB	$64, R1
	CMP	$64, R1
	BGE	iba_loop64

iba_check16:
	CMP	$16, R1
	BLT	iba_tail1

iba_loop16:
	VLD1.P	16(R0), [V1.B16]
	VCMEQ	V0.B16, V1.B16, V5.B16
	VMOV	V5.D[0], R3
	VMOV	V5.D[1], R4
	ORR	R3, R4, R3
	CBNZ	R3, iba_hit16
	VORR	V1.B16, V16.B16, V16.B16
	SUB	$16, R1
	CMP	$16, R1
	BGE	iba_loop16

iba_tail1:
	MOVD	$0, R5
iba_tail1_loop:
	CBZ	R1, iba_miss
	MOVBU.P	1(R0), R3
	CMPW	R2, R3
	BEQ	iba_hit_done
	ORR	R3, R5, R5
	SUB	$1, R1
	B	iba_tail1_loop

iba_hit64:
	SUB	$64, R0
	MOVD	$0, R5
iba_hit64_scan:
	MOVBU.P	1(R0), R3
	CMPW	R2, R3
	BEQ	iba_hit_done
	ORR	R3, R5, R5
	B	iba_hit64_scan

iba_hit16:
	SUB	$16, R0
	MOVD	$0, R5
iba_hit16_scan:
	MOVBU.P	1(R0), R3
	CMPW	R2, R3
	BEQ	iba_hit_done
	ORR	R3, R5, R5
	B	iba_hit16_scan

iba_hit_done:
	SUB	$1, R0
	SUB	R10, R0, R0
	MOVD	R0, idx+24(FP)
	VMOV	V16.D[0], R3
	VMOV	V16.D[1], R4
	ORR	R3, R4, R3
	MOVD	$0x8080808080808080, R9
	TST	R9, R3
	BNE	iba_non_ascii
	TST	$0x80, R5
	BNE	iba_non_ascii
	MOVD	$1, R3
	MOVB	R3, prefixASCII+32(FP)
	RET

iba_non_ascii:
	MOVB	ZR, prefixASCII+32(FP)
	RET

iba_miss:
	MOVD	$-1, R0
	MOVD	R0, idx+24(FP)
	MOVB	ZR, prefixASCII+32(FP)
	RET

// func firstNonASCIIAsm(ptr *byte, n int) int
// Returns the byte offset of the first byte >= 0x80, or n if all bytes are ASCII.
TEXT ·firstNonASCIIAsm(SB), NOSPLIT, $0-24
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	MOVD	R0, R10
	MOVD	$0x8080808080808080, R9

	CMP	$64, R1
	BLT	fna_check16

fna_loop64:
	VLD1.P	64(R0), [V1.B16, V2.B16, V3.B16, V4.B16]
	VORR	V2.B16, V1.B16, V1.B16
	VORR	V4.B16, V3.B16, V3.B16
	VORR	V3.B16, V1.B16, V1.B16
	VMOV	V1.D[0], R3
	VMOV	V1.D[1], R4
	ORR	R3, R4, R3
	TST	R9, R3
	BNE	fna_hit64
	SUB	$64, R1
	CMP	$64, R1
	BGE	fna_loop64

fna_check16:
	CMP	$16, R1
	BLT	fna_tail1

fna_loop16:
	VLD1.P	16(R0), [V1.B16]
	VMOV	V1.D[0], R3
	VMOV	V1.D[1], R4
	ORR	R3, R4, R3
	TST	R9, R3
	BNE	fna_hit16
	SUB	$16, R1
	CMP	$16, R1
	BGE	fna_loop16

fna_tail1:
	CBZ	R1, fna_all_ascii
	MOVBU.P	1(R0), R3
	TST	$0x80, R3
	BNE	fna_found
	SUB	$1, R1
	B	fna_tail1

fna_hit64:
	SUB	$64, R0
fna_scan:
	MOVBU.P	1(R0), R3
	TST	$0x80, R3
	BEQ	fna_scan
	B	fna_found

fna_hit16:
	SUB	$16, R0
	B	fna_scan

fna_found:
	SUB	$1, R0
	SUB	R10, R0, R0
	MOVD	R0, ret+16(FP)
	RET

fna_all_ascii:
	SUB	R10, R0, R0
	MOVD	R0, ret+16(FP)
	RET

// func sumLowerASCIIAsm(ptr *byte, n int) (sum int64, ok bool)
// Computes sum of ASCII-lowercased bytes using 64-byte NEON chunks.
// Returns (0, false) if any byte >= 0x80 is present.
TEXT ·sumLowerASCIIAsm(SB), NOSPLIT, $0-25
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	MOVD	$0, R2			// total sum
	VEOR	V16.B16, V16.B16, V16.B16 // OR of all loaded bytes (ASCII check)
	MOVD	$0x41, R4		// 'A'
	VDUP	R4, V20.B16
	MOVD	$26, R4			// 'Z'-'A'+1
	VDUP	R4, V21.B16

sl_block:
	LSR	$6, R1, R5		// number of 64-byte chunks
	CBZ	R5, sl_check16
	CMP	$60, R5
	BLE	sl_block_start
	MOVD	$60, R5			// max 60*4 = 240 <= 255 per byte lane

sl_block_start:
	MOVD	R5, R6
	VEOR	V30.B16, V30.B16, V30.B16 // uppercase count accumulator

sl_loop64:
	VLD1.P	64(R0), [V1.B16, V2.B16, V3.B16, V4.B16]
	VORR	V2.B16, V1.B16, V5.B16
	VORR	V4.B16, V3.B16, V6.B16
	VORR	V6.B16, V5.B16, V5.B16
	VORR	V5.B16, V16.B16, V16.B16

	VSUB	V20.B16, V1.B16, V7.B16
	VSUB	V20.B16, V2.B16, V8.B16
	VSUB	V20.B16, V3.B16, V9.B16
	VSUB	V20.B16, V4.B16, V10.B16

	VCMHI	V7.B16, V21.B16, V7.B16
	VCMHI	V8.B16, V21.B16, V8.B16
	VCMHI	V9.B16, V21.B16, V9.B16
	VCMHI	V10.B16, V21.B16, V10.B16

	VSUB	V7.B16, V30.B16, V30.B16
	VSUB	V8.B16, V30.B16, V30.B16
	VSUB	V9.B16, V30.B16, V30.B16
	VSUB	V10.B16, V30.B16, V30.B16

	// All ASCII bytes <= 127, so pairwise sum <= 254 fits in uint8.
	VADD	V2.B16, V1.B16, V1.B16
	VADD	V4.B16, V3.B16, V3.B16
	VUADDLV	V1.B16, V11
	VUADDLV	V3.B16, V12
	VMOV	V11.H[0], R7
	VMOV	V12.H[0], R8
	ADD	R7, R2, R2
	ADD	R8, R2, R2

	SUBS	$1, R5, R5
	BNE	sl_loop64

	VUADDLV	V30.B16, V13
	VMOV	V13.H[0], R7
	ADD	R7<<5, R2, R2		// sum += 32 * upperCount

	LSL	$6, R6, R7
	SUB	R7, R1, R1
	B	sl_block

sl_check16:
	CMP	$16, R1
	BLT	sl_tail_check_ascii

sl_loop16:
	VLD1.P	16(R0), [V1.B16]
	VORR	V1.B16, V16.B16, V16.B16
	VSUB	V20.B16, V1.B16, V7.B16
	VCMHI	V7.B16, V21.B16, V7.B16
	VEOR	V30.B16, V30.B16, V30.B16
	VSUB	V7.B16, V30.B16, V30.B16
	VUADDLV	V1.B16, V11
	VUADDLV	V30.B16, V13
	VMOV	V11.H[0], R7
	VMOV	V13.H[0], R8
	ADD	R7, R2, R2
	ADD	R8<<5, R2, R2
	SUB	$16, R1
	CMP	$16, R1
	BGE	sl_loop16

sl_tail_check_ascii:
	VMOV	V16.D[0], R3
	VMOV	V16.D[1], R4
	ORR	R3, R4, R3
	MOVD	$0x8080808080808080, R9
	TST	R9, R3
	BNE	sl_non_ascii

sl_tail1:
	CBZ	R1, sl_done
	MOVBU.P	1(R0), R3
	TST	$0x80, R3
	BNE	sl_non_ascii
	SUB	$0x41, R3, R4
	CMP	$26, R4
	BHS	sl_tail1_add
	ADD	$32, R3, R3
sl_tail1_add:
	ADD	R3, R2, R2
	SUB	$1, R1
	B	sl_tail1

sl_done:
	MOVD	R2, sum+16(FP)
	MOVD	$1, R3
	MOVB	R3, ok+24(FP)
	RET

sl_non_ascii:
	MOVD	$0, R2
	MOVD	R2, sum+16(FP)
	MOVB	ZR, ok+24(FP)
	RET

// func sumUpperASCIIAsm(ptr *byte, n int) (sum int64, ok bool)
// Computes sum of ASCII-uppercased bytes using 64-byte NEON chunks.
// Returns (0, false) if any byte >= 0x80 is present.
TEXT ·sumUpperASCIIAsm(SB), NOSPLIT, $0-25
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	MOVD	$0, R2
	VEOR	V16.B16, V16.B16, V16.B16
	MOVD	$0x61, R4		// 'a'
	VDUP	R4, V20.B16
	MOVD	$26, R4			// 'z'-'a'+1
	VDUP	R4, V21.B16

su_block:
	LSR	$6, R1, R5
	CBZ	R5, su_check16
	CMP	$60, R5
	BLE	su_block_start
	MOVD	$60, R5

su_block_start:
	MOVD	R5, R6
	VEOR	V30.B16, V30.B16, V30.B16

su_loop64:
	VLD1.P	64(R0), [V1.B16, V2.B16, V3.B16, V4.B16]
	VORR	V2.B16, V1.B16, V5.B16
	VORR	V4.B16, V3.B16, V6.B16
	VORR	V6.B16, V5.B16, V5.B16
	VORR	V5.B16, V16.B16, V16.B16

	VSUB	V20.B16, V1.B16, V7.B16
	VSUB	V20.B16, V2.B16, V8.B16
	VSUB	V20.B16, V3.B16, V9.B16
	VSUB	V20.B16, V4.B16, V10.B16

	VCMHI	V7.B16, V21.B16, V7.B16
	VCMHI	V8.B16, V21.B16, V8.B16
	VCMHI	V9.B16, V21.B16, V9.B16
	VCMHI	V10.B16, V21.B16, V10.B16

	VSUB	V7.B16, V30.B16, V30.B16
	VSUB	V8.B16, V30.B16, V30.B16
	VSUB	V9.B16, V30.B16, V30.B16
	VSUB	V10.B16, V30.B16, V30.B16

	VADD	V2.B16, V1.B16, V1.B16
	VADD	V4.B16, V3.B16, V3.B16
	VUADDLV	V1.B16, V11
	VUADDLV	V3.B16, V12
	VMOV	V11.H[0], R7
	VMOV	V12.H[0], R8
	ADD	R7, R2, R2
	ADD	R8, R2, R2

	SUBS	$1, R5, R5
	BNE	su_loop64

	VUADDLV	V30.B16, V13
	VMOV	V13.H[0], R7
	SUB	R7<<5, R2, R2		// sum -= 32 * lowerCount

	LSL	$6, R6, R7
	SUB	R7, R1, R1
	B	su_block

su_check16:
	CMP	$16, R1
	BLT	su_tail_check_ascii

su_loop16:
	VLD1.P	16(R0), [V1.B16]
	VORR	V1.B16, V16.B16, V16.B16
	VSUB	V20.B16, V1.B16, V7.B16
	VCMHI	V7.B16, V21.B16, V7.B16
	VEOR	V30.B16, V30.B16, V30.B16
	VSUB	V7.B16, V30.B16, V30.B16
	VUADDLV	V1.B16, V11
	VUADDLV	V30.B16, V13
	VMOV	V11.H[0], R7
	VMOV	V13.H[0], R8
	ADD	R7, R2, R2
	SUB	R8<<5, R2, R2
	SUB	$16, R1
	CMP	$16, R1
	BGE	su_loop16

su_tail_check_ascii:
	VMOV	V16.D[0], R3
	VMOV	V16.D[1], R4
	ORR	R3, R4, R3
	MOVD	$0x8080808080808080, R9
	TST	R9, R3
	BNE	su_non_ascii

su_tail1:
	CBZ	R1, su_done
	MOVBU.P	1(R0), R3
	TST	$0x80, R3
	BNE	su_non_ascii
	SUB	$0x61, R3, R4
	CMP	$26, R4
	BHS	su_tail1_add
	SUB	$32, R3, R3
su_tail1_add:
	ADD	R3, R2, R2
	SUB	$1, R1
	B	su_tail1

su_done:
	MOVD	R2, sum+16(FP)
	MOVD	$1, R3
	MOVB	R3, ok+24(FP)
	RET

su_non_ascii:
	MOVD	$0, R2
	MOVD	R2, sum+16(FP)
	MOVB	ZR, ok+24(FP)
	RET

// func axpyFloat64Asm(dst *float64, src *float64, n int, a float64)
// dst[i] += a * src[i] using 128-bit NEON VFMLA (8 float64s / 64 B per iter).
TEXT ·axpyFloat64Asm(SB), NOSPLIT, $0-32
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	n+16(FP), R2
	MOVD	a+24(FP), R3
	FMOVD	a+24(FP), F0

	VDUP	R3, V0.D2

	CMP	$8, R2
	BLT	axpy_check2

axpy_loop8:
	VLD1	(R0), [V1.D2, V2.D2, V3.D2, V4.D2]
	VLD1.P	64(R1), [V16.D2, V17.D2, V18.D2, V19.D2]
	VFMLA	V16.D2, V0.D2, V1.D2
	VFMLA	V17.D2, V0.D2, V2.D2
	VFMLA	V18.D2, V0.D2, V3.D2
	VFMLA	V19.D2, V0.D2, V4.D2
	VST1.P	[V1.D2, V2.D2, V3.D2, V4.D2], 64(R0)
	SUB	$8, R2
	CMP	$8, R2
	BGE	axpy_loop8

axpy_check2:
	CMP	$2, R2
	BLT	axpy_tail1

axpy_loop2:
	VLD1	(R0), [V1.D2]
	VLD1.P	16(R1), [V5.D2]
	VFMLA	V5.D2, V0.D2, V1.D2
	VST1.P	[V1.D2], 16(R0)
	SUB	$2, R2
	CMP	$2, R2
	BGE	axpy_loop2

axpy_tail1:
	CBZ	R2, axpy_done
	FMOVD	(R0), F1
	FMOVD	(R1), F2
	FMADDD	F2, F1, F0, F1
	FMOVD	F1, (R0)

axpy_done:
	RET

// func sumInt64Wrap32Asm(ptr *int64, n int) int64
// Exact wrapping int32 sum of []int64 using 64-bit NEON VADD (16 int64s / 128 B per iter).
TEXT ·sumInt64Wrap32Asm(SB), NOSPLIT, $0-24
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	VEOR	V0.B16, V0.B16, V0.B16
	CMP	$16, R1
	BLT	s64_check4

	VEOR	V1.B16, V1.B16, V1.B16
	VEOR	V2.B16, V2.B16, V2.B16
	VEOR	V3.B16, V3.B16, V3.B16
	VEOR	V16.B16, V16.B16, V16.B16
	VEOR	V17.B16, V17.B16, V17.B16
	VEOR	V18.B16, V18.B16, V18.B16
	VEOR	V19.B16, V19.B16, V19.B16

s64_loop16:
	VLD1.P	64(R0), [V4.D2, V5.D2, V6.D2, V7.D2]
	VLD1.P	64(R0), [V20.D2, V21.D2, V22.D2, V23.D2]
	VADD	V4.D2, V0.D2, V0.D2
	VADD	V5.D2, V1.D2, V1.D2
	VADD	V6.D2, V2.D2, V2.D2
	VADD	V7.D2, V3.D2, V3.D2
	VADD	V20.D2, V16.D2, V16.D2
	VADD	V21.D2, V17.D2, V17.D2
	VADD	V22.D2, V18.D2, V18.D2
	VADD	V23.D2, V19.D2, V19.D2
	SUB	$16, R1
	CMP	$16, R1
	BGE	s64_loop16

	VADD	V16.D2, V0.D2, V0.D2
	VADD	V17.D2, V1.D2, V1.D2
	VADD	V18.D2, V2.D2, V2.D2
	VADD	V19.D2, V3.D2, V3.D2
	VADD	V1.D2, V0.D2, V0.D2
	VADD	V3.D2, V2.D2, V2.D2
	VADD	V2.D2, V0.D2, V0.D2

s64_check4:
	CMP	$4, R1
	BLT	s64_check2

s64_loop4:
	VLD1.P	32(R0), [V4.D2, V5.D2]
	VADD	V4.D2, V0.D2, V0.D2
	VADD	V5.D2, V0.D2, V0.D2
	SUB	$4, R1
	CMP	$4, R1
	BGE	s64_loop4

s64_check2:
	CMP	$2, R1
	BLT	s64_reduce
	VLD1.P	16(R0), [V4.D2]
	VADD	V4.D2, V0.D2, V0.D2
	SUB	$2, R1

s64_reduce:
	VMOV	V0.D[0], R2
	VMOV	V0.D[1], R3
	ADD	R3, R2, R2

s64_tail1:
	CBZ	R1, s64_done
	MOVD	(R0), R4
	ADD	R4, R2, R2

s64_done:
	MOVW	R2, R2
	MOVD	R2, ret+16(FP)
	RET

// func addConstInt64Wrap32Asm(ptr *int64, n int, delta int64)
// xs[i] = int64(int32(xs[i] + delta)) using 128-bit NEON (8 int64s / iter).
TEXT ·addConstInt64Wrap32Asm(SB), NOSPLIT, $0-24
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVD	delta+16(FP), R2

	VDUP	R2, V0.D2

	CMP	$8, R1
	BLT	ac64_check2

ac64_loop8:
	VLD1	(R0), [V1.D2, V2.D2, V3.D2, V4.D2]
	VADD	V0.D2, V1.D2, V1.D2
	VADD	V0.D2, V2.D2, V2.D2
	VADD	V0.D2, V3.D2, V3.D2
	VADD	V0.D2, V4.D2, V4.D2
	VSHL	$32, V1.D2, V1.D2
	VSHL	$32, V2.D2, V2.D2
	VSHL	$32, V3.D2, V3.D2
	VSHL	$32, V4.D2, V4.D2
	VSSHR	$32, V1.D2, V1.D2
	VSSHR	$32, V2.D2, V2.D2
	VSSHR	$32, V3.D2, V3.D2
	VSSHR	$32, V4.D2, V4.D2
	VST1.P	[V1.D2, V2.D2, V3.D2, V4.D2], 64(R0)
	SUB	$8, R1
	CMP	$8, R1
	BGE	ac64_loop8

ac64_check2:
	CMP	$2, R1
	BLT	ac64_tail1

ac64_loop2:
	VLD1	(R0), [V1.D2]
	VADD	V0.D2, V1.D2, V1.D2
	VSHL	$32, V1.D2, V1.D2
	VSSHR	$32, V1.D2, V1.D2
	VST1.P	[V1.D2], 16(R0)
	SUB	$2, R1
	CMP	$2, R1
	BGE	ac64_loop2

ac64_tail1:
	CBZ	R1, ac64_done
	MOVD	(R0), R3
	ADD	R2, R3, R3
	MOVW	R3, R3
	MOVD	R3, (R0)

ac64_done:
	RET

// func addConstInt32Asm(ptr *int32, n int, delta int32)
// xs[i] += delta using 128-bit NEON (16 int32s / iter).
TEXT ·addConstInt32Asm(SB), NOSPLIT, $0-20
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVW	delta+16(FP), R2

	VDUP	R2, V0.S4

	CMP	$16, R1
	BLT	ac32_check4

ac32_loop16:
	VLD1	(R0), [V1.S4, V2.S4, V3.S4, V4.S4]
	VADD	V0.S4, V1.S4, V1.S4
	VADD	V0.S4, V2.S4, V2.S4
	VADD	V0.S4, V3.S4, V3.S4
	VADD	V0.S4, V4.S4, V4.S4
	VST1.P	[V1.S4, V2.S4, V3.S4, V4.S4], 64(R0)
	SUB	$16, R1
	CMP	$16, R1
	BGE	ac32_loop16

ac32_check4:
	CMP	$4, R1
	BLT	ac32_tail1

ac32_loop4:
	VLD1	(R0), [V1.S4]
	VADD	V0.S4, V1.S4, V1.S4
	VST1.P	[V1.S4], 16(R0)
	SUB	$4, R1
	CMP	$4, R1
	BGE	ac32_loop4

ac32_tail1:
	CBZ	R1, ac32_done
	MOVW	(R0), R3
	ADDW	R2, R3, R3
	MOVW.P	R3, 4(R0)
	SUB	$1, R1
	B	ac32_tail1

ac32_done:
	RET

// func widenInt32ToInt64Asm(dst *int64, src *int32, n int)
// dst[i] = int64(src[i]) using NEON VSSHLL/VSSHLL2 (8 elements / iter).
TEXT ·widenInt32ToInt64Asm(SB), NOSPLIT, $0-24
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	n+16(FP), R2

	CMP	$8, R2
	BLT	w32_check4

w32_loop8:
	VLD1.P	32(R1), [V0.S4, V1.S4]
	VSSHLL	$0, V0.S2, V2.D2
	VSSHLL2	$0, V0.S4, V3.D2
	VSSHLL	$0, V1.S2, V4.D2
	VSSHLL2	$0, V1.S4, V5.D2
	VST1.P	[V2.D2, V3.D2, V4.D2, V5.D2], 64(R0)
	SUB	$8, R2
	CMP	$8, R2
	BGE	w32_loop8

w32_check4:
	CMP	$4, R2
	BLT	w32_tail1
	VLD1.P	16(R1), [V0.S4]
	VSSHLL	$0, V0.S2, V2.D2
	VSSHLL2	$0, V0.S4, V3.D2
	VST1.P	[V2.D2, V3.D2], 32(R0)
	SUB	$4, R2

w32_tail1:
	CBZ	R2, w32_done
	MOVW.P	4(R1), R3
	MOVD.P	R3, 8(R0)
	SUB	$1, R2
	B	w32_tail1

w32_done:
	RET

// func allInt32Asm(ptr *int64, n int) bool
// Returns true iff every x satisfies uint64(x + (1<<31)) >> 32 == 0.
TEXT ·allInt32Asm(SB), NOSPLIT, $0-17
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	MOVD	$0x80000000, R2
	VDUP	R2, V0.D2
	VEOR	V16.B16, V16.B16, V16.B16

	CMP	$8, R1
	BLT	ai32_check2

ai32_loop8:
	VLD1.P	64(R0), [V1.D2, V2.D2, V3.D2, V4.D2]
	VADD	V0.D2, V1.D2, V1.D2
	VADD	V0.D2, V2.D2, V2.D2
	VADD	V0.D2, V3.D2, V3.D2
	VADD	V0.D2, V4.D2, V4.D2
	VUSHR	$32, V1.D2, V1.D2
	VUSHR	$32, V2.D2, V2.D2
	VUSHR	$32, V3.D2, V3.D2
	VUSHR	$32, V4.D2, V4.D2
	VORR	V2.B16, V1.B16, V1.B16
	VORR	V4.B16, V3.B16, V3.B16
	VORR	V3.B16, V1.B16, V1.B16
	VORR	V1.B16, V16.B16, V16.B16
	SUB	$8, R1
	CMP	$8, R1
	BGE	ai32_loop8

ai32_check2:
	CMP	$2, R1
	BLT	ai32_reduce

ai32_loop2:
	VLD1.P	16(R0), [V1.D2]
	VADD	V0.D2, V1.D2, V1.D2
	VUSHR	$32, V1.D2, V1.D2
	VORR	V1.B16, V16.B16, V16.B16
	SUB	$2, R1
	CMP	$2, R1
	BGE	ai32_loop2

ai32_reduce:
	VMOV	V16.D[0], R3
	VMOV	V16.D[1], R4
	ORR	R4, R3, R3
	CBNZ	R3, ai32_false

ai32_tail1:
	CBZ	R1, ai32_true
	MOVD	(R0), R3
	ADD	R2, R3, R3
	LSR	$32, R3, R3
	CBNZ	R3, ai32_false

ai32_true:
	MOVD	$1, R3
	MOVB	R3, ret+16(FP)
	RET

ai32_false:
	MOVB	ZR, ret+16(FP)
	RET

// func allInt21Asm(ptr *int64, n int) bool
// Returns true iff every x satisfies uint64(x + (1<<21)) >> 22 == 0.
TEXT ·allInt21Asm(SB), NOSPLIT, $0-17
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1

	MOVD	$0x200000, R2
	VDUP	R2, V0.D2
	VEOR	V16.B16, V16.B16, V16.B16

	CMP	$8, R1
	BLT	ai21_check2

ai21_loop8:
	VLD1.P	64(R0), [V1.D2, V2.D2, V3.D2, V4.D2]
	VADD	V0.D2, V1.D2, V1.D2
	VADD	V0.D2, V2.D2, V2.D2
	VADD	V0.D2, V3.D2, V3.D2
	VADD	V0.D2, V4.D2, V4.D2
	VUSHR	$22, V1.D2, V1.D2
	VUSHR	$22, V2.D2, V2.D2
	VUSHR	$22, V3.D2, V3.D2
	VUSHR	$22, V4.D2, V4.D2
	VORR	V2.B16, V1.B16, V1.B16
	VORR	V4.B16, V3.B16, V3.B16
	VORR	V3.B16, V1.B16, V1.B16
	VORR	V1.B16, V16.B16, V16.B16
	SUB	$8, R1
	CMP	$8, R1
	BGE	ai21_loop8

ai21_check2:
	CMP	$2, R1
	BLT	ai21_reduce

ai21_loop2:
	VLD1.P	16(R0), [V1.D2]
	VADD	V0.D2, V1.D2, V1.D2
	VUSHR	$22, V1.D2, V1.D2
	VORR	V1.B16, V16.B16, V16.B16
	SUB	$2, R1
	CMP	$2, R1
	BGE	ai21_loop2

ai21_reduce:
	VMOV	V16.D[0], R3
	VMOV	V16.D[1], R4
	ORR	R4, R3, R3
	CBNZ	R3, ai21_false

ai21_tail1:
	CBZ	R1, ai21_true
	MOVD	(R0), R3
	ADD	R2, R3, R3
	LSR	$22, R3, R3
	CBNZ	R3, ai21_false

ai21_true:
	MOVD	$1, R3
	MOVB	R3, ret+16(FP)
	RET

ai21_false:
	MOVB	ZR, ret+16(FP)
	RET

// func argMinDistSq2DFloat64Asm(px, py float64, cx, cy *float64, n int, bestC int64, bestD float64) int64
// Exact per-lane (px-cx[i])^2 + (py-cy[i])^2 argmin using NEON VFSUB/VFMUL/VFMLA (4 points/iter).
TEXT ·argMinDistSq2DFloat64Asm(SB), NOSPLIT, $0-64
	MOVD	px+0(FP), R6
	MOVD	py+8(FP), R7
	FMOVD	px+0(FP), F0
	FMOVD	py+8(FP), F1
	MOVD	cx+16(FP), R0
	MOVD	cy+24(FP), R1
	MOVD	n+32(FP), R2
	MOVD	bestC+40(FP), R3
	MOVD	bestD+48(FP), R8
	FMOVD	bestD+48(FP), F2

	MOVD	$0, R4		// index i
	VDUP	R6, V16.D2	// V16 = [px, px]
	VDUP	R7, V17.D2	// V17 = [py, py]
	VDUP	R8, V18.D2	// V18 = [bestD, bestD]

	CMP	$4, R2
	BLT	am2d_tail1

am2d_loop4:
	VLD1.P	32(R0), [V3.D2, V4.D2]
	VLD1.P	32(R1), [V5.D2, V6.D2]
	// dx = px - cx, dy = py - cy; d = dy*dy + dx*dx (matches Go's FMULD dy + FMADDD dx)
	VFSUB	V3.D2, V16.D2, V3.D2
	VFSUB	V4.D2, V16.D2, V4.D2
	VFSUB	V5.D2, V17.D2, V5.D2
	VFSUB	V6.D2, V17.D2, V6.D2
	VFMUL	V5.D2, V5.D2, V5.D2
	VFMUL	V6.D2, V6.D2, V6.D2
	VFMLA	V3.D2, V3.D2, V5.D2
	VFMLA	V4.D2, V4.D2, V6.D2
	// Check if any of the 4 lanes is strictly < bestD (VFCMGT Vd, VbestD -> VbestD > Vd)
	VFCMGT	V5.D2, V18.D2, V7.D2
	VFCMGT	V6.D2, V18.D2, V19.D2
	VORR	V19.B16, V7.B16, V7.B16
	VMOV	V7.D[0], R9
	VMOV	V7.D[1], R10
	ORR	R10, R9, R9
	CBZ	R9, am2d_next4

	// At least one lane in [i, i+4) improved bestD: check lanes in exact ascending order.
	// Note: V5.D[0] == F5, V6.D[0] == F6; VEXT $8 extracts lane 1 into V3.D[0] == F3.
	FCMPD	F2, F5
	BPL	am2d_lane1
	FMOVD	F5, F2
	MOVD	R4, R3
am2d_lane1:
	VEXT	$8, V5.B16, V5.B16, V3.B16
	FCMPD	F2, F3
	BPL	am2d_lane2
	FMOVD	F3, F2
	ADD	$1, R4, R3
am2d_lane2:
	FCMPD	F2, F6
	BPL	am2d_lane3
	FMOVD	F6, F2
	ADD	$2, R4, R3
am2d_lane3:
	VEXT	$8, V6.B16, V6.B16, V3.B16
	FCMPD	F2, F3
	BPL	am2d_recast
	FMOVD	F3, F2
	ADD	$3, R4, R3
am2d_recast:
	FMOVD	F2, R8
	VDUP	R8, V18.D2

am2d_next4:
	ADD	$4, R4
	SUB	$4, R2
	CMP	$4, R2
	BGE	am2d_loop4

am2d_tail1:
	CBZ	R2, am2d_done
	FMOVD.P	8(R0), F3
	FMOVD.P	8(R1), F4
	FSUBD	F3, F0, F3
	FSUBD	F4, F1, F4
	FMULD	F4, F4, F4
	FMADDD	F3, F4, F3, F3
	FCMPD	F2, F3
	BPL	am2d_tail_next
	FMOVD	F3, F2
	MOVD	R4, R3
am2d_tail_next:
	ADD	$1, R4
	SUB	$1, R2
	B	am2d_tail1

am2d_done:
	MOVD	R3, ret+56(FP)
	RET

// func fillInt64Asm(ptr *int64, n int, val int64)
// Broadcast val into V0.D2 and store 8 int64s (64 bytes) per iteration via NEON VST1.P.
TEXT ·fillInt64Asm(SB), NOSPLIT, $0-24
	MOVD	ptr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVD	val+16(FP), R2

	VDUP	R2, V0.D2
	VMOV	V0.B16, V1.B16
	VMOV	V0.B16, V2.B16
	VMOV	V0.B16, V3.B16

	SUBS	$8, R1, R1
	BLT	fill64_restore8

fill64_loop8:
	VST1.P	[V0.D2, V1.D2, V2.D2, V3.D2], 64(R0)
	SUBS	$8, R1, R1
	BGE	fill64_loop8

fill64_restore8:
	ADD	$8, R1, R1
	CMP	$2, R1
	BLT	fill64_tail1

fill64_loop2:
	VST1.P	[V0.D2], 16(R0)
	SUB	$2, R1, R1
	CMP	$2, R1
	BGE	fill64_loop2

fill64_tail1:
	CBZ	R1, fill64_done
	MOVD	R2, (R0)

fill64_done:
	RET
