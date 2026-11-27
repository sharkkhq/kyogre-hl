# Changelog

## 0.1.0 - 2026-11-27

- Initial release of Kyogre Highlighter registered on `.asm`.
- TextMate grammar (`source.kyogre`) supporting Kyogre x86 (16/32/64-bit, SSE2–SSE4.1, AVX/AVX2/FMA3) and AArch64 (GP, Scalar FP, NEON) syntax.
- Support for `//` and `/* ... */` comments (including `advise:ignore`), strings and byte escapes, labels and `.local` labels, `struct`/`enum`/`contract`/`frame`/`region`, scoped `do ... end` blocks, mechanical expansions, relocation operators, and numeric literals.
- VS Code extension manifest + language configuration, JetBrains TextMate Bundle compatibility, and generated `.tmLanguage` plist for Sublime Text / TextMate.
