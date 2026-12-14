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

func isConvertible(a, b reflect.Kind) bool {
	if a == b {
		return true
	}

	if !isNumericKind(a) {
		return false
	}

	if !isNumericKind(b) {
		return false
	}

	return true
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

	switch src.Kind() {
	case reflect.Chan, reflect.Map, reflect.Interface, reflect.Func:
		return

	case reflect.Struct:
		srcType := src.Type()
		for i := range srcType.NumField() {
			field := srcType.Field(i)

			dst := dst.FieldByName(field.Name)
			if !dst.IsValid() {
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
		if !isConvertible(srcType.Elem().Kind(), dstType.Elem().Kind()) {
			return
		}

		for i := range min(src.Len(), dst.Len()) {
			copy(dst.Index(i), src.Index(i))
		}
	case reflect.Slice:
		if src.IsNil() || !isConvertible(srcType.Elem().Kind(), dstType.Elem().Kind()) {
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
	if !isConvertible(dst.Kind(), src.Kind()) {
		return
	}

	copy(dst, src)
}
