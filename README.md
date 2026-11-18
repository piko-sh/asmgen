# asmgen

A library for generating Plan 9 assembly (`.s`) files for Go on multiple architectures.

Describe a handler in Go and emit one `.s` file per architecture through adapters you
write. Commit the output and validate it in CI to detect differences from the generator.

`asmgen` emits text for Go's assembler (`go tool asm`). You handle instruction selection
and register allocation. The wasm adapter also validates instruction forms that Go's
assembler can accept incorrectly.

Module `piko.sh/asmgen`. Go 1.27. Apache-2.0.

## Install

```sh
go get piko.sh/asmgen
```

## Reference adapters

| Package | Target | Offers |
| --- | --- | --- |
| `asmgen_arch_amd64`, `asmamd64` | x86-64 | register moves, typed branch conditions, mnemonic constants |
| `asmgen_arch_arm64`, `asmarm64` | ARM 64-bit | register moves, typed branch conditions, mnemonic constants |
| `asmgen_arch_wasm`, `asmwasm` | WebAssembly | structured control, ABI0 frame accessors, counted loops, Go-semantics division, a body validator, mnemonic constants |

The SIMD mnemonic packages cover SSE2 through SSE4.2, AVX2, NEON and WebAssembly SIMD128.
Constants are named `Operation<Name>` for instructions and `Directive<Name>` for directives
(the wasm package uses the assembler's own spelling). Each non-commutative constant states
its Go operand order. The wasm constants document division traps, wrapped shift counts
and NaN behaviour.

`Signature` names argument and result slots for assembly functions. `Labels` supplies
unique labels, and `Emitter` provides alignment and constant-table helpers.
`MemoryFileSystem` captures generated files in memory for tests.

## Generating and validating

`GenerateFiles` writes generated files. `GenerateAndValidate` reports the first differing
line in each file that differs from the generated output.

`DiskFileSystem` confines file access to a project root and writes files atomically.
`WithMaxReadBytes` controls the validation read limit, which defaults to 64 MiB.

```go
fileSystem, err := asmgen.NewDiskFileSystem(repositoryRoot)
if err != nil {
    return err
}
defer fileSystem.Close()

if err := asmgen.GenerateFiles(fileSystem, architectures, groups, nil, nil); err != nil {
    return err
}
mismatches, err := asmgen.GenerateAndValidate(fileSystem, architectures, groups, nil, nil)
```

Invalid inputs return errors such as `ErrInvalidPath` or `ErrDuplicateOutput`. Every file
is generated before any is written, so a failing handler leaves the files on disk untouched.

### WebAssembly

Use the wasm adapter for whole kernels, such as vector operations or bulk byte loops.
It provides structured control flow and ABI0 argument and result access. Go's wasm
assembler allows `CALL` only at the top level of a function.

WebAssembly instructions take their operands from a stack and
push their result. The `R`, `F` and `V` registers are local variables moved with `Get` and
`Set`. Control flow uses nested `Block` and `Loop` scopes with depth-based branches.

```go
body := asmgen_arch_wasm.NewBody(emitter)
body.Block("done", func() {
    body.Loop("next", func() {
        body.Op(asmwasm.Get, "R1")
        body.Op(asmwasm.I64Eqz)
        body.BrIf("done")
        // ...
        body.Br("next")
    })
})
body.StoreResult(signature, "ret", func() { body.Op(asmwasm.Get, "R2") })
```

`Block`, `Loop` and `If` close their scopes automatically, and branches use labels.
`CountedLoop` runs a bottom-tested loop with one branch per iteration, `LoadAt` reads
through memory offsets, and `DivideSigned64` and its siblings give Go's division results,
branching to a scope of your choice on a zero divisor instead of trapping.
`WasmArch` validates emitted handlers, including raw `Instruction` lines. It rejects
instruction forms Go's encoder cannot encode correctly. Use `I8x16Swizzle` with a
`V128Const` index table in place of `I8x16Shuffle16`.

## Adapter checks

`HandlerValidator` lets an adapter check each emitted handler. Helpers can report errors
with `Emitter.Fail`, and a panicking handler is recovered into an error. Header and Go file
emitters can report errors through `EmitWithError`. Generation and validation return these
errors with the file and handler name.

See the [changelog](CHANGELOG.md) for release changes and migration notes.
