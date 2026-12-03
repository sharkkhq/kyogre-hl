# Kyogre Highlighter

Fast, zero-dependency syntax highlighting for the **Kyogre** toolchain — covering **Kyogre Assembly (`.asm`)**, **Portable GPU Shaders**, and **Hydro (`.hydro`)**.

Built on pure TextMate grammars with no runtime overhead, ready for VS Code, Cursor, VSCodium, Windsurf, JetBrains IDEs, Sublime Text, TextMate, `bat`, and Shiki.

---

## Features

- **Kyogre Assembly (`.asm`)**
  - Complete **x86** (16/32/64-bit GP, BMI1/2, ADX, VMX/SVM, TSX, CET, UINTR, x87, MMX, SSE–SSE4.2, AVX/AVX2/FMA3/F16C, AES-NI, PCLMULQDQ, SHA-NI, XSAVE, AVX-512 subset) and **AArch64** (Base, LSE atomics, CRC32, PAuth, BTI, FlagM, Scalar FP, FP16, NEON, Crypto, BF16, I8MM, DotProd, FCMA, FRINTTS).
  - **Portable CPU Assembly**: `do portable`, `abi.*` roles & constants, `pin`, `alias`, `frame`, `addr.near`, `addr_stack`, `invoke`/`tail_invoke`/`invoke_ind`/`tail_invoke_ind`, `sys_trap`, `smem*`/`sext*`/`zext*`, `assert_distinct`, `:=`, and `:32` width views.
  - **Contracts, Layouts & Profiles**: `contract` (including `callback`), `struct` (`layout=c|abi`, `packed`), `enum`, `region`, `dll_import`, `if_arch`/`if_abi`/`if_gpu`/`if_const`, `gpu.*` constants, and `advise:` comment pragmas.
  - **Portable GPU Shaders**: `shader compute|vertex|fragment ... end` blocks, `buffer`/`uniform`/`texture`, virtual registers `v0..v127`, system inputs, all 34 shader builtins, and `emit ... as <target|gpu.target>`.
- **Hydro (`.hydro`)**
  - All 34 Hydro keywords, C-style `//` and `/* ... */` comments, `_`-separated numeric literals, scalar & fixed-vector types (`u32x2..4`, `i32x2..4`, `f32x2..4`), pointers (`&x`, `p.*`), `for ..<`, `match`/`when` with `.Variant` shorthand, `const assert`/`const if`/`const for`, methods (`T.method` / `x:method`), and Hydro GPU `shader`/`emit` syntax.
  - **Embedded Kyogre Assembly**: Full Kyogre highlighting inside `[=[ ... ]=]` raw `asm` blocks.

---

## Syntax Preview

### Portable Kyogre Assembly & Contracts (`.asm`)

```asm
pin state @ sysv_x64:r15, aapcs64:x28

contract sum_u64
    inputs    abi.arg0, abi.arg1, state
    outputs   abi.ret0
    clobbers  abi.arg0, abi.arg1, abi.t0, flags
    stack_max 0
    stack_net 0
end

sum_u64:
    do portable
        let p @ abi.arg0, n @ abi.arg1, acc @ abi.ret0, v @ abi.t0
        acc = 0
        while n ~= 0
            v = mem64[p]
            acc += v
            p += 8
            n -= 1
        end
        ret
    end
```

### Portable GPU Shaders (`.asm`)

```asm
shader compute xor_rgba, local=(8, 8, 1)
    buffer  fb    @ 0
    uniform width @ 0

    let gx @ v0, gy @ v1, w @ v2, off @ v3
    let x  @ v4, g8 @ v5, b16 @ v6, px @ v7

    gx  = global_id.x
    gy  = global_id.y
    w   = width
    off = gy * w
    off = off + gx
    off = off << 2

    x   = gx ^ gy
    g8  = gy << 8
    px  = gx | g8
    b16 = x << 16
    px  = px | b16
    px  = px | 0xff000000

    store32 fb[off], px
    end_shader
end

align 128
sh_xor:
    emit xor_rgba as gpu.target
```

### Hydro with Inline Kyogre Assembly & Shaders (`.hydro`)

```lua
struct Point
    x: u64
    y: u64
end
const assert(sizeof(Point) == 16)

function bswap32(x: u32): u32
    local out: u32
    asm portable (in(v = x @ abi.arg0), out(r = out @ abi.ret0), clobber()) [=[
        if_arch x86
            bswap @v:32
            @r:32 = @v:32
        elseif_arch aarch64
            rev @r:32, @v:32
        end
    ]=]
    return out
end

export "c" function sum_range(n: u64): u64
    local acc: u64 = 0
    for i in 0 ..< n do
        acc += i
    end
    return acc
end
```

---

## Editor Support

- **VS Code / Cursor / VSCodium / Windsurf**: Install **Kyogre Highlighter** (`sharkk.kyogre-hl`) from the Visual Studio Marketplace.
- **JetBrains IDEs (CLion, IntelliJ IDEA, Rider, Fleet)**: **Settings → Editor → TextMate Bundles → +** and select this repository directory.
- **Sublime Text / TextMate**: Copy `syntaxes/kyogre.tmLanguage` and `syntaxes/hydro.tmLanguage` into your user packages directory.
- **bat / Shiki**: Use `syntaxes/kyogre.tmLanguage.json` (`source.kyogre`) and `syntaxes/hydro.tmLanguage.json` (`source.hydro`).

## License

MIT
