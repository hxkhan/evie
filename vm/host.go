package vm

import (
	"errors"
	"fmt"
	"iter"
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
// holds it. Hooks that only read a value receive it as T; hooks that change it
// receive *T, pointing at the value inside the box.
type HostType[T any] struct {
	t *hostType

	// String renders a value; the default is <TypeName>
	String func(v T) string
	// Equals compares two values; the default compares them with == when
	// their Go values allow it, and by identity otherwise
	Equals func(a, b T) bool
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
		if ht.String != nil {
			return ht.String(*ht.at(p))
		}
		return "<" + name + ">"
	}
	t.equals = func(a, b unsafe.Pointer) bool {
		if ht.Equals != nil {
			return ht.Equals(*ht.at(a), *ht.at(b))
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

// Method registers a method, replacing one of the same name; arity counts the
// arguments after the receiver, which the native reads with HostArg[T](c, 0)
func (ht *HostType[T]) Method(name string, arity int, fn NativeFn) *GoFunc {
	ht.claim(name, true)
	gf := newMethod(name, arity, fn)
	ht.t.typ.Fields[fields.Get(name)] = BoxGoFunc(gf)
	return gf
}

// Constructor makes the type callable from scripts, as in File("x")
func (ht *HostType[T]) Constructor(arity int, fn NativeFn) *GoFunc {
	ht.t.typ.Constructor = NewFunc(ht.t.typ.Name, arity, fn)
	return ht.t.typ.Constructor
}

// Field gives values a field scripts read as v.name and, when set is not nil,
// assign as v.name = x; without a setter the field is read-only. It replaces a
// field of the same name.
func (ht *HostType[T]) Field(name string, get func(v T) Value, set func(v *T, x Value) error) {
	ht.claim(name, false)
	f := hostField{get: func(p unsafe.Pointer) Value { return get(*ht.at(p)) }}
	if set != nil {
		f.set = func(p unsafe.Pointer, x Value) error { return set(ht.at(p), x) }
	}
	ht.t.fields[fields.Get(name)] = f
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

// Binary defines an arithmetic operator. The function receives both operands
// in the order they are written, so it handles v * 2 and 2 * v alike, and at
// least one of them is a T. For operands it does not handle it returns
// errors.ErrUnsupported: the other operand's type is then asked, and if
// neither handles them the script gets the usual error, as in "cannot apply
// '+' to a Vec and a string".
func (ht *HostType[T]) Binary(op Op, fn func(a, b Value) (Value, error)) {
	ht.t.binary[op] = fn
}

// Neg defines unary minus, as in -v
func (ht *HostType[T]) Neg(fn func(v T) (Value, error)) {
	ht.t.neg = func(p unsafe.Pointer) (Value, error) { return fn(*ht.at(p)) }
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

// HostArg returns argument i as a Go value of type T
func HostArg[T any](c Call, i int) (T, error) {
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
