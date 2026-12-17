<!--
Copyright 2026 PolitePixels Limited

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

This project stands against fascism, authoritarianism, and all forms of
oppression. We built this to empower people, not to enable those who would
strip others of their rights and dignity.
-->

# asmgen

A library for generating Plan 9 assembly (`.s`) files for Go on multiple architectures.

Describe handlers in Go and emit `.s` files through the reference adapters or your own.
Commit the output and validate it in CI to detect differences from the generator.

You choose instructions and allocate registers. The AMD64 and ARM64 adapters
check branch conditions and reject conflicting jump table registers. The
WebAssembly, PowerPC and IBM Z adapters validate emitted handler bodies for
instruction forms that Go's assembler accepts but may encode incorrectly.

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
| `asmgen_arch_ppc64`, `asmppc64` | PowerPC 64-bit (`ppc64le`, `ppc64`, `ppc64x`) |
| `asmgen_arch_s390x`, `asms390x` | IBM Z 64-bit (`s390x`) |
| `asmgen_arch_wasm`, `asmwasm` | WebAssembly |

Look for `Operation<Name>` for instructions and `Directive<Name>` for directives.
The wasm package uses Go assembler spellings directly. Check the operand order
before porting an instruction between targets, especially for subtraction and
division.

The packages include SIMD instructions for SSE2 through SSE4.2, AVX2, AVX-512,
NEON, VMX, VSX, IBM Z Vector Facility and WebAssembly SIMD128.

## Generating and validating

A handler emits one assembly function. This example defines `noop` and groups it into
`noop_amd64.s` using the reference amd64 adapter.

The examples assume a generator function with a `ctx context.Context` parameter.
Import `fmt`, `piko.sh/asmgen` and `piko.sh/asmgen/asmgen_arch_amd64`. Give the
last import the alias `amd64`.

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

Open the project root with `NewDiskFileSystem` to write files. The file system
confines paths to that root and replaces each file atomically.

```go
fileSystem, err := asmgen.NewDiskFileSystem(repositoryRoot)
if err != nil {
    return err
}
defer fileSystem.Close()
```

To write the generated files, call `GenerateFiles`.

```go
return asmgen.GenerateFiles(ctx, fileSystem, architectures, groups, nil, nil)
```

For a read-only CI check, use `NewReadOnlyDiskFileSystem` with an existing root.
`GenerateAndValidate` reports missing files and the first differing line in each
changed file. Return an error on mismatches to fail the check. Validation reads
up to 64 MiB per file by default. Pass `asmgen.WithMaximumReadBytes` to the
constructor to change that limit.

```go
fileSystem, err := asmgen.NewReadOnlyDiskFileSystem(repositoryRoot)
if err != nil {
    return err
}
defer fileSystem.Close()

mismatches, err := asmgen.GenerateAndValidate(
    ctx, fileSystem, architectures, groups, nil, nil,
)
if err != nil {
    return err
}
if len(mismatches) != 0 {
    return fmt.Errorf("%d generated files differ", len(mismatches))
}
return nil
```

To inspect the output before writing, call `RenderFiles`. Pass the resulting
`[]RenderedFile` to `WriteFiles` or `ValidateFiles`. Custom readers and writers
receive the caller's context.

Invalid paths and duplicate outputs return `ErrInvalidPath` and
`ErrDuplicateOutput`, respectively. Rendering finishes before the first write.
If a write fails, earlier files may already have changed. When asmgen detects
cancellation, `errors.Is` matches both `ErrCancelled` and `context.Cause(ctx)`.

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

### PowerPC and IBM Z

Use `Emitter.DataBytes` with the target's `ByteOrder()` to preserve the order of
bytes in memory. The method requires a concrete byte order.

For PowerPC, choose `NewLittleEndian` for `ppc64le` or `NewBigEndian` for `ppc64`.
Use `NewShared` for a single `ppc64x` file only when the code works in both byte
orders. The adapter defaults to POWER8. Set `WithISA` to `ISAPower9` or
`ISAPower10` to use newer instructions and restrict the generated build tags.

For IBM Z, `asmgen_arch_s390x.New` defaults to z13 VX. Use `WithFeatureLevel`
with `FeatureZ14VXE` for four-lane float32 arithmetic or `FeatureZ15VXE2` for
byte-reversed vector loads and stores. Use `ConditionOrdered` for an ordered
branch. Go 1.27 encodes `BVC` with a zero mask, so it never branches.

## Adapter checks

Implement `HandlerValidator` on a custom adapter to check each emitted body with
`ValidateHandler(ctx, name, body)`. The built-in validators parse the body as a
frameless `TEXT` function without the group's includes or the handler's flags.

Errors identify the file and handler. A validator error or panic normally wraps
`ErrHandlerValidation`. Cancellation takes precedence over a returned validator
error. A panic in `Emit` wraps `ErrHandlerEmission`.
