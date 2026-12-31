package evie_test

import (
	"bytes"
	"errors"
	"testing"
	"testing/fstest"

	"github.com/hxkhan/evie"
	evos "github.com/hxkhan/evie/std/os"
)

func TestStdOS(t *testing.T) {
	t.Setenv("EVIE_TEST_OS", "set")
	var out bytes.Buffer
	eng := evie.New(evie.Options{Args: []string{"one", "two"}, Stdout: &out})
	defer eng.Close()
	_, err := eng.Eval(`package main imports("io", "os")
fn main(first, second) {
	io.println(os.args, first, os.env("EVIE_TEST_OS"), os.env("EVIE_TEST_OS_MISSING"), os.platform.len() > 0)
	io.println(catch(os.exit(256)).message())
	io.println(catch(os.exit("x")).kind)
}`)
	if err == nil {
		_, err = eng.Call("main.main", "one", "two")
	}
	if err != nil {
		t.Fatal(err)
	}
	want := "[\"one\", \"two\"] one set nil true\nexit: the code must be from 0 to 255, got 256\ntype\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// exit stops the script where it is, whatever would catch an error, and the
// tasks it started; the host learns the code and keeps a usable engine
func TestStdOSExit(t *testing.T) {
	var out bytes.Buffer
	eng := evie.New(evie.Options{Stdout: &out})
	defer eng.Close()
	_, err := eng.Eval(`package main imports("io", "os", "time")
fn leave() {
	e := catch(os.exit(3))
	io.println("caught", e)
}
fn main() {
	go fn() {
		time.wait(20)
		io.println("the task went on")
	}()
	e := catch { leave() }
	io.println("after", e)
}`)
	if err == nil {
		_, err = eng.Call("main.main")
	}
	var exit *evos.ExitError
	if !errors.As(err, &exit) || exit.Code != 3 {
		t.Fatalf("got error %v, want an exit with code 3", err)
	}
	if out.Len() != 0 {
		t.Errorf("code ran after exit: %q", out.String())
	}

	out.Reset()
	if _, err = eng.Eval(`package later imports("io")
fn main() { io.println("still usable") }`); err == nil {
		_, err = eng.Call("later.main")
	}
	if err != nil || out.String() != "still usable\n" {
		t.Errorf("after an exit the engine printed %q and gave %v", out.String(), err)
	}
	if _, err = eng.Eval(`package again imports("os")
fn main() { os.exit() }`); err == nil {
		_, err = eng.Call("again.main")
	}
	if !errors.As(err, &exit) || exit.Code != 0 {
		t.Errorf("got error %v, want an exit with code 0", err)
	}
}

// an engine confined to a file system does not show the host's environment
func TestStdOSConfined(t *testing.T) {
	t.Setenv("EVIE_TEST_OS", "set")
	eng := evie.New(evie.Options{FS: fstest.MapFS{}})
	defer eng.Close()
	res, err := eng.Eval(`package main imports("os")
fn main() { return os.env("EVIE_TEST_OS") }`)
	if err == nil {
		res, err = eng.Call("main.main")
	}
	if err != nil || !res.IsNil() {
		t.Errorf("got %v, %v; want nil", res, err)
	}
}
