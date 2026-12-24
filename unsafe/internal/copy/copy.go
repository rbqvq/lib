package libcopy

import "reflect"

func isNumericKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Uintptr,
		reflect.Float32, reflect.Float64,
		reflect.Complex64, reflect.Complex128:
		return true
	default:
		return false
	}
}

func isStringOrSlice(kind reflect.Kind) bool {
	return kind == reflect.String || kind == reflect.Slice
}

func isConvertible(dst, src reflect.Type) bool {
	// An interface accepts any type that implements it.
	if src.AssignableTo(dst) {
		return true
	}

	a, b := dst.Kind(), src.Kind()
	if a == b {
		return true
	}

	// Note that this excludes the conversion of integers to strings.
	return isNumericKind(a) && isNumericKind(b) ||
		isStringOrSlice(a) && isStringOrSlice(b)
}

func copy(dst, src reflect.Value) {
	srcType := src.Type()
	dstType := dst.Type()
	if srcType.AssignableTo(dstType) {
		dst.Set(src)
		return
	}

	if srcType.ConvertibleTo(dstType) {
		dst.Set(src.Convert(dstType))
		return
	}

	if src.Kind() != dst.Kind() {
		return
	}

	switch src.Kind() {
	case reflect.Chan, reflect.Map, reflect.Interface, reflect.Func:
		return

	case reflect.Struct:
		srcType := src.Type()
		for i := range srcType.NumField() {
			field := srcType.Field(i)

			dstField, ok := dstType.FieldByName(field.Name)
			if !ok {
				continue
			}

			// The field may be promoted from a nil embedded pointer.
			dst, err := dst.FieldByIndexErr(dstField.Index)
			if err != nil {
				continue
			}

			src := src.Field(i)
			if dst.CanSet() {
				Copy(dst, src)
				continue
			}

			dst = reflect.NewAt(dst.Type(), dst.Addr().UnsafePointer()).Elem()
			src = reflect.NewAt(field.Type, src.Addr().UnsafePointer()).Elem()
			Copy(dst, src)
		}
	case reflect.Array:
		if !isConvertible(dstType.Elem(), srcType.Elem()) {
			return
		}

		for i := range min(src.Len(), dst.Len()) {
			copy(dst.Index(i), src.Index(i))
		}
	case reflect.Slice:
		if src.IsNil() || !isConvertible(dstType.Elem(), srcType.Elem()) {
			return
		}

		dst.Set(reflect.MakeSlice(dst.Type(), src.Len(), src.Cap()))
		for i := range src.Len() {
			copy(dst.Index(i), src.Index(i))
		}
	case reflect.Pointer:
		if src.IsNil() {
			return
		}

		dst.Set(reflect.New(dst.Type().Elem()))
		Copy(dst.Elem(), src.Elem())
	}
}

func Copy(dst, src reflect.Value) {
	if !isConvertible(dst.Type(), src.Type()) {
		return
	}

	copy(dst, src)
}
