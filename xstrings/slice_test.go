package xstrings

import (
	"math"
	"slices"
	"testing"
)

func TestToNumberSlice(t *testing.T) {
	t.Run("uint64最大值", func(t *testing.T) {
		got := ToNumberSlice("1,18446744073709551615,2", ",", uint64(0))
		want := []uint64{1, math.MaxUint64, 2}
		if !slices.Equal(got, want) {
			t.Errorf("ToNumberSlice = %v, want %v", got, want)
		}
	})

	t.Run("uint8跳过越界值和负数", func(t *testing.T) {
		got := ToNumberSlice("0,255,256,-1,7", ",", uint8(0))
		want := []uint8{0, 255, 7}
		if !slices.Equal(got, want) {
			t.Errorf("ToNumberSlice = %v, want %v", got, want)
		}
	})

	t.Run("int8上下界", func(t *testing.T) {
		got := ToNumberSlice("-129,-128,0,+127,128", ",", int8(0))
		want := []int8{-128, 0, 127}
		if !slices.Equal(got, want) {
			t.Errorf("ToNumberSlice = %v, want %v", got, want)
		}
	})

	t.Run("具名无符号整数与前导加号", func(t *testing.T) {
		type ID uint64
		got := ToNumberSlice("\t+42 |++3|+18446744073709551615|18446744073709551616|bad||7", "|", ID(0))
		want := []ID{42, math.MaxUint64, 7}
		if !slices.Equal(got, want) {
			t.Errorf("ToNumberSlice = %v, want %v", got, want)
		}
	})

	t.Run("浮点数按目标精度解析", func(t *testing.T) {
		const input = "1.5,1e40,bad,-2"
		if got := ToNumberSlice(input, ",", float32(0)); !slices.Equal(got, []float32{1.5, -2}) {
			t.Errorf("float32 = %v, want [1.5 -2]", got)
		}
		if got := ToFloat64Slice(input, ","); !slices.Equal(got, []float64{1.5, 1e40, -2}) {
			t.Errorf("float64 = %v, want [1.5 1e40 -2]", got)
		}
	})
}
