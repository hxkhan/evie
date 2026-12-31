// Package regex is Evie's regular expression package: testing, finding,
// capturing, replacing and splitting text by a pattern.
//
// The patterns are Go's, which is RE2's syntax. Matching takes time in
// proportion to the text, whatever the pattern, so a pattern from an
// untrusted source cannot stall the host.
package regex

import (
	"regexp"
	"strings"
	"sync"

	"github.com/hxkhan/evie/vm"
)

// cacheSize is how many compiled patterns the package keeps; a script that
// builds more patterns than that as it runs has the oldest ones compiled again
const cacheSize = 256

// patterns keeps compiled patterns, so one written in a loop compiles once
type patterns struct {
	mu    sync.Mutex
	known map[string]*regexp.Regexp
}

func (p *patterns) compile(c vm.Call, i int) (*regexp.Regexp, error) {
	pattern, err := c.String(i)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	re := p.known[pattern]
	p.mu.Unlock()
	if re != nil {
		return re, nil
	}
	re, err = regexp.Compile(pattern)
	if err != nil {
		reason := strings.TrimPrefix(err.Error(), "error parsing regexp: ")
		return nil, vm.Errorf(vm.KindValue, "the pattern is not valid: %s", reason)
	}
	p.mu.Lock()
	if len(p.known) >= cacheSize {
		clear(p.known)
	}
	p.known[pattern] = re
	p.mu.Unlock()
	return re, nil
}

// groups is one match as scripts see it: the whole match, then each group in
// order, nil for a group that took no part
func groups(text string, at []int) vm.Value {
	values := make([]vm.Value, len(at)/2)
	for g := range values {
		if at[2*g] >= 0 {
			values[g] = vm.BoxString(text[at[2*g]:at[2*g+1]])
		}
	}
	return vm.BoxArray(vm.NewArray(values...))
}

func stringsOf(list []string) vm.Value {
	values := make([]vm.Value, len(list))
	for i, s := range list {
		values[i] = vm.BoxString(s)
	}
	return vm.BoxArray(vm.NewArray(values...))
}

// Construct builds the regex package
func Construct() *vm.Package {
	pkg := vm.NewPackage("regex")
	cache := &patterns{known: make(map[string]*regexp.Regexp)}

	// with reads the pattern and the text every function starts with
	with := func(fn func(c vm.Call, re *regexp.Regexp, text string) (vm.Value, error)) vm.NativeFn {
		return func(c vm.Call) (vm.Value, error) {
			re, err := cache.compile(c, 0)
			if err != nil {
				return vm.Value{}, err
			}
			text, err := c.String(1)
			if err != nil {
				return vm.Value{}, err
			}
			return fn(c, re, text)
		}
	}

	pkg.Func("test", 2, with(func(c vm.Call, re *regexp.Regexp, text string) (vm.Value, error) {
		return vm.BoxBool(re.MatchString(text)), nil
	}))
	pkg.Func("find", 2, with(func(c vm.Call, re *regexp.Regexp, text string) (vm.Value, error) {
		at := re.FindStringIndex(text)
		if at == nil {
			return vm.Value{}, nil
		}
		return vm.BoxString(text[at[0]:at[1]]), nil
	}))
	pkg.Func("findAll", 2, with(func(c vm.Call, re *regexp.Regexp, text string) (vm.Value, error) {
		return stringsOf(re.FindAllString(text, -1)), nil
	}))
	pkg.Func("match", 2, with(func(c vm.Call, re *regexp.Regexp, text string) (vm.Value, error) {
		at := re.FindStringSubmatchIndex(text)
		if at == nil {
			return vm.Value{}, nil
		}
		return groups(text, at), nil
	}))
	pkg.Func("matchAll", 2, with(func(c vm.Call, re *regexp.Regexp, text string) (vm.Value, error) {
		all := re.FindAllStringSubmatchIndex(text, -1)
		values := make([]vm.Value, len(all))
		for i, at := range all {
			values[i] = groups(text, at)
		}
		return vm.BoxArray(vm.NewArray(values...)), nil
	}))
	pkg.Func("replace", 3, with(func(c vm.Call, re *regexp.Regexp, text string) (vm.Value, error) {
		if with, ok := c.Arg(2).AsString(); ok {
			return vm.BoxString(re.ReplaceAllString(text, with)), nil
		}
		fn, err := c.Callable(2)
		if err != nil {
			return vm.Value{}, vm.Errorf(vm.KindType, "replace: expected a string or a function to replace with, got %s", c.Arg(2).TypeOf())
		}
		var out strings.Builder
		last := 0
		for _, at := range re.FindAllStringSubmatchIndex(text, -1) {
			put, err := c.Call(fn, groups(text, at))
			if err != nil {
				return vm.Value{}, err
			}
			piece, ok := put.AsString()
			if !ok {
				return vm.Value{}, vm.Errorf(vm.KindType, "replace: the function must return a string, got %s", put.TypeOf())
			}
			out.WriteString(text[last:at[0]])
			out.WriteString(piece)
			last = at[1]
		}
		out.WriteString(text[last:])
		return vm.BoxString(out.String()), nil
	}))
	pkg.Func("split", 2, with(func(c vm.Call, re *regexp.Regexp, text string) (vm.Value, error) {
		return stringsOf(re.Split(text, -1)), nil
	}))
	pkg.Native("escape", vm.Func1(regexp.QuoteMeta))

	pkg.Document("test", "test(pattern, text)", "Whether the pattern matches anywhere in the text.")
	pkg.Document("find", "find(pattern, text)", "The first part of the text the pattern matches, or nil.")
	pkg.Document("findAll", "findAll(pattern, text)", "Every part of the text the pattern matches, as an array of strings.")
	pkg.Document("match", "match(pattern, text)", "The first match as an array of the whole match and then each group, or nil.")
	pkg.Document("matchAll", "matchAll(pattern, text)", "Every match, each as an array of the whole match and then each group.")
	pkg.Document("replace", "replace(pattern, text, with)", "The text with every match replaced: by a string, where $1 is the first group, or by what a function returns for the match.")
	pkg.Document("split", "split(pattern, text)", "The pieces of the text between the matches.")
	pkg.Document("escape", "escape(text)", "The text as a pattern that matches exactly it.")
	return pkg
}
