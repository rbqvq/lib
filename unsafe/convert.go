package unsafe

import (
	"reflect"

	libcopy "gitlab.com/CoiaPrant/lib/unsafe/internal/copy"
)

// Convert creates a value of type T by copying as much data as possible from from.
//
// The conversion follows these rules:
//
//   - Values are assigned directly when assignable.
//   - Standard reflect conversions are applied when possible.
//   - Structs, arrays, slices and pointers are copied recursively.
//   - Struct fields are matched by name.
//   - Unexported struct fields are accessed using unsafe.
//   - Numeric values may be converted between different numeric types.
//
// Maps, channels, functions and interface values are not recursively copied.
func Convert[T any](from any) (to T) {
	src := reflect.ValueOf(from)
	if !src.IsValid() {
		return
	}
	if !src.CanAddr() {
		v := reflect.New(src.Type()).Elem()
		v.Set(src)
		src = v
	}
	libcopy.Copy(reflect.ValueOf(&to).Elem(), src)
	return
}
