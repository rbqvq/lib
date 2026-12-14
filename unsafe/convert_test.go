package unsafe

import (
	"reflect"
	"testing"
)

func TestConvertNumeric(t *testing.T) {
	got := Convert[float64](42)
	if got != 42 {
		t.Fatalf("want 42, got %v", got)
	}
}

func TestConvertStruct(t *testing.T) {
	type A struct {
		X int
		Y string
	}
	type B struct {
		X float64
		Y string
	}

	want := B{X: 7, Y: "hello"}
	got := Convert[B](A{X: 7, Y: "hello"})

	if got != want {
		t.Fatalf("want %+v, got %+v", want, got)
	}
}

func TestConvertNumericStruct(t *testing.T) {
	type A struct{ X int }
	type B struct{ X float64 }

	got := Convert[B](A{X: 5})
	if got.X != 5 {
		t.Fatalf("want 5, got %v", got.X)
	}
}

func TestConvertUnexportedField(t *testing.T) {
	type A struct {
		name string
		Age  int
	}
	type B struct {
		name string
		Age  int
	}

	want := B{name: "Alice", Age: 30}
	got := Convert[B](A{name: "Alice", Age: 30})

	if got != want {
		t.Fatalf("want %+v, got %+v", want, got)
	}
}

func TestConvertNestedStruct(t *testing.T) {
	type ItemA struct {
		X int
		Y string
	}
	type ItemsA struct {
		Items []ItemA
	}
	type A struct {
		name string
		Ptr  *ItemsA
	}

	type ItemB struct {
		X int64
		Y string
	}
	type ItemsB struct {
		Items []ItemB
	}
	type B struct {
		name string
		Ptr  *ItemsB
	}

	src := A{
		name: "root",
		Ptr: &ItemsA{
			Items: []ItemA{
				{X: 10, Y: "a"},
				{X: 20, Y: "b"},
			},
		},
	}

	got := Convert[B](src)

	if got.name != "root" {
		t.Fatalf("want root, got %q", got.name)
	}
	if got.Ptr == nil {
		t.Fatal("Ptr is nil")
	}

	want := []ItemB{
		{X: 10, Y: "a"},
		{X: 20, Y: "b"},
	}

	if !reflect.DeepEqual(got.Ptr.Items, want) {
		t.Fatalf("want %+v, got %+v", want, got.Ptr.Items)
	}
}

func TestConvertArray(t *testing.T) {
	want := [3]float32{1, 2, 3}
	got := Convert[[3]float32]([3]int{1, 2, 3})

	if got != want {
		t.Fatalf("want %v, got %v", want, got)
	}
}

func TestConvertArrayDifferentLength(t *testing.T) {
	want := [2]int{1, 2}
	got := Convert[[2]int]([5]int{1, 2, 3, 4, 5})

	if got != want {
		t.Fatalf("want %v, got %v", want, got)
	}
}

func TestConvertSlice(t *testing.T) {
	want := []float64{1, 2, 3}
	got := Convert[[]float64]([]int{1, 2, 3})

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}

func TestConvertEmptySlice(t *testing.T) {
	src := []*int{}
	got := Convert[[]*int](src)

	if got == nil {
		t.Fatal("expected non-nil slice")
	}
	if len(got) != 0 {
		t.Fatalf("want empty slice, got %v", got)
	}
}

func TestConvertNilSlice(t *testing.T) {
	var src []*int
	got := Convert[[]*int](src)

	if got != nil {
		t.Fatalf("want nil, got %v", got)
	}
}

func TestConvertSliceOfPointers(t *testing.T) {
	want := []*int{new(int), new(int), new(int)}
	*want[0], *want[1], *want[2] = 1, 2, 3

	got := Convert[[]*int](want)

	if len(got) != len(want) {
		t.Fatalf("want len %d, got %d", len(want), len(got))
	}

	for i := range want {
		if got[i] == nil {
			t.Fatalf("[%d] is nil", i)
		}
		if *got[i] != *want[i] {
			t.Fatalf("[%d]: want %d, got %d", i, *want[i], *got[i])
		}
	}
}

func TestConvertPointer(t *testing.T) {
	x := 5
	got := Convert[*float64](&x)

	if got == nil {
		t.Fatal("got nil")
	}
	if *got != 5 {
		t.Fatalf("want 5, got %v", *got)
	}
}

func TestConvertNilPointer(t *testing.T) {
	var src *int
	got := Convert[*float64](src)

	if got != nil {
		t.Fatalf("want nil, got %v", got)
	}
}

func TestConvertPointerPointer(t *testing.T) {
	type A struct{ X int }
	type B struct{ X int64 }

	a := &A{X: 10}
	src := &a

	got := Convert[**B](src)

	if got == nil || *got == nil {
		t.Fatal("unexpected nil")
	}
	if (**got).X != 10 {
		t.Fatalf("want 10, got %d", (**got).X)
	}
}

func TestConvertMissingField(t *testing.T) {
	type A struct {
		A int
		B string
	}
	type B struct {
		A int
	}

	got := Convert[B](A{A: 10, B: "ignored"})

	if got.A != 10 {
		t.Fatalf("want 10, got %d", got.A)
	}
}

func TestConvertExtraField(t *testing.T) {
	type A struct{ A int }
	type B struct {
		A int
		B string
	}

	want := B{A: 10}
	got := Convert[B](A{A: 10})

	if got != want {
		t.Fatalf("want %+v, got %+v", want, got)
	}
}

func TestConvertZeroValue(t *testing.T) {
	type A struct{}
	type B struct{}

	got := Convert[B](A{})
	if got != (B{}) {
		t.Fatal("unexpected value")
	}
}

func TestConvertIncompatibleSlice(t *testing.T) {
	got := Convert[[]string]([]int{1, 2})
	if got != nil {
		t.Fatalf("want nil, got %v", got)
	}
}
