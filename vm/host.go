package vm

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"reflect"
	"sync"
	"unsafe"

	"github.com/hxkhan/evie/internal/fields"
)

// HostType describes Go values of type T that a host lends to scripts as they
// are, without converting them into evie objects: a file handle, a database
// connection, a vector or a decimal. Scripts see a value with the methods,
// fields and operators the host registers, can test it with `x is TypeName`,
// and construct one when a constructor is given. The Go type is registered, so
// BoxAny and the typed wrappers box and unbox it on their own.
//
// A wrapped value is shared, like a class instance: assigning it to another
// variable does not copy it, and a field setter changes it for everyone who
// holds it. Hooks that only read a value receive it as T; methods and hooks
// that may change it receive *T, pointing at the value inside the box.
//
// Each hook takes Go values of type T. The hooks named Raw take evie values
// instead, for the cases the typed ones do not cover.
type HostType[T any] struct {
	t *hostType

	str    func(v T) string
	equals func(a, b T) bool
	typed  [opCount]func(a, b T) (T, error)
	raw    [opCount]func(a, b Value) (Value, error)
}

// Op is an arithmetic operator a host type can define
type Op uint8

// The arithmetic operators, for HostType.Binary
const (
	OpAdd Op = iota // +
	OpSub           // -
	OpMul           // *
	OpDiv           // /
	OpMod           // %
	opCount
)

// hostType is what the runtime knows of a host type, whatever its Go type: the
// hooks, each typed by the HostType that registered it
type hostType struct {
	typ    *builtinType // the name, constructor and methods
	goType reflect.Type
	owner  any // the *HostType[T]

	toAny   func(p unsafe.Pointer) any
	wrapAny func(v any) Value
	str     func(p unsafe.Pointer) string
	equals  func(a, b unsafe.Pointer) bool

	binary  [opCount]func(a, b Value) (Value, error)
	neg     func(p unsafe.Pointer) (Value, error)
	compare func(a, b unsafe.Pointer) int
	fields  map[fields.ID]hostField
	index   func(p unsafe.Pointer, key Value) (Value, error)
	store   func(p unsafe.Pointer, key, v Value) error
	iterate func(p unsafe.Pointer) iter.Seq2[Value, Value]
}

// hostField reads and, unless set is nil, writes one field
type hostField struct {
	get func(p unsafe.Pointer) Value
	set func(p unsafe.Pointer, v Value) error
}

// hostBox holds a wrapped value; a Value of kind host points at one. Every box
// starts with its type, so the runtime finds the type without knowing T.
type hostBox[T any] struct {
	typ *hostType
	val T
}

// hostHeader is the start that every hostBox shares
type hostHeader struct {
	typ *hostType
}

var (
	hostTypesMu sync.RWMutex
	hostTypes   = map[reflect.Type]*hostType{}
)

// NewHostType registers Go values of type T under a name scripts see. The
// registry is shared by every instance in the process, since BoxAny boxes a
// value without knowing one, so create a host type once, at package level.
// Registering T again under the same name returns the type registered first,
// so values of T keep one type in every instance; registering it under
// another name panics.
func NewHostType[T any](name string) *HostType[T] {
	goType := reflect.TypeFor[T]()
	hostTypesMu.Lock()
	defer hostTypesMu.Unlock()
	if existing, ok := hostTypes[goType]; ok {
		if existing.typ.Name != name {
			panic(fmt.Sprintf("vm: NewHostType: %v is already registered as '%s', not '%s'", goType, existing.typ.Name, name))
		}
		return existing.owner.(*HostType[T])
	}
	ht := &HostType[T]{}
	t := &hostType{
		typ:    newBuiltinType(name, nil, map[fields.ID]Value{}),
		goType: goType,
		owner:  ht,
		fields: map[fields.ID]hostField{},
	}
	t.toAny = func(p unsafe.Pointer) any { return *ht.at(p) }
	t.wrapAny = func(v any) Value { return ht.Wrap(v.(T)) }
	t.str = func(p unsafe.Pointer) string {
		if ht.str != nil {
			return ht.str(*ht.at(p))
		}
		return "<" + name + ">"
	}
	t.equals = func(a, b unsafe.Pointer) bool {
		if ht.equals != nil {
			return ht.equals(*ht.at(a), *ht.at(b))
		}
		if a == b {
			return true
		}
		// the values, not their types: a struct type is comparable even when a
		// field holds an interface whose value is not, and == would panic on it
		x, y := any(*ht.at(a)), any(*ht.at(b))
		if x == nil || y == nil {
			return x == y
		}
		return reflect.ValueOf(x).Comparable() && reflect.ValueOf(y).Comparable() && x == y
	}
	ht.t = t
	hostTypes[goType] = t
	return ht
}

// at is the value inside the box p points at
func (ht *HostType[T]) at(p unsafe.Pointer) *T {
	return &(*hostBox[T])(p).val
}

// Name returns the name scripts see
func (ht *HostType[T]) Name() string {
	return ht.t.typ.Name
}

// String sets how a value is rendered; the default is <TypeName>
func (ht *HostType[T]) String(fn func(v T) string) {
	ht.str = fn
}

// Equals sets how two values compare with == and !=; the default compares
// them with Go's == when their values allow it, and by identity otherwise
func (ht *HostType[T]) Equals(fn func(a, b T) bool) {
	ht.equals = fn
}

// Method registers a method, replacing one of the same name. The function
// receives the receiver as *T, pointing at the value scripts hold, so it can
// change it. arity counts the arguments after the receiver; in the call they
// start at 1, as in c.Number(1) or Arg[T](c, 1), and c.This() is the receiver
// as a value, for a method that returns it.
func (ht *HostType[T]) Method(name string, arity int, fn func(v *T, c Call) (Value, error)) *GoFunc {
	return ht.method(newMethod(name, arity, ht.receive(name, fn)))
}

// VariadicMethod registers a method that takes at least min arguments after
// the receiver; c.Len() counts the receiver too
func (ht *HostType[T]) VariadicMethod(name string, min int, fn func(v *T, c Call) (Value, error)) *GoFunc {
	return ht.method(newVariadicMethod(name, min, ht.receive(name, fn)))
}

func (ht *HostType[T]) method(gf *GoFunc) *GoFunc {
	ht.claim(gf.Name, true)
	ht.t.typ.Fields[fields.Get(gf.Name)] = BoxGoFunc(gf)
	return gf
}

// receive checks the receiver of a method, which a script can pass any value
// as by calling the method through the type, as in Vec.dot(1, v)
func (ht *HostType[T]) receive(name string, fn func(v *T, c Call) (Value, error)) NativeFn {
	return func(c Call) (Value, error) {
		this := c.Arg(0)
		if hostOf(this) != ht.t {
			return Value{}, Errorf(KindType, "%s: the receiver must be a %s, got %s", name, ht.t.typ.Name, this.TypeOf())
		}
		return fn(ht.at(this.pointer), c)
	}
}

// Constructor makes the type callable from scripts, as in Vec(1, 2); the
// arguments start at 0
func (ht *HostType[T]) Constructor(arity int, fn func(c Call) (T, error)) *GoFunc {
	ht.t.typ.Constructor = NewFunc(ht.t.typ.Name, arity, func(c Call) (Value, error) {
		v, err := fn(c)
		if err != nil {
			return Value{}, err
		}
		return ht.Wrap(v), nil
	})
	return ht.t.typ.Constructor
}

// RawField gives values a field scripts read as v.name and, when set is not
// nil, assign as v.name = x; without a setter the field is read-only. It
// replaces a field of the same name. Field is shorter for a field that is a
// variable of the Go value; this one also covers a field that is computed.
func (ht *HostType[T]) RawField(name string, get func(v T) Value, set func(v *T, x Value) error) {
	ht.claim(name, false)
	f := hostField{get: func(p unsafe.Pointer) Value { return get(*ht.at(p)) }}
	if set != nil {
		f.set = func(p unsafe.Pointer, x Value) error { return set(ht.at(p), x) }
	}
	ht.t.fields[fields.Get(name)] = f
}

// Field gives values of a host type a field that scripts read and assign, from
// a function that returns where the field lives in the Go value:
//
//	vm.Field(Vec, "x", func(v *vec) *float64 { return &v.X })
//
// F is a number type (float64, int, int64), string, bool, Value or a
// registered host type, and assigning a value of another type is an error.
// Field panics for any other F; use RawField for those.
func Field[T, F any](ht *HostType[T], name string, at func(v *T) *F) {
	box, unbox := retOf[F](), valueOf[F](name)
	var zero F
	if _, err := box(zero); err != nil || unbox == nil {
		panic(fmt.Sprintf("vm: Field: %s.%s cannot be a %v; use RawField", ht.t.typ.Name, name, reflect.TypeFor[F]()))
	}
	ht.claim(name, false)
	get := func(p unsafe.Pointer) Value {
		v, _ := box(*at(ht.at(p)))
		return v
	}
	// the common types box without a second call
	switch at := any(at).(type) {
	case func(v *T) *float64:
		get = func(p unsafe.Pointer) Value { return BoxNumber(*at(ht.at(p))) }
	case func(v *T) *int:
		get = func(p unsafe.Pointer) Value { return BoxNumber(float64(*at(ht.at(p)))) }
	case func(v *T) *string:
		get = func(p unsafe.Pointer) Value { return BoxString(*at(ht.at(p))) }
	case func(v *T) *bool:
		get = func(p unsafe.Pointer) Value { return BoxBool(*at(ht.at(p))) }
	}
	ht.t.fields[fields.Get(name)] = hostField{
		get: get,
		set: func(p unsafe.Pointer, x Value) error {
			f, err := unbox(x)
			if err != nil {
				return err
			}
			*at(ht.at(p)) = f
			return nil
		},
	}
}

// valueOf picks the conversion from a value assigned to the field name into
// F, or nil when F is not a type a field can have
func valueOf[F any](name string) func(x Value) (F, error) {
	wrong := func(x Value, want string) error {
		return Errorf(KindType, "%s must be %s, got %s", name, want, x.TypeOf())
	}
	integer := func(x Value, lo, hi float64) (float64, error) {
		f, ok := x.AsFloat64()
		if !ok || f != math.Trunc(f) || f < lo || f >= hi {
			return 0, wrong(x, "an integer")
		}
		return f, nil
	}
	var zero F
	switch any(zero).(type) {
	case Value:
		return func(x Value) (F, error) { return same[F](x), nil }
	case float64:
		return func(x Value) (F, error) {
			f, ok := x.AsFloat64()
			if !ok {
				return zero, wrong(x, "a number")
			}
			return same[F](f), nil
		}
	case int:
		return func(x Value) (F, error) {
			f, err := integer(x, math.MinInt, -float64(math.MinInt))
			return same[F](int(f)), err
		}
	case int64:
		return func(x Value) (F, error) {
			f, err := integer(x, math.MinInt64, -float64(math.MinInt64))
			return same[F](int64(f)), err
		}
	case string:
		return func(x Value) (F, error) {
			s, ok := x.AsString()
			if !ok {
				return zero, wrong(x, "a string")
			}
			return same[F](s), nil
		}
	case bool:
		return func(x Value) (F, error) {
			b, ok := x.AsBool()
			if !ok {
				return zero, wrong(x, "a bool")
			}
			return same[F](b), nil
		}
	}
	goType := reflect.TypeFor[F]()
	hostTypesMu.RLock()
	_, registered := hostTypes[goType]
	hostTypesMu.RUnlock()
	if !registered {
		return nil
	}
	return func(x Value) (F, error) {
		if t := hostOf(x); t == nil || t.goType != goType {
			return zero, wrong(x, hostTypeName[F]())
		}
		return (*hostBox[F])(x.pointer).val, nil
	}
}

// claim panics when name is already the other kind of member, since a script
// could reach only one of them. Declaring the same kind again replaces it, so
// setup that runs twice on the type NewHostType returns again still works.
func (ht *HostType[T]) claim(name string, method bool) {
	id := fields.Get(name)
	_, isMethod := ht.t.typ.Fields[id]
	_, isField := ht.t.fields[id]
	if (method && isField) || (!method && isMethod) {
		panic(fmt.Sprintf("vm: %s already has a member '%s'", ht.t.typ.Name, name))
	}
}

// Binary defines an arithmetic operator between two values of the type, as in
// v + w. For other operands, such as v * 2, use RawBinary; a type can have
// both for one operator, and this one is tried first.
func (ht *HostType[T]) Binary(op Op, fn func(a, b T) (T, error)) {
	ht.typed[op] = fn
	ht.setBinary(op)
}

// RawBinary defines an arithmetic operator for any operands. The function
// receives both in the order they are written, so it handles v * 2 and 2 * v
// alike, and at least one of them is a T. For operands it does not handle it
// returns errors.ErrUnsupported: the other operand's type is then asked, and
// if neither handles them the script gets the usual error, as in "cannot
// apply '+' to a Vec and a string".
func (ht *HostType[T]) RawBinary(op Op, fn func(a, b Value) (Value, error)) {
	ht.raw[op] = fn
	ht.setBinary(op)
}

// setBinary joins the typed and the raw hook of op into the one the runtime calls
func (ht *HostType[T]) setBinary(op Op) {
	typed, raw := ht.typed[op], ht.raw[op]
	if typed == nil {
		ht.t.binary[op] = raw
		return
	}
	ht.t.binary[op] = func(a, b Value) (Value, error) {
		if hostOf(a) == ht.t && hostOf(b) == ht.t {
			v, err := typed(*ht.at(a.pointer), *ht.at(b.pointer))
			if err != nil {
				return Value{}, err
			}
			return ht.Wrap(v), nil
		}
		if raw != nil {
			return raw(a, b)
		}
		return Value{}, errors.ErrUnsupported
	}
}

// Neg defines unary minus, as in -v
func (ht *HostType[T]) Neg(fn func(v T) (T, error)) {
	ht.t.neg = func(p unsafe.Pointer) (Value, error) {
		v, err := fn(*ht.at(p))
		if err != nil {
			return Value{}, err
		}
		return ht.Wrap(v), nil
	}
}

// Compare orders two values, returning a negative number when a comes first,
// zero when they are equal and a positive number otherwise, as cmp.Compare
// does. It gives the type < <= > >=, and lets sort() order an array of them
// without a function. Equality stays with Equals.
func (ht *HostType[T]) Compare(fn func(a, b T) int) {
	ht.t.compare = func(a, b unsafe.Pointer) int { return fn(*ht.at(a), *ht.at(b)) }
}

// Index gives values subscripts: v[key] calls get and, when set is not nil,
// v[key] = x calls set
func (ht *HostType[T]) Index(get func(v T, key Value) (Value, error), set func(v *T, key, x Value) error) {
	ht.t.index = func(p unsafe.Pointer, key Value) (Value, error) { return get(*ht.at(p), key) }
	ht.t.store = nil
	if set != nil {
		ht.t.store = func(p unsafe.Pointer, key, x Value) error { return set(ht.at(p), key, x) }
	}
}

// Iterate lets a for loop run over values. The sequence yields pairs, as an
// array's index and item: `for k, v in x` binds both and `for v in x` the
// second. A break in the loop makes yield return false.
func (ht *HostType[T]) Iterate(fn func(v T) iter.Seq2[Value, Value]) {
	ht.t.iterate = func(p unsafe.Pointer) iter.Seq2[Value, Value] { return fn(*ht.at(p)) }
}

// Box returns the type itself as a value, to bind under its name so that
// scripts can construct it and test values against it
func (ht *HostType[T]) Box() Value {
	return boxBuiltinType(ht.t.typ)
}

// Wrap boxes a Go value of this type
func (ht *HostType[T]) Wrap(v T) Value {
	return Value{scalar: kindHost, pointer: unsafe.Pointer(&hostBox[T]{typ: ht.t, val: v})}
}

// Unwrap returns the Go value x holds, when x is a value of this type
func (ht *HostType[T]) Unwrap(x Value) (T, bool) {
	if x.scalar != kindHost || isKnown(x.pointer) || x.hostType() != ht.t {
		var zero T
		return zero, false
	}
	return *ht.at(x.pointer), true
}

// boxHost boxes a Go value whose type was registered with NewHostType
func boxHost(v any) (Value, bool) {
	hostTypesMu.RLock()
	t, ok := hostTypes[reflect.TypeOf(v)]
	hostTypesMu.RUnlock()
	if !ok {
		return Value{}, false
	}
	return t.wrapAny(v), true
}

// AsHost unboxes a host value
func (x Value) AsHost() (v any, ok bool) {
	if x.scalar != kindHost || isKnown(x.pointer) {
		return nil, false
	}
	return x.hostType().toAny(x.pointer), true
}

// hostType is the type of a host value
func (x Value) hostType() *hostType {
	return (*hostHeader)(x.pointer).typ
}

// Arg returns argument i as a Go value of type T: a registered host type, or
// any type the typed wrappers take, such as float64, int, string and bool
func Arg[T any](c Call, i int) (T, error) {
	// a host value first, without choosing a conversion
	if arg := c.Arg(i); arg.scalar == kindHost && !isKnown(arg.pointer) && arg.hostType().goType == reflect.TypeFor[T]() {
		return (*hostBox[T])(arg.pointer).val, nil
	}
	return argOf[T]()(c, i)
}

// hostArg returns argument i as a value of the registered host type T
func hostArg[T any](c Call, i int) (T, error) {
	arg := c.Arg(i)
	if arg.scalar == kindHost && !isKnown(arg.pointer) && arg.hostType().goType == reflect.TypeFor[T]() {
		return (*hostBox[T])(arg.pointer).val, nil
	}
	var zero T
	return zero, c.typeError(i, hostTypeName[T]())
}

// hostTypeName is the script-facing name of a registered Go type, or the Go type
func hostTypeName[T any]() string {
	goType := reflect.TypeFor[T]()
	hostTypesMu.RLock()
	t, ok := hostTypes[goType]
	hostTypesMu.RUnlock()
	if ok {
		return "a " + t.typ.Name
	}
	return fmt.Sprintf("a %v", goType)
}

// hostOf is the type of x when it is a host value, or nil
func hostOf(x Value) *hostType {
	if x.scalar != kindHost || isKnown(x.pointer) {
		return nil
	}
	return x.hostType()
}

// hostError turns an error a hook returned into an exception at the site
func hostError(s site, err error) exception {
	return toException(err).at(s)
}

// hostBinary applies an arithmetic operator through the hooks of the
// operands' host types, the left operand's first; handled is false when
// neither has a hook that takes the operands
func hostBinary(s site, op Op, x, y Value) (z Value, exc exception, handled bool) {
	left, right := hostOf(x), hostOf(y)
	if right == left {
		right = nil // one type, asked once
	}
	for _, t := range [2]*hostType{left, right} {
		if t == nil || t.binary[op] == nil {
			continue
		}
		z, err := t.binary[op](x, y)
		if err == nil {
			return z, nil, true
		}
		if errors.Is(err, errors.ErrUnsupported) {
			continue
		}
		return Value{}, hostError(s, err), true
	}
	return Value{}, nil, false
}

// hostCompare orders two values of one host type that has a Compare hook
func hostCompare(x, y Value) (c int, ok bool) {
	t := hostOf(x)
	if t == nil || t.compare == nil || hostOf(y) != t {
		return 0, false
	}
	return t.compare(x.pointer, y.pointer), true
}

// hostGet reads a field of a host value
func (x Value) hostGet(id fields.ID) (Value, bool) {
	f, ok := x.hostType().fields[id]
	if !ok {
		return Value{}, false
	}
	return f.get(x.pointer), true
}

// hostSet assigns a field of a host value; handled is false when the type has
// no such field
func hostSet(s site, x Value, name string, v Value) (exc exception, handled bool) {
	t := hostOf(x)
	if t == nil {
		return nil, false
	}
	f, ok := t.fields[fields.Get(name)]
	if !ok {
		return errorAt(s, KindMember, "%s has no field '%s'", t.typ.Name, name), true
	}
	if f.set == nil {
		return errorAt(s, KindType, "cannot assign to '%s' because it is read-only on %s", name, t.typ.Name), true
	}
	if err := f.set(x.pointer, v); err != nil {
		return hostError(s, err), true
	}
	return nil, true
}

// assignHostField compiles to nothing more than a call, so assignField keeps
// its frame
//
//go:noinline
func assignHostField(fbr *fiber, s site, obj Value, name string, value instruction) (Value, exception) {
	v, exc := value(fbr)
	if exc != nil {
		return v, exc
	}
	exc, _ = hostSet(s, obj, name, v)
	return Value{}, exc
}

// updateHostField applies a compound assignment such as v.x += 1 to a field
// of a host value
//
//go:noinline
func updateHostField(fbr *fiber, s site, obj Value, name string, apply func(*fiber, Value, Value) (Value, exception), value Value) (Value, exception) {
	current, ok := obj.hostGet(fields.Get(name))
	if !ok {
		return Value{}, errorAt(s, KindMember, "%s has no field '%s'", obj.hostType().typ.Name, name)
	}
	result, exc := apply(fbr, current, value)
	if exc != nil {
		return result, exc
	}
	exc, _ = hostSet(s, obj, name, result)
	return Value{}, exc
}

// hostMember is the member a call such as x.name(...) on a host value means:
// a method, unbound, or the value of a field
//
//go:noinline
func (x Value) hostMember(id fields.ID) Value {
	if method, ok := x.hostType().typ.Fields[id]; ok {
		return method
	}
	field, _ := x.hostGet(id) // a field that holds a function is called plainly
	return field
}

func (x Value) hostString() string {
	return x.hostType().str(x.pointer)
}

// hostEquals compares two host values, given their boxes
//
//go:noinline
func hostEquals(x, y unsafe.Pointer) bool {
	t := (*hostHeader)(x).typ
	return t == (*hostHeader)(y).typ && t.equals(x, y)
}
