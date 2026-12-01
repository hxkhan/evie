# Cross-Language Benchmarks

Compares Evie against other dynamically typed scripting interpreters, and against every widely used language a Go program can embed, on a shared suite of 8 workloads. Every implementation must print the exact checksum in `suites/<name>/expect.txt`, so a broken port fails instead of reporting a misleading time.

## Results

Median wall time of 5 runs after 1 warm-up on P-cores, process startup included.

**Languages you can embed in Go.** Evie is the fastest on every benchmark:

| Benchmark | **Evie** | Kavun | gopher-lua | Tengo | Starlark | goja (JS) | Yaegi (Go) |
| :- | -: | -: | -: | -: | -: | -: | -: |
| `classes` | **30.7ms** | 101.7ms | 161.0ms | 135.0ms | 217.5ms | 176.2ms | 1.58s |
| `closures` | **32.9ms** | 79.6ms | 194.9ms | 124.3ms | 265.8ms | 188.3ms | 894.4ms |
| `fib` | **319.9ms** | 1.26s | 1.65s | 1.65s | 4.53s | 2.44s | 20.45s |
| `mandelbrot` | **76.4ms** | 300.1ms | 262.7ms | 532.4ms | 716.7ms | 1.13s | 459.8ms |
| `matmul` | **36.4ms** | 118.0ms | 104.8ms | 192.8ms | 247.0ms | 246.6ms | 194.8ms |
| `objects` | **32.8ms** | 63.7ms | 99.5ms | 105.5ms | 100.6ms | 130.5ms | 108.2ms |
| `sieve` | **58.1ms** | 194.8ms | 203.5ms | 390.8ms | 413.2ms | 561.9ms | 342.8ms |
| `strings` | **37.3ms** | 95.4ms | 269.5ms | 82.6ms | 59.9ms | 91.0ms | 87.8ms |
| **Geomean** | **53.2ms** | **159.9ms** | **229.8ms** | **236.2ms** | **321.9ms** | **332.7ms** | **550.4ms** |
| **vs Evie** | **1.00x** | **3.01x** | **4.32x** | **4.44x** | **6.05x** | **6.26x** | **10.35x** |

**Interpreters written in C and C++.** Evie is slightly ahead of Lua 5.4 overall, though Lua still wins numeric loops and big dictionaries:

| Benchmark | **Evie** (Go) | Lua 5.4 (C) | QuickJS (C) | Python 3 (C) | V8 `--jitless` (C++) | Wren (C) |
| :- | -: | -: | -: | -: | -: | -: |
| `classes` | **30.7ms** | 36.3ms | 45.0ms | 67.9ms | 72.4ms | 52.9ms |
| `closures` | **32.9ms** | 33.9ms | 47.7ms | 83.9ms | 78.3ms | 74.7ms |
| `fib` | **319.9ms** | 414.6ms | 586.0ms | 848.2ms | 625.2ms | 894.6ms |
| `mandelbrot` | 76.4ms | **59.1ms** | 142.7ms | 212.3ms | 158.7ms | 228.2ms |
| `matmul` | 36.4ms | **26.6ms** | 58.8ms | 79.5ms | 91.5ms | 125.0ms |
| `objects` | 32.8ms | **21.9ms** | 37.7ms | 49.6ms | 67.1ms | 58.2ms |
| `sieve` | 58.1ms | **51.5ms** | 100.7ms | 126.7ms | 118.1ms | 147.2ms |
| `strings` | **37.3ms** | 84.8ms | 40.6ms | 39.4ms | 77.0ms | 327.0ms |
| **Geomean** | **53.2ms** | **54.4ms** | **79.7ms** | **109.2ms** | **115.4ms** | **151.8ms** |
| **vs Evie** | **1.00x** | **1.02x** | **1.50x** | **2.05x** | **2.17x** | **2.86x** |

> Measured on an Intel i5-13400F under Windows 11 (`.\benchmarks\compare\bench.ps1 -Runs 5 -Warmup 1 -Affinity 0x0FFF`). `>1.00x` means Evie is faster.

## Runtimes

The runner builds a fresh `evie` binary from this repository, builds the other Go-embeddable languages from the [`runners`](./runners) module, and picks up whichever of the remaining runtimes are installed on `PATH`:

| Name | Binary | Notes |
|---|---|---|
| `evie` | built from `./evie` | Pure Go interpreter |
| `lua54` | `lua54` or `lua` | PUC Lua 5.4 |
| `qjs` | `qjs` | QuickJS |
| `v8-jitless` | `node --jitless` | V8 Ignition interpreter (no JIT) |
| `python` | `python` or `python3` | CPython 3 |
| `wren` | `wren` | Wren VM |
| `tengo` | `tengo` | Pure Go interpreter |
| `goja` | built from `runners/goja` | JavaScript in Go, embedded with `console.log` writing to stdout |
| `gopher-lua` | built from `runners` (`glua`) | Lua 5.1 in Go; runs the `.lua` programs |
| `kavun` | built from `runners` (`kavun`) | Bytecode VM in Go derived from Tengo; the programs are `.kvn` files |
| `starlark` | built from `runners/starlark` | starlark-go, with `while` and recursion allowed |
| `yaegi` | built from `runners` (`yaegi`) | Interpreted Go; the programs are `.yaegi` files |
| `node-jit` | `node` | Opt-in via `-jit` or `-langs` (V8 TurboFan JIT) |

## Usage

```bash
# Run all 8 benchmarks across all installed interpreters (5 runs + 1 warmup each)
go run ./benchmarks/compare

# Run a subset of benchmarks or runtimes
go run ./benchmarks/compare -filter "fib|sieve" -n 5
go run ./benchmarks/compare -langs evie,lua54,qjs,v8-jitless,wren,tengo

# Include Node.js with V8 JIT enabled
go run ./benchmarks/compare -jit

# Export a Markdown table or JSON report
go run ./benchmarks/compare -md benchmarks/compare/results.md
```

On Windows, [bench.ps1](./bench.ps1) wraps the runner and supports pinning P-cores with `-Affinity` (for example `-Affinity 0x0FFF` on 6P+4E Intel CPUs):

```powershell
.\benchmarks\compare\bench.ps1 -Runs 5 -Affinity 0x0FFF
```

## Workloads

| Benchmark | Stresses |
|---|---|
| `fib` | Recursive function calls (`fib(35)`, 29.86M calls) |
| `sieve` | 1M-element array growth and tight indexed reads/writes |
| `mandelbrot` | Floating-point arithmetic, nested loops, early `break` |
| `matmul` | 120×120 2D nested array indexing and triple-nested loops |
| `closures` | Closure creation, captured mutable state, 1M+ indirect calls |
| `objects` | Dynamic string-keyed hash maps (600k insert/update/read ops) |
| `classes` | OOP instantiation, fields, sibling method calls, polymorphic dispatch |
| `strings` | Concatenation, `split`, `join`, `replace`, `contains`, allocation/GC |
