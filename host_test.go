package evie_test

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"strings"
	"testing"

	"github.com/hxkhan/evie"
	"github.com/hxkhan/evie/vm"
)

// vec is a host type with operators, fields, subscripts and iteration
type vec struct{ X, Y float64 }

// ratio is a host type with an operator that takes only ratios, so a ratio times
// a vec falls through to vec's operator
type ratio struct{ f float64 }

var (
	Vec   = vm.NewHostType[vec]("Vec")
	Ratio = vm.NewHostType[ratio]("Ratio")
)

func init() {
	Vec.Constructor(2, func(c vm.Call) (vm.Value, error) {
		x, err := c.Number(0)
		if err != nil {
			return vm.Value{}, err
		}
		y, err := c.Number(1)
		if err != nil {
			return vm.Value{}, err
		}
		return Vec.Wrap(vec{x, y}), nil
	})
	Vec.String = func(v vec) string { return fmt.Sprintf("Vec(%g, %g)", v.X, v.Y) }

	both := func(f func(a, b vec) vec) func(a, b vm.Value) (vm.Value, error) {
		return func(a, b vm.Value) (vm.Value, error) {
			x, ok1 := Vec.Unwrap(a)
			y, ok2 := Vec.Unwrap(b)
			if !ok1 || !ok2 {
				return vm.Value{}, errors.ErrUnsupported
			}
			return Vec.Wrap(f(x, y)), nil
		}
	}
	Vec.Binary(vm.OpAdd, both(func(a, b vec) vec { return vec{a.X + b.X, a.Y + b.Y} }))
	Vec.Binary(vm.OpSub, both(func(a, b vec) vec { return vec{a.X - b.X, a.Y - b.Y} }))
	// a vec times a number or a ratio, on either side
	Vec.Binary(vm.OpMul, func(a, b vm.Value) (vm.Value, error) {
		v, ok := Vec.Unwrap(a)
		k := b
		if !ok {
			v, ok = Vec.Unwrap(b)
			k = a
		}
		f, isNum := k.AsFloat64()
		if u, isRatio := Ratio.Unwrap(k); isRatio {
			f, isNum = u.f, true
		}
		if !ok || !isNum {
			return vm.Value{}, errors.ErrUnsupported
		}
		return Vec.Wrap(vec{v.X * f, v.Y * f}), nil
	})
	Vec.Neg(func(v vec) (vm.Value, error) { return Vec.Wrap(vec{-v.X, -v.Y}), nil })
	Vec.Compare(func(a, b vec) int { return cmp.Compare(a.X*a.X+a.Y*a.Y, b.X*b.X+b.Y*b.Y) })

	Vec.Field("x", func(v vec) vm.Value { return vm.BoxNumber(v.X) }, func(v *vec, x vm.Value) error {
		f, ok := x.AsFloat64()
		if !ok {
			return vm.Errorf(vm.KindType, "x must be a number")
		}
		v.X = f
		return nil
	})
	Vec.Field("y", func(v vec) vm.Value { return vm.BoxNumber(v.Y) }, func(v *vec, x vm.Value) error {
		v.Y, _ = x.AsFloat64()
		return nil
	})
	Vec.Field("sum", func(v vec) vm.Value { return vm.BoxNumber(v.X + v.Y) }, nil)
	Vec.Method("dot", 1, func(c vm.Call) (vm.Value, error) {
		a, _ := vm.HostArg[vec](c, 0)
		b, err := vm.HostArg[vec](c, 1)
		if err != nil {
			return vm.Value{}, err
		}
		return vm.BoxNumber(a.X*b.X + a.Y*b.Y), nil
	})

	component := func(key vm.Value) (int, error) {
		i, ok := key.AsFloat64()
		if !ok || (i != 0 && i != 1) {
			return 0, vm.Errorf(vm.KindRange, "a Vec has components 0 and 1, not %v", key)
		}
		return int(i), nil
	}
	Vec.Index(func(v vec, key vm.Value) (vm.Value, error) {
		i, err := component(key)
		if err != nil {
			return vm.Value{}, err
		}
		return vm.BoxNumber([2]float64{v.X, v.Y}[i]), nil
	}, func(v *vec, key, x vm.Value) error {
		i, err := component(key)
		if err != nil {
			return err
		}
		f, _ := x.AsFloat64()
		*[2]*float64{&v.X, &v.Y}[i] = f
		return nil
	})
	Vec.Iterate(func(v vec) iter.Seq2[vm.Value, vm.Value] {
		return func(yield func(vm.Value, vm.Value) bool) {
			_ = yield(vm.BoxNumber(0), vm.BoxNumber(v.X)) && yield(vm.BoxNumber(1), vm.BoxNumber(v.Y))
		}
	})

	Ratio.Constructor(1, func(c vm.Call) (vm.Value, error) {
		f, err := c.Number(0)
		return Ratio.Wrap(ratio{f}), err
	})
	Ratio.Binary(vm.OpMul, func(a, b vm.Value) (vm.Value, error) {
		x, ok1 := Ratio.Unwrap(a)
		y, ok2 := Ratio.Unwrap(b)
		if !ok1 || !ok2 {
			return vm.Value{}, errors.ErrUnsupported
		}
		return Ratio.Wrap(ratio{x.f * y.f}), nil
	})
}

// hostEngine runs src with Vec and Ratio bound and returns what main returns
func hostEngine(t *testing.T, src string) string {
	t.Helper()
	eng := evie.New()
	eng.SetStatic("Vec", Vec.Box())
	eng.SetStatic("Ratio", Ratio.Box())
	if _, err := eng.Eval(src); err != nil {
		t.Fatal(err)
	}
	res, err := eng.Call("main.main")
	if err != nil {
		t.Fatal(evie.Format(err, false))
	}
	return res.String()
}

func TestHostOperators(t *testing.T) {
	got := hostEngine(t, `package main
	fn main() {
		v := Vec(1, 2)
		w := Vec(3, 4)
		var s := Vec(0, 0)
		s += v
		s = s + w
		return [string(v + w), string(v - w), string(v * 2), string(2 * v), string(-v), string(Ratio(3) * v),
			string(Ratio(2) * Ratio(5)), string(s), v < w, w > v, v <= v, v >= w, v == Vec(1, 2), v != w,
			v.dot(w)]
	}`)
	want := `["Vec(4, 6)", "Vec(-2, -2)", "Vec(2, 4)", "Vec(2, 4)", "Vec(-1, -2)", "Vec(3, 6)", "<Ratio>", "Vec(4, 6)", true, true, true, false, true, true, 11]`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

// every shape the operator closures come in reaches the hooks: two locals, a
// local and a constant, an expression, a stored result, an update in place and
// a condition
func TestHostOperatorShapes(t *testing.T) {
	got := hostEngine(t, `package main
	fn twice(x) => x
	fn main() {
		a := Vec(1, 1)
		b := Vec(2, 2)
		var c := nil
		c = a + b
		var d := a
		d += b
		d *= 2
		var n := 0
		if a < b { n += 1 }
		while d > a { d -= a; n += 1 }
		k := 3
		return [string(c), string(d), n, string(a * 3), string(k * a), string(twice(a) + twice(b)), string(twice(a) * k)]
	}`)
	want := `["Vec(3, 3)", "Vec(1, 1)", 6, "Vec(3, 3)", "Vec(3, 3)", "Vec(3, 3)", "Vec(3, 3)"]`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestHostFieldsIndexAndLoops(t *testing.T) {
	got := hostEngine(t, `package main
	fn first(v) {
		for i, x in v { return [i, x] }
	}
	fn main() {
		var a := Vec(1, 2)
		b := a
		b.x = 10
		a[1] = 7
		a.x += 1
		a[1] += 1
		var total := 0
		var keys := []
		for i, x in a { total += x; keys.push(i) }
		var items := []
		for x in a { items.push(x) }
		var seen := 0
		for x in a { seen += 1; break }
		var skipped := 0
		for x in a { if x > 10 { continue }; skipped += 1 }
		return [a.x, a.y, b.x, a.sum, a[0], total, keys, items, seen, skipped, first(a), [Vec(3, 4), Vec(1, 1), Vec(2, 0)].sort().map(fn(v) => v.x)]
	}`)
	want := `[11, 8, 11, 19, 11, 19, [0, 1], [11, 8], 1, 1, [0, 11], [1, 2, 3]]`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestHostErrors(t *testing.T) {
	got := hostEngine(t, `package main
	fn set(v, name, x) {
		if name == "sum" { v.sum = x }
		if name == "nope" { v.nope = x }
		if name == "x" { v.x = x }
	}
	fn main() {
		v := Vec(1, 2)
		return [
			catch(v + "s").message,
			catch(Ratio(1) * "s").message,
			catch(set(v, "sum", 3)).message,
			catch(set(v, "nope", 3)).message,
			catch(set(v, "x", "s")).message,
			catch(v[5]).message,
			catch(v[5]).line,
			catch(-Ratio(1)).message,
			catch(Ratio(1) < Ratio(2)).message,
			catch([Vec(1, 1), 2].sort()).message,
		]
	}`)
	for _, want := range []string{
		"cannot apply '+' to a Vec and a string",
		"cannot apply '*' to a Ratio and a string",
		"cannot assign to 'sum' because it is read-only on Vec",
		"Vec has no field 'nope'",
		"x must be a number",
		"a Vec has components 0 and 1, not 5",
		", 16,",
		"cannot negate a Ratio",
		"cannot apply '<' to a Ratio and a Ratio",
		"sort: element 1 is a number but element 0 is a Vec",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}

	eng := evie.New()
	eng.SetStatic("Ratio", Ratio.Box())
	_, err := eng.Eval("for x in Ratio(1) {}")
	if err == nil || !strings.Contains(err.Error(), "cannot iterate over a Ratio") {
		t.Fatalf("expected an iteration error, got %v", err)
	}
}

// the Go side: Wrap copies the value in, Unwrap and HostArg read it back,
// BoxAny and ToGo find the type, and a name is either a method or a field
func TestHostGoSide(t *testing.T) {
	orig := vec{1, 2}
	v := Vec.Wrap(orig)
	orig.X = 99
	if got, ok := Vec.Unwrap(v); !ok || got != (vec{1, 2}) {
		t.Fatalf("Unwrap: %v %v", got, ok)
	}
	if _, ok := Ratio.Unwrap(v); ok {
		t.Fatal("a Vec should not unwrap as a Ratio")
	}
	if _, ok := Vec.Unwrap(vm.BoxNumber(1)); ok {
		t.Fatal("a number should not unwrap as a Vec")
	}
	boxed, err := vm.BoxAny(vec{3, 4})
	if err != nil || boxed.String() != "Vec(3, 4)" {
		t.Fatalf("BoxAny: %v %v", boxed, err)
	}
	if g, ok := boxed.AsHost(); !ok || g != (vec{3, 4}) {
		t.Fatalf("AsHost: %v %v", g, ok)
	}
	if again := vm.NewHostType[vec]("Vec"); again != Vec {
		t.Fatal("registering a type again should return the first registration")
	}

	defer func() {
		if recover() == nil {
			t.Fatal("a method named like a field should panic")
		}
	}()
	Twice.Method("a", 0, nil)
}

type twice struct{}

// Twice has a field 'a', registered once so that the test can run repeatedly
var Twice = func() *vm.HostType[twice] {
	t := vm.NewHostType[twice]("Twice")
	t.Field("a", func(twice) vm.Value { return vm.Value{} }, nil)
	return t
}()

// BenchmarkHostOperators compares an operator with the method a host type
// needed before it could define one, and a field with a getter method
func BenchmarkHostOperators(b *testing.B) {
	eng := evie.New()
	eng.SetStatic("one", Vec.Wrap(vec{1, 1}))
	eng.SetStatic("Vec", Vec.Box())
	if _, err := eng.Eval(`package main
	fn plus(n) { var v := one; var i := 0; while i < n { v = v + one; i += 1 }; return v.x }
	fn method(n) { var v := one; var i := 0; while i < n { v = Vec(v.dot(one), 0); i += 1 }; return v.x }
	fn field(n) { var s := 0; var i := 0; while i < n { s += one.x; i += 1 }; return s }
	fn compare(n) { var s := 0; var i := 0; while i < n { if one < one { s += 1 }; i += 1 }; return s }`); err != nil {
		b.Fatal(err)
	}
	for _, fn := range []string{"plus", "method", "field", "compare"} {
		b.Run(fn, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := eng.Call("main."+fn, 1000); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
