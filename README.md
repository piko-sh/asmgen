# asmgen

A library for generating Plan 9 assembly (`.s`) files for Go on multiple architectures.

Describe handlers in Go and emit `.s` files through the reference adapters or your own.
Commit the output and validate it in CI to detect differences from the generator.

`asmgen` emits text for Go's assembler (`go tool asm`). You handle instruction selection
and register allocation. The wasm adapter also validates instruction forms that Go's
assembler can accept incorrectly.

Module `piko.sh/asmgen`. Go 1.27. Apache-2.0.

## Install

```sh
go get piko.sh/asmgen
```

## Reference adapters

| Package | Target |
| --- | --- |
| `asmgen_arch_amd64`, `asmamd64` | x86-64 |
| `asmgen_arch_arm64`, `asmarm64` | ARM 64-bit |
| `asmgen_arch_wasm`, `asmwasm` | WebAssembly |

The SIMD mnemonic packages cover SSE2 through SSE4.2, AVX2, NEON and WebAssembly SIMD128.
Constants are named `Operation<Name>` for instructions and `Directive<Name>` for
directives (the wasm package uses the assembler's own spelling). Each non-commutative
constant states its Go operand order. The wasm constants document division traps,
wrapped shift counts and NaN behaviour.

## Generating and validating

A handler emits one assembly function. This example defines `noop` and groups it into
`noop_amd64.s` using the reference amd64 adapter.

The examples use `piko.sh/asmgen`, `piko.sh/asmgen/asmgen_arch_amd64` imported as
`amd64`, and `fmt`.

```go
handler := asmgen.HandlerDefinition[*amd64.AMD64Arch]{
    Name:      "noop",
    FrameSize: "$0-0",
    Emit: func(emitter *asmgen.Emitter, architecture *amd64.AMD64Arch) {
        architecture.Return(emitter)
    },
}
architectures := []*amd64.AMD64Arch{amd64.New()}
groups := []asmgen.FileGroup[*amd64.AMD64Arch]{
    {
        BaseName:  "noop",
        OutputDir: ".",
        Handlers:  []asmgen.HandlerDefinition[*amd64.AMD64Arch]{handler},
    },
}
```

Inside your generator function, open the project root for either operation.
`DiskFileSystem` confines file access to that root and writes files atomically.

```go
fileSystem, err := asmgen.NewDiskFileSystem(repositoryRoot)
if err != nil {
    return err
}
defer fileSystem.Close()
```

To write the generated files, call `GenerateFiles`.

```go
return asmgen.GenerateFiles(fileSystem, architectures, groups, nil, nil)
```

For CI, use `GenerateAndValidate` to compare the generated output with existing files
without writing them. It reports the first differing line in each file. Return an error
when mismatches are found so CI fails.

```go
mismatches, err := asmgen.GenerateAndValidate(fileSystem, architectures, groups, nil, nil)
if err != nil {
    return err
}
if len(mismatches) != 0 {
    return fmt.Errorf("%d generated files differ", len(mismatches))
}
return nil
```

Invalid inputs return errors such as `ErrInvalidPath` or `ErrDuplicateOutput`. Every file
is generated before any is written, so a failing handler leaves the files on disk
untouched.

### WebAssembly

Use the wasm adapter for whole kernels, such as vector operations or bulk byte loops.
It provides structured control flow and ABI0 argument and result access. Go's wasm
assembler allows `CALL` only at the top level of a function.

WebAssembly instructions use an operand stack. The `R`, `F` and `V` registers are local
variables accessed with `Get` and `Set`. `Block`, `Loop` and `If` close their scopes
automatically, and branches use labels.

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

Division helpers follow Go's rules and branch to a chosen scope on a zero divisor
instead of trapping.

`WasmArch` validates emitted handlers, including raw `Instruction` lines. It rejects
instruction forms Go's encoder cannot encode correctly. Use `I8x16Swizzle` with a
`V128Const` index table in place of `I8x16Shuffle16`.

## Adapter checks

`HandlerValidator` lets a custom adapter check each emitted handler. Generation and
validation return handler failures and recovered panics as errors with the file and
handler name.
