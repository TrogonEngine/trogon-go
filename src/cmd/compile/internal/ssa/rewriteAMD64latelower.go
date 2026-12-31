// Code generated from _gen/AMD64latelower.rules using 'go generate'; DO NOT EDIT.

package ssa

import "internal/buildcfg"
import "math"
import "cmd/compile/internal/base"

func rewriteValueAMD64latelower(v *Value) bool {
	switch v.Op {
	case OpAMD64CVTSD2SS:
		return rewriteValueAMD64latelower_OpAMD64CVTSD2SS(v)
	case OpAMD64MOVBQZX:
		return rewriteValueAMD64latelower_OpAMD64MOVBQZX(v)
	case OpAMD64MOVLQZX:
		return rewriteValueAMD64latelower_OpAMD64MOVLQZX(v)
	case OpAMD64MOVWQZX:
		return rewriteValueAMD64latelower_OpAMD64MOVWQZX(v)
	case OpAMD64SARL:
		return rewriteValueAMD64latelower_OpAMD64SARL(v)
	case OpAMD64SARQ:
		return rewriteValueAMD64latelower_OpAMD64SARQ(v)
	case OpAMD64SHLL:
		return rewriteValueAMD64latelower_OpAMD64SHLL(v)
	case OpAMD64SHLQ:
		return rewriteValueAMD64latelower_OpAMD64SHLQ(v)
	case OpAMD64SHRL:
		return rewriteValueAMD64latelower_OpAMD64SHRL(v)
	case OpAMD64SHRQ:
		return rewriteValueAMD64latelower_OpAMD64SHRQ(v)
	case OpAMD64VBROADCASTSD256:
		return rewriteValueAMD64latelower_OpAMD64VBROADCASTSD256(v)
	case OpAMD64VBROADCASTSD512:
		return rewriteValueAMD64latelower_OpAMD64VBROADCASTSD512(v)
	case OpAMD64VBROADCASTSS128:
		return rewriteValueAMD64latelower_OpAMD64VBROADCASTSS128(v)
	case OpAMD64VBROADCASTSS256:
		return rewriteValueAMD64latelower_OpAMD64VBROADCASTSS256(v)
	case OpAMD64VBROADCASTSS512:
		return rewriteValueAMD64latelower_OpAMD64VBROADCASTSS512(v)
	case OpAMD64VPBROADCASTQ128:
		return rewriteValueAMD64latelower_OpAMD64VPBROADCASTQ128(v)
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64CVTSD2SS(v *Value) bool {
	v_0 := v.Args[0]
	b := v.Block
	config := b.Func.Config
	typ := &b.Func.Config.Types
	// match: (CVTSD2SS (MOVQi2f (BTRQconst [63] (MOVQf2i (CVTSS2SD x)))))
	// cond: base.Debug.TrogonAbs != 0 && config.optimize
	// result: (ANDPS (ADDSS <typ.Float32> x (MOVSSconst <typ.Float32> [0])) (MOVSDconst <typ.Float64> [math.Float64frombits(0x7fffffff)]))
	for {
		if v_0.Op != OpAMD64MOVQi2f {
			break
		}
		v_0_0 := v_0.Args[0]
		if v_0_0.Op != OpAMD64BTRQconst || auxIntToInt8(v_0_0.AuxInt) != 63 {
			break
		}
		v_0_0_0 := v_0_0.Args[0]
		if v_0_0_0.Op != OpAMD64MOVQf2i {
			break
		}
		v_0_0_0_0 := v_0_0_0.Args[0]
		if v_0_0_0_0.Op != OpAMD64CVTSS2SD {
			break
		}
		x := v_0_0_0_0.Args[0]
		if !(base.Debug.TrogonAbs != 0 && config.optimize) {
			break
		}
		v.reset(OpAMD64ANDPS)
		v0 := b.NewValue0(v.Pos, OpAMD64ADDSS, typ.Float32)
		v1 := b.NewValue0(v.Pos, OpAMD64MOVSSconst, typ.Float32)
		v1.AuxInt = float32ToAuxInt(0)
		v0.AddArg2(x, v1)
		v2 := b.NewValue0(v.Pos, OpAMD64MOVSDconst, typ.Float64)
		v2.AuxInt = float64ToAuxInt(math.Float64frombits(0x7fffffff))
		v.AddArg2(v0, v2)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64MOVBQZX(v *Value) bool {
	v_0 := v.Args[0]
	// match: (MOVBQZX x)
	// cond: ZeroUpper56Bits(x,3)
	// result: x
	for {
		x := v_0
		if !(ZeroUpper56Bits(x, 3)) {
			break
		}
		v.copyOf(x)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64MOVLQZX(v *Value) bool {
	v_0 := v.Args[0]
	// match: (MOVLQZX x)
	// cond: ZeroUpper32Bits(x,3)
	// result: x
	for {
		x := v_0
		if !(ZeroUpper32Bits(x, 3)) {
			break
		}
		v.copyOf(x)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64MOVWQZX(v *Value) bool {
	v_0 := v.Args[0]
	// match: (MOVWQZX x)
	// cond: ZeroUpper48Bits(x,3)
	// result: x
	for {
		x := v_0
		if !(ZeroUpper48Bits(x, 3)) {
			break
		}
		v.copyOf(x)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64SARL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SARL x y)
	// cond: buildcfg.GOAMD64 >= 3
	// result: (SARXL x y)
	for {
		x := v_0
		y := v_1
		if !(buildcfg.GOAMD64 >= 3) {
			break
		}
		v.reset(OpAMD64SARXL)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64SARQ(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SARQ x y)
	// cond: buildcfg.GOAMD64 >= 3
	// result: (SARXQ x y)
	for {
		x := v_0
		y := v_1
		if !(buildcfg.GOAMD64 >= 3) {
			break
		}
		v.reset(OpAMD64SARXQ)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64SHLL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SHLL x y)
	// cond: buildcfg.GOAMD64 >= 3
	// result: (SHLXL x y)
	for {
		x := v_0
		y := v_1
		if !(buildcfg.GOAMD64 >= 3) {
			break
		}
		v.reset(OpAMD64SHLXL)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64SHLQ(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SHLQ x y)
	// cond: buildcfg.GOAMD64 >= 3
	// result: (SHLXQ x y)
	for {
		x := v_0
		y := v_1
		if !(buildcfg.GOAMD64 >= 3) {
			break
		}
		v.reset(OpAMD64SHLXQ)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64SHRL(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SHRL x y)
	// cond: buildcfg.GOAMD64 >= 3
	// result: (SHRXL x y)
	for {
		x := v_0
		y := v_1
		if !(buildcfg.GOAMD64 >= 3) {
			break
		}
		v.reset(OpAMD64SHRXL)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64SHRQ(v *Value) bool {
	v_1 := v.Args[1]
	v_0 := v.Args[0]
	// match: (SHRQ x y)
	// cond: buildcfg.GOAMD64 >= 3
	// result: (SHRXQ x y)
	for {
		x := v_0
		y := v_1
		if !(buildcfg.GOAMD64 >= 3) {
			break
		}
		v.reset(OpAMD64SHRXQ)
		v.AddArg2(x, y)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64VBROADCASTSD256(v *Value) bool {
	v_0 := v.Args[0]
	// match: (VBROADCASTSD256 (VMOVSDf2v x))
	// result: (VBROADCASTSD256 x)
	for {
		if v_0.Op != OpAMD64VMOVSDf2v {
			break
		}
		x := v_0.Args[0]
		v.reset(OpAMD64VBROADCASTSD256)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64VBROADCASTSD512(v *Value) bool {
	v_0 := v.Args[0]
	// match: (VBROADCASTSD512 (VMOVSDf2v x))
	// result: (VBROADCASTSD512 x)
	for {
		if v_0.Op != OpAMD64VMOVSDf2v {
			break
		}
		x := v_0.Args[0]
		v.reset(OpAMD64VBROADCASTSD512)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64VBROADCASTSS128(v *Value) bool {
	v_0 := v.Args[0]
	// match: (VBROADCASTSS128 (VMOVSSf2v x))
	// result: (VBROADCASTSS128 x)
	for {
		if v_0.Op != OpAMD64VMOVSSf2v {
			break
		}
		x := v_0.Args[0]
		v.reset(OpAMD64VBROADCASTSS128)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64VBROADCASTSS256(v *Value) bool {
	v_0 := v.Args[0]
	// match: (VBROADCASTSS256 (VMOVSSf2v x))
	// result: (VBROADCASTSS256 x)
	for {
		if v_0.Op != OpAMD64VMOVSSf2v {
			break
		}
		x := v_0.Args[0]
		v.reset(OpAMD64VBROADCASTSS256)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64VBROADCASTSS512(v *Value) bool {
	v_0 := v.Args[0]
	// match: (VBROADCASTSS512 (VMOVSSf2v x))
	// result: (VBROADCASTSS512 x)
	for {
		if v_0.Op != OpAMD64VMOVSSf2v {
			break
		}
		x := v_0.Args[0]
		v.reset(OpAMD64VBROADCASTSS512)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteValueAMD64latelower_OpAMD64VPBROADCASTQ128(v *Value) bool {
	v_0 := v.Args[0]
	// match: (VPBROADCASTQ128 (VMOVSDf2v x))
	// result: (VPBROADCASTQ128 x)
	for {
		if v_0.Op != OpAMD64VMOVSDf2v {
			break
		}
		x := v_0.Args[0]
		v.reset(OpAMD64VPBROADCASTQ128)
		v.AddArg(x)
		return true
	}
	return false
}
func rewriteBlockAMD64latelower(b *Block) bool {
	return false
}
