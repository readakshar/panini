#include "textflag.h"

// func cpuid(leaf, sub uint32) (a, b, c, d uint32)
TEXT ·cpuid(SB), NOSPLIT, $0-24
	MOVL leaf+0(FP), AX
	MOVL sub+4(FP), CX
	CPUID
	MOVL AX, a+8(FP)
	MOVL BX, b+12(FP)
	MOVL CX, c+16(FP)
	MOVL DX, d+20(FP)
	RET

// func xgetbv() uint32
TEXT ·xgetbv(SB), NOSPLIT, $0-4
	XORL CX, CX
	XGETBV
	MOVL AX, ret+0(FP)
	RET

// func dotF32AVX(w, x, blocks) float32
TEXT ·dotF32AVX(SB), NOSPLIT, $0-60
	MOVQ w_base+0(FP), SI
	MOVQ x_base+24(FP), DI
	MOVQ blocks+48(FP), CX
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1
	VXORPS Y2, Y2, Y2
	VXORPS Y3, Y3, Y3

four:
	CMPQ CX, $4
	JL rest
	VMOVUPS (SI), Y4
	VFMADD231PS (DI), Y4, Y0
	VMOVUPS 32(SI), Y4
	VFMADD231PS 32(DI), Y4, Y1
	VMOVUPS 64(SI), Y4
	VFMADD231PS 64(DI), Y4, Y2
	VMOVUPS 96(SI), Y4
	VFMADD231PS 96(DI), Y4, Y3
	ADDQ $128, SI
	ADDQ $128, DI
	SUBQ $4, CX
	JMP four

rest:
	CMPQ CX, $0
	JLE done
	VMOVUPS (SI), Y4
	VFMADD231PS (DI), Y4, Y0
	ADDQ $32, SI
	ADDQ $32, DI
	DECQ CX
	JMP rest

done:
	// ((a+b)+(c+d)), then halves, then pairs.
	VADDPS Y1, Y0, Y0
	VADDPS Y3, Y2, Y2
	VADDPS Y2, Y0, Y0
	VEXTRACTF128 $1, Y0, X1
	VADDPS X1, X0, X0
	VMOVHLPS X0, X0, X1
	VADDPS X1, X0, X0
	VMOVSHDUP X0, X1
	VADDSS X1, X0, X0
	VMOVSS X0, ret+56(FP)
	VZEROUPPER
	RET

// func dotI8AVX(w, x, blocks) float32
TEXT ·dotI8AVX(SB), NOSPLIT, $0-60
	MOVQ w_base+0(FP), SI
	MOVQ x_base+24(FP), DI
	MOVQ blocks+48(FP), CX
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1
	VXORPS Y2, Y2, Y2
	VXORPS Y3, Y3, Y3

four:
	CMPQ CX, $4
	JL rest
	VPMOVSXBD (SI), Y4
	VCVTDQ2PS Y4, Y4
	VFMADD231PS (DI), Y4, Y0
	VPMOVSXBD 8(SI), Y4
	VCVTDQ2PS Y4, Y4
	VFMADD231PS 32(DI), Y4, Y1
	VPMOVSXBD 16(SI), Y4
	VCVTDQ2PS Y4, Y4
	VFMADD231PS 64(DI), Y4, Y2
	VPMOVSXBD 24(SI), Y4
	VCVTDQ2PS Y4, Y4
	VFMADD231PS 96(DI), Y4, Y3
	ADDQ $32, SI
	ADDQ $128, DI
	SUBQ $4, CX
	JMP four

rest:
	CMPQ CX, $0
	JLE done
	VPMOVSXBD (SI), Y4
	VCVTDQ2PS Y4, Y4
	VFMADD231PS (DI), Y4, Y0
	ADDQ $8, SI
	ADDQ $32, DI
	DECQ CX
	JMP rest

done:
	// ((a+b)+(c+d)), then halves, then pairs.
	VADDPS Y1, Y0, Y0
	VADDPS Y3, Y2, Y2
	VADDPS Y2, Y0, Y0
	VEXTRACTF128 $1, Y0, X1
	VADDPS X1, X0, X0
	VMOVHLPS X0, X0, X1
	VADDPS X1, X0, X0
	VMOVSHDUP X0, X1
	VADDSS X1, X0, X0
	VMOVSS X0, ret+56(FP)
	VZEROUPPER
	RET

// func linearFourF32AVX(row, x, cols, n, sums)
TEXT ·linearFourF32AVX(SB), NOSPLIT, $0-72
	MOVQ row_base+0(FP), SI
	MOVQ x_base+24(FP), DI
	MOVQ cols+48(FP), AX
	MOVQ n+56(FP), CX
	MOVQ sums+64(FP), DX
	LEAQ (DI)(AX*4), R8
	LEAQ (R8)(AX*4), R9
	LEAQ (R9)(AX*4), R10
	XORQ BX, BX
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1
	VXORPS Y2, Y2, Y2
	VXORPS Y3, Y3, Y3
	VXORPS Y4, Y4, Y4
	VXORPS Y5, Y5, Y5
	VXORPS Y6, Y6, Y6
	VXORPS Y7, Y7, Y7

next:
	CMPQ BX, CX
	JGE done
	VMOVUPS (SI)(BX*4), Y8
	VMOVUPS 32(SI)(BX*4), Y9
	VFMADD231PS (DI)(BX*4), Y8, Y0
	VFMADD231PS 32(DI)(BX*4), Y9, Y4
	VFMADD231PS (R8)(BX*4), Y8, Y1
	VFMADD231PS 32(R8)(BX*4), Y9, Y5
	VFMADD231PS (R9)(BX*4), Y8, Y2
	VFMADD231PS 32(R9)(BX*4), Y9, Y6
	VFMADD231PS (R10)(BX*4), Y8, Y3
	VFMADD231PS 32(R10)(BX*4), Y9, Y7
	ADDQ $16, BX
	JMP next

done:
	VADDPS Y4, Y0, Y0
	VEXTRACTF128 $1, Y0, X8
	VADDPS X8, X0, X0
	VMOVHLPS X0, X0, X8
	VADDPS X8, X0, X0
	VMOVSHDUP X0, X8
	VADDSS X8, X0, X0
	VMOVSS X0, (DX)
	VADDPS Y5, Y1, Y1
	VEXTRACTF128 $1, Y1, X8
	VADDPS X8, X1, X1
	VMOVHLPS X1, X1, X8
	VADDPS X8, X1, X1
	VMOVSHDUP X1, X8
	VADDSS X8, X1, X1
	VMOVSS X1, 4(DX)
	VADDPS Y6, Y2, Y2
	VEXTRACTF128 $1, Y2, X8
	VADDPS X8, X2, X2
	VMOVHLPS X2, X2, X8
	VADDPS X8, X2, X2
	VMOVSHDUP X2, X8
	VADDSS X8, X2, X2
	VMOVSS X2, 8(DX)
	VADDPS Y7, Y3, Y3
	VEXTRACTF128 $1, Y3, X8
	VADDPS X8, X3, X3
	VMOVHLPS X3, X3, X8
	VADDPS X8, X3, X3
	VMOVSHDUP X3, X8
	VADDSS X8, X3, X3
	VMOVSS X3, 12(DX)
	VZEROUPPER
	RET

// func linearFourI8AVX(row, x, cols, n, sums)
TEXT ·linearFourI8AVX(SB), NOSPLIT, $0-72
	MOVQ row_base+0(FP), SI
	MOVQ x_base+24(FP), DI
	MOVQ cols+48(FP), AX
	MOVQ n+56(FP), CX
	MOVQ sums+64(FP), DX
	LEAQ (DI)(AX*4), R8
	LEAQ (R8)(AX*4), R9
	LEAQ (R9)(AX*4), R10
	XORQ BX, BX
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1
	VXORPS Y2, Y2, Y2
	VXORPS Y3, Y3, Y3
	VXORPS Y4, Y4, Y4
	VXORPS Y5, Y5, Y5
	VXORPS Y6, Y6, Y6
	VXORPS Y7, Y7, Y7

next:
	CMPQ BX, CX
	JGE done
	VPMOVSXBD (SI)(BX*1), Y8
	VCVTDQ2PS Y8, Y8
	VPMOVSXBD 8(SI)(BX*1), Y9
	VCVTDQ2PS Y9, Y9
	VFMADD231PS (DI)(BX*4), Y8, Y0
	VFMADD231PS 32(DI)(BX*4), Y9, Y4
	VFMADD231PS (R8)(BX*4), Y8, Y1
	VFMADD231PS 32(R8)(BX*4), Y9, Y5
	VFMADD231PS (R9)(BX*4), Y8, Y2
	VFMADD231PS 32(R9)(BX*4), Y9, Y6
	VFMADD231PS (R10)(BX*4), Y8, Y3
	VFMADD231PS 32(R10)(BX*4), Y9, Y7
	ADDQ $16, BX
	JMP next

done:
	VADDPS Y4, Y0, Y0
	VEXTRACTF128 $1, Y0, X8
	VADDPS X8, X0, X0
	VMOVHLPS X0, X0, X8
	VADDPS X8, X0, X0
	VMOVSHDUP X0, X8
	VADDSS X8, X0, X0
	VMOVSS X0, (DX)
	VADDPS Y5, Y1, Y1
	VEXTRACTF128 $1, Y1, X8
	VADDPS X8, X1, X1
	VMOVHLPS X1, X1, X8
	VADDPS X8, X1, X1
	VMOVSHDUP X1, X8
	VADDSS X8, X1, X1
	VMOVSS X1, 4(DX)
	VADDPS Y6, Y2, Y2
	VEXTRACTF128 $1, Y2, X8
	VADDPS X8, X2, X2
	VMOVHLPS X2, X2, X8
	VADDPS X8, X2, X2
	VMOVSHDUP X2, X8
	VADDSS X8, X2, X2
	VMOVSS X2, 8(DX)
	VADDPS Y7, Y3, Y3
	VEXTRACTF128 $1, Y3, X8
	VADDPS X8, X3, X3
	VMOVHLPS X3, X3, X8
	VADDPS X8, X3, X3
	VMOVSHDUP X3, X8
	VADDSS X8, X3, X3
	VMOVSS X3, 12(DX)
	VZEROUPPER
	RET

// func matvecI8FourAVX(q *int8, scales, bias, x, out *float32, rows, cols int)
// Processes 4 output rows per iteration; caller guarantees rows >= 4 && rows%4 == 0 && cols > 0 && cols%16 == 0.
TEXT ·matvecI8FourAVX(SB), NOSPLIT, $0-56
	MOVQ q+0(FP), SI
	MOVQ scales+8(FP), R11
	MOVQ bias+16(FP), R12
	MOVQ x+24(FP), DI
	MOVQ out+32(FP), DX
	MOVQ rows+40(FP), R13
	MOVQ cols+48(FP), CX

rowloop:
	LEAQ (SI)(CX*1), R8
	LEAQ (R8)(CX*1), R9
	LEAQ (R9)(CX*1), R10
	XORQ BX, BX
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1
	VXORPS Y2, Y2, Y2
	VXORPS Y3, Y3, Y3
	VXORPS Y4, Y4, Y4
	VXORPS Y5, Y5, Y5
	VXORPS Y6, Y6, Y6
	VXORPS Y7, Y7, Y7

colloop:
	VMOVUPS (DI)(BX*4), Y8
	VMOVUPS 32(DI)(BX*4), Y9

	VPMOVSXBD (SI)(BX*1), Y10
	VCVTDQ2PS Y10, Y10
	VFMADD231PS Y8, Y10, Y0
	VPMOVSXBD 8(SI)(BX*1), Y11
	VCVTDQ2PS Y11, Y11
	VFMADD231PS Y9, Y11, Y4

	VPMOVSXBD (R8)(BX*1), Y10
	VCVTDQ2PS Y10, Y10
	VFMADD231PS Y8, Y10, Y1
	VPMOVSXBD 8(R8)(BX*1), Y11
	VCVTDQ2PS Y11, Y11
	VFMADD231PS Y9, Y11, Y5

	VPMOVSXBD (R9)(BX*1), Y10
	VCVTDQ2PS Y10, Y10
	VFMADD231PS Y8, Y10, Y2
	VPMOVSXBD 8(R9)(BX*1), Y11
	VCVTDQ2PS Y11, Y11
	VFMADD231PS Y9, Y11, Y6

	VPMOVSXBD (R10)(BX*1), Y10
	VCVTDQ2PS Y10, Y10
	VFMADD231PS Y8, Y10, Y3
	VPMOVSXBD 8(R10)(BX*1), Y11
	VCVTDQ2PS Y11, Y11
	VFMADD231PS Y9, Y11, Y7

	ADDQ $16, BX
	CMPQ BX, CX
	JL colloop

	VADDPS Y4, Y0, Y0
	VADDPS Y5, Y1, Y1
	VADDPS Y6, Y2, Y2
	VADDPS Y7, Y3, Y3
	VHADDPS Y1, Y0, Y0
	VHADDPS Y3, Y2, Y2
	VHADDPS Y2, Y0, Y0
	VEXTRACTF128 $1, Y0, X1
	VADDPS X1, X0, X0

	VMULPS (R11), X0, X0
	TESTQ R12, R12
	JZ nobias_mv
	VADDPS (R12), X0, X0
	ADDQ $16, R12
nobias_mv:
	VMOVUPS X0, (DX)

	LEAQ (R10)(CX*1), SI
	ADDQ $16, R11
	ADDQ $16, DX
	SUBQ $4, R13
	JNZ rowloop

	VZEROUPPER
	RET

// func linearFourMatI8AVX(q *int8, scales, bias, x, out *float32, rows, cols int)
// Applies all rows of an INT8 matrix to 4 time rows of x in one call; caller guarantees rows > 0 && cols > 0 && cols%16 == 0.
TEXT ·linearFourMatI8AVX(SB), NOSPLIT, $0-56
	MOVQ q+0(FP), SI
	MOVQ scales+8(FP), R11
	MOVQ bias+16(FP), R12
	MOVQ x+24(FP), DI
	MOVQ out+32(FP), DX
	MOVQ rows+40(FP), R15
	MOVQ cols+48(FP), CX

	MOVQ R15, R14
	SHLQ $2, R14        // byte stride between time rows in out = rows * 4

	LEAQ (DI)(CX*4), R8
	LEAQ (R8)(CX*4), R9
	LEAQ (R9)(CX*4), R10

lf_rowloop:
	XORQ BX, BX
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1
	VXORPS Y2, Y2, Y2
	VXORPS Y3, Y3, Y3
	VXORPS Y4, Y4, Y4
	VXORPS Y5, Y5, Y5
	VXORPS Y6, Y6, Y6
	VXORPS Y7, Y7, Y7

lf_colloop:
	VPMOVSXBD (SI)(BX*1), Y8
	VCVTDQ2PS Y8, Y8
	VPMOVSXBD 8(SI)(BX*1), Y9
	VCVTDQ2PS Y9, Y9
	VFMADD231PS (DI)(BX*4), Y8, Y0
	VFMADD231PS 32(DI)(BX*4), Y9, Y4
	VFMADD231PS (R8)(BX*4), Y8, Y1
	VFMADD231PS 32(R8)(BX*4), Y9, Y5
	VFMADD231PS (R9)(BX*4), Y8, Y2
	VFMADD231PS 32(R9)(BX*4), Y9, Y6
	VFMADD231PS (R10)(BX*4), Y8, Y3
	VFMADD231PS 32(R10)(BX*4), Y9, Y7
	ADDQ $16, BX
	CMPQ BX, CX
	JL lf_colloop

	VADDPS Y4, Y0, Y0
	VADDPS Y5, Y1, Y1
	VADDPS Y6, Y2, Y2
	VADDPS Y7, Y3, Y3
	VHADDPS Y1, Y0, Y0
	VHADDPS Y3, Y2, Y2
	VHADDPS Y2, Y0, Y0
	VEXTRACTF128 $1, Y0, X1
	VADDPS X1, X0, X0

	VBROADCASTSS (R11), X1
	VMULPS X1, X0, X0
	TESTQ R12, R12
	JZ nobias_lf
	VBROADCASTSS (R12), X1
	VADDPS X1, X0, X0
	ADDQ $4, R12
nobias_lf:
	VMOVSS X0, (DX)
	VEXTRACTPS $1, X0, (DX)(R14*1)
	LEAQ (DX)(R14*2), AX
	VEXTRACTPS $2, X0, (AX)
	VEXTRACTPS $3, X0, (AX)(R14*1)

	ADDQ CX, SI
	ADDQ $4, R11
	ADDQ $4, DX
	DECQ R15
	JNZ lf_rowloop

	VZEROUPPER
	RET

// Read-only float32 constants for 8-wide AVX2 exp/sigmoid/tanh (< 1 ULP error).
DATA expConst<>+0(SB)/4, $0xc2aeac50   // -87.336544
DATA expConst<>+4(SB)/4, $0x42b0c0a5   // +88.376262
DATA expConst<>+8(SB)/4, $0x3fb8aa3b   // log2(e) = 1.44269504
DATA expConst<>+12(SB)/4, $0x3f318000  // ln2_hi = 0.693359375
DATA expConst<>+16(SB)/4, $0xb95e8083  // ln2_lo = -2.12194440e-4
DATA expConst<>+20(SB)/4, $0x3ab60b70  // c6 = 1/720
DATA expConst<>+24(SB)/4, $0x3c088895  // c5 = 1/120
DATA expConst<>+28(SB)/4, $0x3d2aaa8e  // c4 = 1/24
DATA expConst<>+32(SB)/4, $0x3e2aaaab  // c3 = 1/6
DATA expConst<>+36(SB)/4, $0x3f000000  // c2 = 1/2
DATA expConst<>+40(SB)/4, $0x3f800000  // 1.0
DATA expConst<>+44(SB)/4, $0x0000007f  // int32(127)
DATA expConst<>+48(SB)/4, $0x7fffffff  // abs mask
DATA expConst<>+52(SB)/4, $0x80000000  // sign mask
DATA expConst<>+56(SB)/4, $0xc0000000  // -2.0
GLOBL expConst<>(SB), RODATA, $60

// Macro: compute Y0 = exp(Y0) in 8-wide float32 AVX2; clobbers Y1, Y2, Y4. Requires R11 = &expConst<>(SB).
#define FAST_EXP_Y0 \
	VBROADCASTSS 0(R11), Y1; \
	VMAXPS Y1, Y0, Y0; \
	VBROADCASTSS 4(R11), Y1; \
	VMINPS Y1, Y0, Y0; \
	VBROADCASTSS 8(R11), Y1; \
	VMULPS Y1, Y0, Y1; \
	VROUNDPS $0, Y1, Y1; \
	VCVTPS2DQ Y1, Y4; \
	VBROADCASTSS 12(R11), Y2; \
	VFNMADD231PS Y1, Y2, Y0; \
	VBROADCASTSS 16(R11), Y2; \
	VFNMADD231PS Y1, Y2, Y0; \
	VBROADCASTSS 20(R11), Y1; \
	VBROADCASTSS 24(R11), Y2; \
	VFMADD213PS Y2, Y0, Y1; \
	VBROADCASTSS 28(R11), Y2; \
	VFMADD213PS Y2, Y0, Y1; \
	VBROADCASTSS 32(R11), Y2; \
	VFMADD213PS Y2, Y0, Y1; \
	VBROADCASTSS 36(R11), Y2; \
	VFMADD213PS Y2, Y0, Y1; \
	VFMADD213PS Y10, Y0, Y1; \
	VFMADD213PS Y10, Y0, Y1; \
	VBROADCASTSS 44(R11), Y2; \
	VPADDD Y2, Y4, Y4; \
	VPSLLD $23, Y4, Y4; \
	VMULPS Y4, Y1, Y0

// func gruStepAVX(proj, rec, hidden, out *float32, h int)
// Vectorized 8-wide AVX2 GRU gate step; caller guarantees h > 0 && h%8 == 0.
TEXT ·gruStepAVX(SB), NOSPLIT, $0-40
	MOVQ proj+0(FP), SI
	MOVQ rec+8(FP), DI
	MOVQ hidden+16(FP), DX
	MOVQ out+24(FP), R8
	MOVQ h+32(FP), CX
	SHLQ $2, CX         // hBytes = h * 4

	LEAQ (SI)(CX*1), R9   // projZ
	LEAQ (R9)(CX*1), R10  // projN
	LEAQ (DI)(CX*1), R12  // recZ
	LEAQ (R12)(CX*1), R13 // recN

	LEAQ expConst<>(SB), R11
	VBROADCASTSS 40(R11), Y10  // 1.0
	VBROADCASTSS 52(R11), Y11  // sign mask
	VBROADCASTSS 48(R11), Y12  // abs mask
	VBROADCASTSS 56(R11), Y13  // -2.0

	XORQ BX, BX

gru_loop:
	// r = sigmoid(projR + recR) = 1 / (1 + exp(-(projR + recR)))
	VMOVUPS (SI)(BX*1), Y0
	VADDPS (DI)(BX*1), Y0, Y0
	VXORPS Y11, Y0, Y0
	FAST_EXP_Y0
	VADDPS Y10, Y0, Y0
	VDIVPS Y0, Y10, Y5   // Y5 = r

	// z = sigmoid(projZ + recZ)
	VMOVUPS (R9)(BX*1), Y0
	VADDPS (R12)(BX*1), Y0, Y0
	VXORPS Y11, Y0, Y0
	FAST_EXP_Y0
	VADDPS Y10, Y0, Y0
	VDIVPS Y0, Y10, Y6   // Y6 = z

	// n = tanh(projN + r * recN) = sign(u) * (1 - exp(-2|u|)) / (1 + exp(-2|u|))
	VMOVUPS (R10)(BX*1), Y0
	VFMADD231PS (R13)(BX*1), Y5, Y0
	VANDPS Y11, Y0, Y7   // sign(u)
	VANDPS Y12, Y0, Y0   // |u|
	VMULPS Y13, Y0, Y0   // -2|u|
	FAST_EXP_Y0          // Y0 = exp(-2|u|)
	VSUBPS Y0, Y10, Y1   // 1 - e
	VADDPS Y0, Y10, Y2   // 1 + e
	VDIVPS Y2, Y1, Y0    // |tanh(u)|
	VXORPS Y7, Y0, Y7    // Y7 = n

	// h = n + z * (h - n)
	VMOVUPS (DX)(BX*1), Y0
	VSUBPS Y7, Y0, Y0
	VFMADD231PS Y6, Y0, Y7
	VMOVUPS Y7, (DX)(BX*1)
	VMOVUPS Y7, (R8)(BX*1)

	ADDQ $32, BX
	CMPQ BX, CX
	JL gru_loop

	VZEROUPPER
	RET

// func linearEightMatI8AVX(q *int8, scales, bias, x, out *float32, rows, cols int)
// Applies all rows of an INT8 matrix to 8 L1-resident time rows of x in one call.
// 1 VPMOVSXBD + 1 VCVTDQ2PS feeds 8 VFMADD231PS (100% FMA-bound, zero Port-5 stall).
// Caller guarantees rows > 0 && cols > 0 && cols%8 == 0.
TEXT ·linearEightMatI8AVX(SB), NOSPLIT, $32-56
	MOVQ q+0(FP), SI
	MOVQ scales+8(FP), AX
	MOVQ AX, 0(SP)          // scalePtr
	MOVQ bias+16(FP), AX
	MOVQ AX, 8(SP)          // biasPtr
	MOVQ x+24(FP), DI       // t=0
	MOVQ out+32(FP), DX     // out t=0
	MOVQ rows+40(FP), AX
	MOVQ AX, 16(SP)         // remRows
	SHLQ $2, AX
	MOVQ AX, 24(SP)         // outStride = rows * 4
	MOVQ cols+48(FP), CX    // cols (elements)
	MOVQ CX, R11
	SHLQ $2, R11            // colBytes = cols * 4

	LEAQ (DI)(R11*1), R8    // t=1
	LEAQ (R8)(R11*1), R9    // t=2
	LEAQ (R9)(R11*1), R10   // t=3
	LEAQ (R10)(R11*1), R12  // t=4
	LEAQ (R12)(R11*1), R13  // t=5
	LEAQ (R13)(R11*1), R14  // t=6
	LEAQ (R14)(R11*1), R15  // t=7

le_rowloop:
	XORQ BX, BX
	VXORPS Y0, Y0, Y0
	VXORPS Y1, Y1, Y1
	VXORPS Y2, Y2, Y2
	VXORPS Y3, Y3, Y3
	VXORPS Y4, Y4, Y4
	VXORPS Y5, Y5, Y5
	VXORPS Y6, Y6, Y6
	VXORPS Y7, Y7, Y7

le_colloop:
	VPMOVSXBD (SI)(BX*1), Y8
	VCVTDQ2PS Y8, Y8
	VFMADD231PS (DI)(BX*4), Y8, Y0
	VFMADD231PS (R8)(BX*4), Y8, Y1
	VFMADD231PS (R9)(BX*4), Y8, Y2
	VFMADD231PS (R10)(BX*4), Y8, Y3
	VFMADD231PS (R12)(BX*4), Y8, Y4
	VFMADD231PS (R13)(BX*4), Y8, Y5
	VFMADD231PS (R14)(BX*4), Y8, Y6
	VFMADD231PS (R15)(BX*4), Y8, Y7
	ADDQ $8, BX
	CMPQ BX, CX
	JL le_colloop

	VHADDPS Y1, Y0, Y0
	VHADDPS Y3, Y2, Y2
	VHADDPS Y2, Y0, Y0
	VEXTRACTF128 $1, Y0, X1
	VADDPS X1, X0, X0

	VHADDPS Y5, Y4, Y4
	VHADDPS Y7, Y6, Y6
	VHADDPS Y6, Y4, Y4
	VEXTRACTF128 $1, Y4, X5
	VADDPS X5, X4, X4

	MOVQ 0(SP), AX
	VBROADCASTSS (AX), X14
	ADDQ $4, AX
	MOVQ AX, 0(SP)
	VMULPS X14, X0, X0
	VMULPS X14, X4, X4

	MOVQ 8(SP), AX
	TESTQ AX, AX
	JZ le_nobias
	VBROADCASTSS (AX), X15
	ADDQ $4, AX
	MOVQ AX, 8(SP)
	VADDPS X15, X0, X0
	VADDPS X15, X4, X4
le_nobias:
	MOVQ 24(SP), AX         // outStride = rows * 4
	MOVQ DX, BX
	VMOVSS X0, (BX)
	ADDQ AX, BX
	VEXTRACTPS $1, X0, (BX)
	ADDQ AX, BX
	VEXTRACTPS $2, X0, (BX)
	ADDQ AX, BX
	VEXTRACTPS $3, X0, (BX)
	ADDQ AX, BX
	VMOVSS X4, (BX)
	ADDQ AX, BX
	VEXTRACTPS $1, X4, (BX)
	ADDQ AX, BX
	VEXTRACTPS $2, X4, (BX)
	ADDQ AX, BX
	VEXTRACTPS $3, X4, (BX)

	ADDQ CX, SI
	ADDQ $4, DX
	DECQ 16(SP)
	JNZ le_rowloop

	VZEROUPPER
	RET

// Constants for Abramowitz & Stegun 7.1.26 erf(z) in AVX2 float32 (max error 1.5e-7).
DATA geluConst<>+0(SB)/4, $0x3f3504f3   // 1/sqrt(2) = 0.70710678
DATA geluConst<>+4(SB)/4, $0x3ea7ba05   // p = 0.3275911
DATA geluConst<>+8(SB)/4, $0x3f87dc22   // a5 =  1.061405429
DATA geluConst<>+12(SB)/4, $0xbfba00e3  // a4 = -1.453152027
DATA geluConst<>+16(SB)/4, $0x3fb5f0e2  // a3 =  1.421413741
DATA geluConst<>+20(SB)/4, $0xbe91a98e  // a2 = -0.284496736
DATA geluConst<>+24(SB)/4, $0x3e827906  // a1 =  0.254829592
DATA geluConst<>+28(SB)/4, $0x3f000000  // 0.5
GLOBL geluConst<>(SB), RODATA, $32

// func geluSliceAVX(x *float32, n8 int)
// Exact GELU in place: x * 0.5 * (1 + erf(x / sqrt(2))), caller guarantees n8 >= 8 && n8%8 == 0.
TEXT ·geluSliceAVX(SB), NOSPLIT, $0-16
	MOVQ x+0(FP), SI
	MOVQ n8+8(FP), CX
	SHLQ $2, CX

	LEAQ expConst<>(SB), R11
	LEAQ geluConst<>(SB), R12
	VBROADCASTSS 40(R11), Y10  // 1.0
	VBROADCASTSS 52(R11), Y11  // sign mask
	VBROADCASTSS 48(R11), Y12  // abs mask
	VBROADCASTSS 0(R12), Y13   // 1/sqrt(2)
	VBROADCASTSS 28(R12), Y14  // 0.5

	XORQ BX, BX

gelu_loop:
	VMOVUPS (SI)(BX*1), Y5      // x
	VANDPS Y11, Y5, Y6          // sign(x)
	VANDPS Y12, Y5, Y7          // |x|
	VMULPS Y13, Y7, Y7          // z = |x| / sqrt(2)

	// t = 1 / (1 + p*z)
	VBROADCASTSS 4(R12), Y8
	VFMADD213PS Y10, Y7, Y8     // 1 + p*z
	VDIVPS Y8, Y10, Y8          // Y8 = t

	// poly(t) = (((((a5*t + a4)*t + a3)*t + a2)*t + a1)*t)
	VBROADCASTSS 8(R12), Y9     // a5
	VBROADCASTSS 12(R12), Y1
	VFMADD213PS Y1, Y8, Y9
	VBROADCASTSS 16(R12), Y1
	VFMADD213PS Y1, Y8, Y9
	VBROADCASTSS 20(R12), Y1
	VFMADD213PS Y1, Y8, Y9
	VBROADCASTSS 24(R12), Y1
	VFMADD213PS Y1, Y8, Y9
	VMULPS Y8, Y9, Y9           // Y9 = poly(t)

	// e = exp(-z*z)
	VMULPS Y7, Y7, Y0
	VXORPS Y11, Y0, Y0          // -z^2
	FAST_EXP_Y0                 // Y0 = exp(-z^2)

	// |erf(z)| = 1 - poly(t) * exp(-z^2)
	VMOVAPS Y10, Y1
	VFNMADD231PS Y9, Y0, Y1     // Y1 = 1 - poly(t)*exp(-z^2) = erf(|z|)
	VXORPS Y6, Y1, Y1           // erf(x/sqrt(2))
	VADDPS Y10, Y1, Y1          // 1 + erf(x/sqrt(2))
	VMULPS Y14, Y5, Y5          // 0.5 * x
	VMULPS Y1, Y5, Y5           // 0.5 * x * (1 + erf(x/sqrt(2)))
	VMOVUPS Y5, (SI)(BX*1)

	ADDQ $32, BX
	CMPQ BX, CX
	JL gelu_loop

	VZEROUPPER
	RET
