package evie_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hxkhan/evie/std/fs"
	"github.com/hxkhan/evie/std/io"
	"github.com/hxkhan/evie/std/json"
	"github.com/hxkhan/evie/std/math"
	evos "github.com/hxkhan/evie/std/os"
	"github.com/hxkhan/evie/std/regex"
	"github.com/hxkhan/evie/std/time"
	"github.com/hxkhan/evie/vm"
)

var stdPackages = map[string]*vm.Package{
	"io": io.Construct(), "math": math.Construct(), "fs": fs.Construct(),
	"time": time.Construct(), "json": json.Construct(), "os": evos.Construct(), "regex": regex.Construct(),
}

// every member of the standard library tells tools how to call it and what it does
func TestStdlibIsDocumented(t *testing.T) {
	for name, pkg := range stdPackages {
		for _, member := range pkg.Members() {
			m, ok := pkg.Describe(member)
			if !ok || m.Doc == "" || m.Signature == "" {
				t.Errorf("%s.%s has no description", name, member)
				continue
			}
			if !strings.HasPrefix(m.Signature, member) {
				t.Errorf("%s.%s: the signature %q does not start with its name", name, member, m.Signature)
			}
		}
	}
}

// the Standard Library page of the site names every member, and marks exactly
// the ones that yield. The page is data (site/src/reference/stdlib.mjs), read
// here as text: a package starts at its `id: "name"`, anything written as
// `name(` in backticks or as pkg.name counts as naming a member, and a member
// yields when a line or sentence that names it says **yields**.
func TestReferenceMatchesStdlib(t *testing.T) {
	text, err := os.ReadFile("site/src/reference/stdlib.mjs")
	if err != nil {
		t.Fatal(err)
	}
	heading := regexp.MustCompile(`^\s*id: "([a-z]+)",$`)
	ticked := regexp.MustCompile("`(?:[a-z]+\\.)?([A-Za-z0-9]+)")
	// a checkout on Windows may end its lines with \r\n
	units := strings.NewReplacer("\r\n", "\n", `\n`, "\n", ". ", "\n").Replace(string(text))

	listed := map[string]map[string]bool{} // package -> members the page names
	yields := map[string]map[string]bool{} // package -> members it says yield
	var pkgName string
	for _, line := range strings.Split(units, "\n") {
		if m := heading.FindStringSubmatch(line); m != nil {
			pkgName = m[1]
			listed[pkgName], yields[pkgName] = map[string]bool{}, map[string]bool{}
			continue
		}
		pkg := stdPackages[pkgName]
		if pkg == nil {
			continue
		}
		names := ticked.FindAllStringSubmatch(line, -1)
		names = append(names, regexp.MustCompile(`\b`+pkgName+`\.([A-Za-z0-9]+)`).FindAllStringSubmatch(line, -1)...)
		for _, m := range names {
			if _, ok := pkg.Describe(m[1]); !ok {
				continue // a word in backticks that is not a member
			}
			listed[pkgName][m[1]] = true
			if strings.Contains(line, "**yields**") {
				yields[pkgName][m[1]] = true
			}
		}
	}
	for pkgName, pkg := range stdPackages {
		if listed[pkgName] == nil {
			t.Errorf("the page has no table for %s", pkgName)
			continue
		}
		for _, member := range pkg.Members() {
			if !listed[pkgName][member] {
				t.Errorf("the page does not name %s.%s", pkgName, member)
				continue
			}
			if d, _ := pkg.Describe(member); d.Yields != yields[pkgName][member] {
				t.Errorf("%s.%s: the page says yields=%v, the code says %v", pkgName, member, yields[pkgName][member], d.Yields)
			}
		}
	}
}
