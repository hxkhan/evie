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
	Vec.Constructor(2, func(c vm.Call) (vec, error) {
		x, err := c.Number(0)
		if err != nil {
			return vec{}, err
		}
		y, err := c.Number(1)
		return vec{x, y}, err
	})
	Vec.String(func(v vec) string { return fmt.Sprintf("Vec(%g, %g)", v.X, v.Y) })

	Vec.Binary(vm.OpAdd, func(a, b vec) (vec, error) { return vec{a.X + b.X, a.Y + b.Y}, nil })
	Vec.Binary(vm.OpSub, func(a, b vec) (vec, error) { return vec{a.X - b.X, a.Y - b.Y}, nil })
	// a vec divided by a vec, and by a number: both hooks on one operator
	Vec.Binary(vm.OpDiv, func(a, b vec) (vec, error) {
		if b.X == 0 || b.Y == 0 {
			return vec{}, vm.Errorf(vm.KindRange, "division by a Vec with a zero")
		}
		return vec{a.X / b.X, a.Y / b.Y}, nil
	})
	Vec.RawBinary(vm.OpDiv, func(a, b vm.Value) (vm.Value, error) {
		v, ok := Vec.Unwrap(a)
		f, isNum := b.AsFloat64()
		if !ok || !isNum {
			return vm.Value{}, errors.ErrUnsupported
		}
		return Vec.Wrap(vec{v.X / f, v.Y / f}), nil
	})
	// a vec times a number or a ratio, on either side
	Vec.RawBinary(vm.OpMul, func(a, b vm.Value) (vm.Value, error) {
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
	Vec.Neg(func(v vec) (vec, error) { return vec{-v.X, -v.Y}, nil })
	Vec.Compare(func(a, b vec) int { return cmp.Compare(a.X*a.X+a.Y*a.Y, b.X*b.X+b.Y*b.Y) })

	vm.Field(Vec, "x", func(v *vec) *float64 { return &v.X })
	vm.Field(Vec, "y", func(v *vec) *float64 { return &v.Y })
	Vec.RawField("sum", func(v vec) vm.Value { return vm.BoxNumber(v.X + v.Y) }, nil)
	Vec.Method("dot", 1, func(a *vec, c vm.Call) (vm.Value, error) {
		b, err := vm.Arg[vec](c, 1)
		return vm.BoxNumber(a.X*b.X + a.Y*b.Y), err
	})
	// a method changes the value scripts hold, and returns it for chaining
	Vec.Method("scale", 1, func(v *vec, c vm.Call) (vm.Value, error) {
		k, err := vm.Arg[float64](c, 1)
		v.X, v.Y = v.X*k, v.Y*k
		return c.This(), err
	})
	Vec.VariadicMethod("add", 0, func(v *vec, c vm.Call) (vm.Value, error) {
		for i := 1; i < c.Len(); i++ {
			n, err := c.Number(i)
			if err != nil {
				return vm.Value{}, err
			}
			v.X, v.Y = v.X+n, v.Y+n
		}
		return c.This(), nil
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

	Ratio.Constructor(1, func(c vm.Call) (ratio, error) {
		f, err := c.Number(0)
		return ratio{f}, err
	})
	Ratio.Binary(vm.OpMul, func(a, b ratio) (ratio, error) { return ratio{a.f * b.f}, nil })

	// fields of every type Field takes
	vm.Field(Tag, "name", func(v *tag) *string { return &v.Name })
	vm.Field(Tag, "count", func(v *tag) *int { return &v.Count })
	vm.Field(Tag, "big", func(v *tag) *int64 { return &v.Big })
	vm.Field(Tag, "on", func(v *tag) *bool { return &v.On })
	vm.Field(Tag, "at", func(v *tag) *vec { return &v.At })
	vm.Field(Tag, "any", func(v *tag) *vm.Value { return &v.Any })
	Tag.Constructor(0, func(c vm.Call) (tag, error) { return tag{}, nil })
}

// tag has a field of every type Field takes
type tag struct {
	Name  string
	Count int
	Big   int64
	On    bool
	At    vec
	Any   vm.Value
}

var Tag = vm.NewHostType[tag]("Tag")

// hostEngine runs src with Vec and Ratio bound and returns what main returns
func hostEngine(t *testing.T, src string) string {
	t.Helper()
	eng := evie.New()
	eng.SetStatic("Vec", Vec.Box())
	eng.SetStatic("Ratio", Ratio.Box())
	eng.SetStatic("Tag", Tag.Box())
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

// the Go side: Wrap copies the value in, Unwrap reads it back,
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

// methods get the value scripts hold, so they can change it; a method called
// through its type checks the receiver it is given
func TestHostMethods(t *testing.T) {
	got := hostEngine(t, `package main
	fn main() {
		v := Vec(1, 2)
		w := v.scale(3)
		dot := Vec.dot
		return [string(v), w == v, string(Vec(1, 1).scale(2).add(1, 2).add()), dot(v, Vec(1, 1)),
			string(Vec(8, 6) / Vec(2, 3)), string(Vec(8, 6) / 2),
			catch(dot(1, v)).message, catch(v.dot(2)).message, catch(v.scale("s")).message,
			catch(v.add(1, "s")).message, catch(v / Vec(0, 1)).message, catch(v / "s").message, catch(Vec("s", 1)).message]
	}`)
	want := `["Vec(3, 6)", true, "Vec(5, 5)", 9, "Vec(4, 2)", "Vec(4, 3)", ` +
		`"dot: the receiver must be a Vec, got number", "dot: argument 1 must be a Vec, got number", ` +
		`"scale: argument 1 must be a number, got string", "add: argument 2 must be a number, got string", ` +
		`"division by a Vec with a zero", "cannot apply '/' to a Vec and a string", "Vec: argument 1 must be a number, got string"]`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

// Field reads and assigns a variable of the Go value, and checks what is assigned
func TestHostTypedFields(t *testing.T) {
	got := hostEngine(t, `package main
	fn set(t, name, x) {
		if name == "name" { t.name = x }
		if name == "count" { t.count = x }
		if name == "big" { t.big = x }
		if name == "on" { t.on = x }
		if name == "at" { t.at = x }
	}
	fn main() {
		t := Tag()
		t.name = "a"
		t.name += "b"
		t.count = 2
		t.count += 1
		t.big = 9007199254740991
		t.on = true
		t.at = Vec(1, 2)
		t.any = [1]
		return [t.name, t.count, t.big, t.on, string(t.at), t.any,
			catch(set(t, "name", 1)).message, catch(set(t, "count", 1.5)).message, catch(set(t, "count", "s")).message,
			catch(set(t, "big", 99999999999999999999)).message, catch(set(t, "on", 1)).message, catch(set(t, "at", t)).message,
			catch(set(t, "count", "s")).kind]
	}`)
	want := `["ab", 3, 9007199254740991, true, "Vec(1, 2)", [1], ` +
		`"name must be a string, got number", "count must be an integer, got number", "count must be an integer, got string", ` +
		`"big must be an integer, got number", "on must be a bool, got number", "at must be a Vec, got Tag", "type"]`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("a field of a type scripts cannot hold should panic")
		}
	}()
	vm.Field(Tag, "ch", func(v *tag) *chan int { return new(chan int) })
}

type twice struct{}

// Twice has a field 'a', registered once so that the test can run repeatedly
var Twice = func() *vm.HostType[twice] {
	t := vm.NewHostType[twice]("Twice")
	t.RawField("a", func(twice) vm.Value { return vm.Value{} }, nil)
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
