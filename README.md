# Kyogre Highlighter

Slim, fast TextMate syntax highlighter for **Kyogre assembly** (`.asm`) and **Hydro** (`.hydro`), covering:

- **Kyogre Assembly (`.asm`, `source.kyogre`)**:
  - Full x86 (16/32/64-bit GP, BMI1/2, ADX, VMX/SVM, TSX, CET, UINTR, x87, MMX, SSE–SSE4.2, AVX/AVX2/FMA3/F16C, AES-NI, PCLMULQDQ, SHA-NI, XSAVE, AVX-512 subset) and AArch64 (Base, LSE atomics, CRC32, PAuth, BTI, FlagM, Scalar FP, FP16, NEON, Crypto, BF16, I8MM, DotProd, FCMA, FRINTTS).
  - Portable CPU assembly (`do portable`, `abi.*` roles & constants, `pin`, `alias`, `frame`, `addr.near`, `addr_stack`, `invoke`/`tail_invoke`/`invoke_ind`/`tail_invoke_ind`, `sys_trap`, `smem*`/`sext*`/`zext*`, `assert_distinct`, `:=`, `:32` views).
  - Orthogonal ABI/GPU profiles (`if_abi`, `if_gpu`, `gpu.*`), `struct` (`layout=c|abi`/`packed`), `enum`, `contract` (`callback`, `advise:` pragmas), `dll_import`, `region`, and `incbin`.
  - First-class portable GPU shaders (`shader compute|vertex|fragment ... end`, virtual registers `v0..v127`, `buffer`/`uniform`/`texture`, shader builtins, and `emit ... as <target|gpu.target>`).
- **Hydro (`.hydro`, `source.hydro`)**:
  - All 34 reserved keywords, C-style `//` and `/* ... */` comments, `_`-separated numeric literals, scalar & fixed-vector types (`u32x2..4`, `i32x2..4`, `f32x2..4`), pointers (`&x`, `p.*`), `for ..<`, `match`/`when` with `.Variant` shorthand, `const assert`/`const if`/`const for`, methods (`T.method` / `x:method`), Hydro GPU `shader`/`emit` syntax, and embedded Kyogre assembly highlighting inside `[=[ ... ]=]` raw blocks.

## Supported IDEs

Built on canonical TextMate JSON grammars (`syntaxes/kyogre.tmLanguage.json` and `syntaxes/hydro.tmLanguage.json`) with generated plists (`syntaxes/*.tmLanguage`) and zero runtime dependencies:

### VS Code / Cursor / VSCodium / Windsurf (Primary)

**Install from `.vsix`:**

```bash
npm run package
code --install-extension kyogre-hl-0.2.0.vsix
```

**Local dev symlink:**

```bash
ln -s /path/to/kyogre-hl ~/.vscode/extensions/sharkk.kyogre-hl-0.2.0
```

Reload the window and open any `.asm` or `.hydro` file.

### JetBrains IDEs (CLion, IntelliJ IDEA, Rider, Fleet)

1. Open **Settings → Editor → TextMate Bundles**.
2. Click **+** and select the `kyogre-hl` directory directly (JetBrains reads `package.json` and `syntaxes/*.tmLanguage.json`).

### Sublime Text / TextMate

Copy `syntaxes/kyogre.tmLanguage` and `syntaxes/hydro.tmLanguage` into your user packages directory:

- **Sublime Text (Linux):** `~/.config/sublime-text/Packages/User/`
- **Sublime Text (macOS):** `~/Library/Application Support/Sublime Text/Packages/User/`
- **Sublime Text (Windows):** `%APPDATA%\Sublime Text\Packages\User\`

### bat / Shiki / GitHub Linguist

Point `bat` or Shiki directly at `syntaxes/kyogre.tmLanguage.json` (`source.kyogre`) and `syntaxes/hydro.tmLanguage.json` (`source.hydro`).

## Development & Packaging

```bash
# Regenerate syntaxes/*.tmLanguage plists & validate manifest/grammars
go run scripts/gen.go

# Verify plists are in sync with syntaxes/*.tmLanguage.json
go run scripts/gen.go --check

# Package a ready-to-distribute .vsix for VS Code / Open VSX
npm run package
```

## Automated Publishing (Visual Studio Marketplace)

`.github/workflows/publish.yml` publishes via [Visual Studio Marketplace Trusted Publishing (OIDC)](https://code.visualstudio.com/api/working-with-extensions/publishing-extension#publish-with-github-actions-and-trusted-publishing) — no PAT secret required.

### One-Time Marketplace Policy Setup

1. Open the [Visual Studio Marketplace publisher management page](https://marketplace.visualstudio.com/manage) for `sharkk`.
2. Go to **Trusted Publishing → Create**:
   - **Repository owner:** `sharkkhq`
   - **Repository:** `kyogre-hl`
   - **Workflow:** `publish.yml`
   - **Environment:** *(leave empty)*
3. Push a matching version tag (e.g. `git tag v0.2.0 && git push origin v0.2.0`) or run **Publish Extension** manually from the Actions tab.

## License

MIT
