# Changelog

## 0.2.0 - 2026-12-03

- **Hydro language support (`.hydro`, `source.hydro`)**:
  - New TextMate grammar (`syntaxes/hydro.tmLanguage.json` + generated `syntaxes/hydro.tmLanguage`) and `hydro-language-configuration.json`.
  - Full support for all 34 Hydro keywords, C-style `//` and `/* ... */` comments, `_`-separated numeric literals, scalar & fixed-vector types (`u32x2..4`, `i32x2..4`, `f32x2..4`), pointers (`p.*`), `..<` ranges, `.Variant` shorthand, `const assert`/`const if`/`const for`, methods, Hydro GPU `shader`/`emit` syntax, and embedded Kyogre assembly highlighting inside `[=[ ... ]=]` raw blocks.
- **Kyogre portable GPU shaders (`shader ... end` & `emit ... as ...`)**:
  - Dedicated `shader compute|vertex|fragment` highlighting with nested `if`/`while` handling, `buffer`/`uniform`/`texture`, virtual registers `v0..v127`, system inputs (`global_id`, `local_id`, `wg_id`, `in_pos`, `in_col`, `in_uv`, `instance_id`), memory/sync ops, and all 34 shader builtin functions.
  - `emit <shader> as <adreno_a7xx|amd_rdna2|amd_rdna3|spirv10|shader_ir|gpu.target> [, meta=<prefix>]` highlighting.
- **Kyogre portable CPU assembly, ABI/GPU profiles, and directives**:
  - Support for `do portable`, `pin`, `alias`, `incbin`, `dll_import ... end`, `if_abi`/`elseif_abi`, `if_gpu`/`elseif_gpu`, `abi.*` & `gpu.*` roles/constants, `struct ..., layout=c|abi` & `packed`, `ptr`/`usize`/`isize`/`c_long`/`c_ulong`, `contract` `callback` clause, `advise:contract|callback|vtable|jumptable` pragmas, `region` `shani` feature, `smem*`/`sext*`/`zext*`, `addr.near`, `addr_stack`, `sys_trap`, `invoke`/`tail_invoke`/`invoke_ind`/`tail_invoke_ind`, `assert_distinct`, `@alias`, `:32` views, `frame.<slot>`, `stack` base, `:=`, `*=`, and `>>>=`.
- **Complete x86 & AArch64 ISA parity**:
  - Added full audited coverage for x86 GP/BMI1/BMI2/ADX/VMX/SVM/TSX/CET/UINTR, x87 (`st0..st7`, `st(0)..st(7)`), MMX (`mm0..mm7`), SSE–SSE4.2, AVX/AVX2/FMA3/F16C, AES-NI, PCLMULQDQ, SHA-NI, XSAVE, AVX-512 (`zmm0..zmm31`, `k0..k7`, `zword`/`zmmword`/`fword`/`tword`/`far`), and AArch64 Base/LSE/CRC32/PAuth/BTI/FlagM/FP16/NEON/Crypto/BF16/I8MM/DotProd/FCMA/FRINTTS and debug/PMU/ID system registers.
- **Multi-grammar tooling**:
  - Generalized `scripts/gen.go` to validate all declared languages/grammars (including cross-grammar includes) and generate `.tmLanguage` plists automatically.

## 0.1.0 - 2026-11-27

- Initial release of Kyogre Highlighter registered on `.asm`.
- TextMate grammar (`source.kyogre`) supporting Kyogre x86 (16/32/64-bit, SSE2–SSE4.1, AVX/AVX2/FMA3) and AArch64 (GP, Scalar FP, NEON) syntax.
- Support for `//` and `/* ... */` comments (including `advise:ignore`), strings and byte escapes, labels and `.local` labels, `struct`/`enum`/`contract`/`frame`/`region`, scoped `do ... end` blocks, mechanical expansions, relocation operators, and numeric literals.
- VS Code extension manifest + language configuration, JetBrains TextMate Bundle compatibility, and generated `.tmLanguage` plist for Sublime Text / TextMate.
