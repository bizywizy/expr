//go:build expr_unsafe_runtime

package runtime_test

import (
	"reflect"
	"testing"

	"github.com/expr-lang/expr/vm/runtime"
)

func fetchArrayItemSafe(array reflect.Value, index int) any {
	return array.Index(index).Interface()
}

func TestFetchArrayItemConsistency(t *testing.T) {
	tests := []struct {
		name  string
		array any
		test  func(t *testing.T, v reflect.Value)
	}{
		{
			name:  "int_slice",
			array: []int{1, 2, 3, 4, 5},
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					if safe != unsafe {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
		{
			name:  "string_slice",
			array: []string{"hello", "world", "test", "data"},
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					if safe != unsafe {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
		{
			name:  "float64_slice",
			array: []float64{1.1, 2.2, 3.3, 4.4, 5.5},
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					if safe != unsafe {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
		{
			name:  "bool_slice",
			array: []bool{true, false, true, false},
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					if safe != unsafe {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
		{
			name:  "interface_slice",
			array: []interface{}{1, "hello", 3.14, true, nil},
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					if safe != unsafe {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
		{
			name: "struct_slice",
			array: []struct {
				Name string
				Age  int
			}{
				{"Alice", 30},
				{"Bob", 25},
				{"Charlie", 35},
			},
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					// Compare struct fields
					safeVal := reflect.ValueOf(safe)
					unsafeVal := reflect.ValueOf(unsafe)
					if safeVal.Field(0).String() != unsafeVal.Field(0).String() ||
						safeVal.Field(1).Int() != unsafeVal.Field(1).Int() {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
		{
			name: "pointer_slice",
			array: func() []*int {
				a, b, c := 1, 2, 3
				return []*int{&a, &b, &c, nil}
			}(),
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					safePtr := safe.(*int)
					unsafePtr := unsafe.(*int)
					if safePtr == nil && unsafePtr == nil {
						continue
					}
					if safePtr == nil || unsafePtr == nil {
						t.Errorf("index %d: nil mismatch safe=%v, unsafe=%v", i, safe, unsafe)
						continue
					}
					if *safePtr != *unsafePtr {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, *safePtr, *unsafePtr)
					}
				}
			},
		},
		{
			name: "map_slice",
			array: []map[string]int{
				{"a": 1, "b": 2},
				{"c": 3, "d": 4},
				nil,
			},
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					safeMap := safe.(map[string]int)
					unsafeMap := unsafe.(map[string]int)
					if len(safeMap) != len(unsafeMap) {
						t.Errorf("index %d: map length mismatch safe=%d, unsafe=%d", i, len(safeMap), len(unsafeMap))
						continue
					}
					for k, v := range safeMap {
						if unsafeMap[k] != v {
							t.Errorf("index %d, key %s: safe=%v, unsafe=%v", i, k, v, unsafeMap[k])
						}
					}
				}
			},
		},
		{
			name: "nested_slice",
			array: [][]int{
				{1, 2, 3},
				{4, 5, 6},
				{},
				nil,
			},
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					safeSlice := safe.([]int)
					unsafeSlice := unsafe.([]int)
					if len(safeSlice) != len(unsafeSlice) {
						t.Errorf("index %d: slice length mismatch safe=%d, unsafe=%d", i, len(safeSlice), len(unsafeSlice))
						continue
					}
					for j := range safeSlice {
						if safeSlice[j] != unsafeSlice[j] {
							t.Errorf("index [%d][%d]: safe=%v, unsafe=%v", i, j, safeSlice[j], unsafeSlice[j])
						}
					}
				}
			},
		},
		{
			name:  "empty_slice",
			array: []int{},
			test: func(t *testing.T, v reflect.Value) {
				// Should handle empty slice without issues
				if v.Len() != 0 {
					t.Errorf("expected empty slice, got length %d", v.Len())
				}
			},
		},
		{
			name:  "single_element",
			array: []string{"only"},
			test: func(t *testing.T, v reflect.Value) {
				safe := fetchArrayItemSafe(v, 0)
				unsafe := runtime.FetchArrayItem(v, 0)
				if safe != unsafe {
					t.Errorf("single element: safe=%v, unsafe=%v", safe, unsafe)
				}
			},
		},
		{
			name: "large_slice",
			array: func() []int {
				s := make([]int, 1000)
				for i := range s {
					s[i] = i
				}
				return s
			}(),
			test: func(t *testing.T, v reflect.Value) {
				// Test first, middle, and last elements
				indices := []int{0, v.Len() / 2, v.Len() - 1}
				for _, i := range indices {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					if safe != unsafe {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
		{
			name:  "byte_slice",
			array: []byte("hello world"),
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					if safe.(byte) != unsafe.(byte) {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
		{
			name:  "rune_slice",
			array: []rune("Hello, 世界"),
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					if safe.(rune) != unsafe.(rune) {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
		{
			name:  "array_not_slice",
			array: [5]int{10, 20, 30, 40, 50},
			test: func(t *testing.T, v reflect.Value) {
				for i := 0; i < v.Len(); i++ {
					safe := fetchArrayItemSafe(v, i)
					unsafe := runtime.FetchArrayItem(v, i)
					if safe != unsafe {
						t.Errorf("index %d: safe=%v, unsafe=%v", i, safe, unsafe)
					}
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := reflect.ValueOf(tt.array)
			tt.test(t, v)
		})
	}
}

func TestFetchArrayItemTypes(t *testing.T) {
	// Test that types are preserved correctly
	tests := []struct {
		name     string
		array    any
		index    int
		expected any
	}{
		{"int", []int{42}, 0, 42},
		{"int8", []int8{127}, 0, int8(127)},
		{"int16", []int16{32767}, 0, int16(32767)},
		{"int32", []int32{2147483647}, 0, int32(2147483647)},
		{"int64", []int64{9223372036854775807}, 0, int64(9223372036854775807)},
		{"uint", []uint{42}, 0, uint(42)},
		{"uint8", []uint8{255}, 0, uint8(255)},
		{"uint16", []uint16{65535}, 0, uint16(65535)},
		{"uint32", []uint32{4294967295}, 0, uint32(4294967295)},
		{"uint64", []uint64{18446744073709551615}, 0, uint64(18446744073709551615)},
		{"float32", []float32{3.14}, 0, float32(3.14)},
		{"float64", []float64{3.14159265359}, 0, float64(3.14159265359)},
		{"complex64", []complex64{complex(1, 2)}, 0, complex64(complex(1, 2))},
		{"complex128", []complex128{complex(3, 4)}, 0, complex128(complex(3, 4))},
		{"string", []string{"hello"}, 0, "hello"},
		{"bool", []bool{true}, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := reflect.ValueOf(tt.array)
			result := runtime.FetchArrayItem(v, tt.index)

			// Check both value and type
			if result != tt.expected {
				t.Errorf("value mismatch: got %v, want %v", result, tt.expected)
			}

			// Verify type is exactly the same
			gotType := reflect.TypeOf(result)
			wantType := reflect.TypeOf(tt.expected)
			if gotType != wantType {
				t.Errorf("type mismatch: got %v, want %v", gotType, wantType)
			}
		})
	}
}

func BenchmarkFetchArrayItem(b *testing.B) {
	sizes := []int{1, 10, 100, 1000}

	for _, size := range sizes {
		slice := make([]int, size)
		for i := range slice {
			slice[i] = i
		}
		v := reflect.ValueOf(slice)

		b.Run("size_"+string(rune(size))+"_safe", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				for j := 0; j < size; j++ {
					_ = fetchArrayItemSafe(v, j)
				}
			}
		})

		b.Run("size_"+string(rune(size))+"_runtime", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				for j := 0; j < size; j++ {
					_ = runtime.FetchArrayItem(v, j)
				}
			}
		})
	}
}
