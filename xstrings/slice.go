package xstrings

import (
	"github.com/wbylovesun/xutils/types"
	"reflect"
	"strconv"
	"strings"
)

// ToNumberSlice 按目标类型解析数值，跳过格式错误或超出范围的片段。
func ToNumberSlice[T types.Number](str string, separation string, to T) []T {
	splits := strings.Split(str, separation)
	var slice = make([]T, 0, len(splits))
	typ := reflect.TypeOf(to)
	kind, bits := typ.Kind(), typ.Bits()
	for _, split := range splits {
		if kind == reflect.Float32 || kind == reflect.Float64 {
			slice = convertFloat(slice, split, bits)
			continue
		}

		v := strings.Trim(split, " \r\n\t\b")
		switch kind {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if n, err := strconv.ParseInt(v, 10, bits); err == nil {
				slice = append(slice, T(n))
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			// ParseUint 不接受符号，保留原先允许的单个前导加号。
			if n, err := strconv.ParseUint(strings.TrimPrefix(v, "+"), 10, bits); err == nil {
				slice = append(slice, T(n))
			}
		}
	}
	return slice
}

func convertFloat[T types.Number](slice []T, v string, bitsize int) []T {
	f, err := strconv.ParseFloat(v, bitsize)
	if err != nil {
		return slice
	}
	slice = append(slice, T(f))
	return slice
}

func ToIntSlice(str string, separation string) []int {
	return ToNumberSlice(str, separation, int(0))
}

func ToFloat64Slice(str string, separation string) []float64 {
	return ToNumberSlice(str, separation, float64(0))
}

func ToStringSlice(str string, separation string) []string {
	splits := strings.Split(str, separation)
	return splits
}
