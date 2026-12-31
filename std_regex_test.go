package evie_test

import (
	"fmt"
	"strings"
	"testing"
)

func regexCase(t *testing.T, expr string) (string, error) {
	t.Helper()
	res, err := runCode(fmt.Sprintf("package main imports(\"regex\")\nfn main() {\n\treturn %s\n}", expr))
	return res.String(), err
}

func TestStdRegex(t *testing.T) {
	for expr, want := range map[string]string{
		`regex.test("^\\d+$", "123")`:                                       `true`,
		`regex.test("^\\d+$", "12a")`:                                       `false`,
		`regex.test("b", "abc")`:                                            `true`,
		`regex.find("\\d+", "a 12 b 345")`:                                  `12`,
		`regex.find("\\d+", "none")`:                                        `nil`,
		`regex.findAll("\\d+", "a 12 b 345")`:                               `["12", "345"]`,
		`regex.findAll("x", "none")`:                                        `[]`,
		`regex.findAll("é.", "héllo éa")`:                                   `["él", "éa"]`,
		`regex.match("(\\w+)@(\\w+)(:\\d+)?", "to ada@site")`:               `["ada@site", "ada", "site", nil]`,
		`regex.match("z", "abc")`:                                           `nil`,
		`regex.matchAll("(\\w)=(\\d)", "a=1, b=2")`:                         `[["a=1", "a", "1"], ["b=2", "b", "2"]]`,
		`regex.matchAll("z", "abc")`:                                        `[]`,
		`regex.replace("(\\w+) (\\w+)", "hello world", "$2 $1")`:            `world hello`,
		`regex.replace("\\d+", "a1 b22 c333", fn(m) => string(m[0].len()))`: `a1 b2 c3`,
		`regex.replace("(\\w)(\\d)", "a1 b2", fn(m) => m[2] + m[1])`:        `1a 2b`,
		`regex.replace("x", "abc", fn(m) => "never")`:                       `abc`,
		`regex.split("\\s*,\\s*", "a , b,c ,d")`:                            `["a", "b", "c", "d"]`,
		`regex.split(",", "")`:                                              `[""]`,
		`regex.escape("1+1=2?")`:                                            `1\+1=2\?`,
		`regex.test(regex.escape("1+1=2?"), "so 1+1=2? yes")`:               `true`,
		`regex.test("(?i)HELLO", "hello")`:                                  `true`,
	} {
		got, err := regexCase(t, expr)
		if err != nil {
			t.Errorf("%s: %v", expr, err)
		} else if got != want {
			t.Errorf("%s: got %s, want %s", expr, got, want)
		}
	}
}

func TestStdRegexErrors(t *testing.T) {
	for expr, want := range map[string]string{
		`regex.test("(", "x")`:                   "the pattern is not valid: missing closing ): `(`",
		`regex.find("a{2,1}", "x")`:              "the pattern is not valid: invalid repeat count: `{2,1}`",
		`regex.test(3, "x")`:                     "test: argument 1 must be a string, got number",
		`regex.test("x", nil)`:                   "test: argument 2 must be a string, got nil",
		`regex.replace("a", "a", 3)`:             "replace: expected a string or a function to replace with, got number",
		`regex.replace("a", "a", fn(m) => 3)`:    "replace: the function must return a string, got number",
		`regex.replace("a", "a", fn(m) => m.no)`: "no member 'no' on an array",
	} {
		_, err := regexCase(t, expr)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got error %v, want %q", expr, err, want)
		}
	}
}

// more patterns than the package keeps compiled still all work
func TestStdRegexManyPatterns(t *testing.T) {
	res, err := runCode(`package main imports("regex")
fn main() {
	var hits := 0
	var i := 0
	while i < 600 {
		if regex.test("^n" + string(i) + "$", "n" + string(i)) { hits++ }
		if regex.test("^n0$", "n0") { hits++ }
		i++
	}
	return hits
}`)
	if err != nil || res.String() != "1200" {
		t.Errorf("got %v, %v; want 1200", res, err)
	}
}
