//go:build !expr_unsafe_runtime

package runtime

import (
	"reflect"
)

func FetchArrayItem(array reflect.Value, index int) any {
	return array.Index(index).Interface()
}
