// Kyogre Highlighter syntax sample
/* Multi-line block comment covering x86-64, AArch64, portable CPU assembly,
   ABI/GPU profiles, contracts, structs, frames, regions, and GPU shaders. */

if_abi sysv_x64
    import "std/abi/linux.asm" as lsys
elseif_abi aapcs64
    import "std/abi/linux.asm" as lsys
elseif_arch x86_64
    include once "std/mem.asm" as mem
end

if_gpu amd_rdna2
    SHADER_ALIGN_REQ = gpu.SHADER_ALIGN
elseif_gpu adreno_a7xx
    SHADER_ALIGN_REQ = gpu.SHADER_ALIGN
end

pin state @ sysv_x64:r15, aapcs64:x28
alias sum_entry = sum_u64

export sum_entry function
extern ext_fn function

bits 64
org 0x400000

BUF_SIZE = 4096
PI_F32   = 3.1415926
HEX_FLT  = 0x1.8p+1
MASK_BIN = 0b10101100

struct Span, layout=c
    ptr_val: ptr
    len:     usize
    cb:      ptr        // advise:callback on_span_cb
    pad 8
    align 16
end
assert Span.SIZE == 32

enum Mode
    RAW = 0
    ELF64_OBJ
end

dll_import k32, "KERNEL32.dll"
    ExitProcess
    WriteFile
end

region ram, address=0x80000000
scratch: reserve u8[4096], align=4096
end

contract on_span_cb
    callback
    inputs    abi.arg0, abi.arg1
    outputs   abi.ret0
    clobbers  abi.volatile_gp, flags
    stack_max 64
    stack_net 0
end

contract sum_u64
    inputs    abi.arg0, abi.arg1, state
    outputs   abi.ret0
    clobbers  abi.arg0, abi.arg1, abi.arg2, abi.t0, flags
    stack_max 64
    stack_net 0
end

// Portable GPU compute shader (0 bytes at declaration)
shader compute xor_rgba, local=(8, 8, 1), shared=256
    buffer  fb    @ 0
    uniform width @ 0

    let gx @ v0, gy @ v1, w @ v2, off @ v3
    let x  @ v4, g8 @ v5, b16 @ v6, px @ v7, f @ v8

    gx  = global_id.x
    gy  = global_id.y
    w   = width
    off = gy * w
    off = off + gx
    off = off << 2

    if u32 gx < w then
        f   = u32_to_f32(gx)
        f   = fma(f, 0.5, 0.25)
        f   = ffract(f)
        f   = fsin_turn(f)
        x   = gx ^ gy
        g8  = gy << 8
        px  = gx | g8
        b16 = x << 16
        px  = px | b16
        px  = px | 0xff000000
        store_shared32 [0], px
        barrier
        store32 fb[off], px
    end
    end_shader
end

// Portable fragment shader
shader fragment quad_fs
    texture albedo @ 0
    v8 = bary(0)
    v9 = bary_last(1)
    (v0, v1, v2, v3) = sample2d(albedo, v8, v9)
    end_shader
end

region text, requires=asimd, align=16
sum_u64:
    do portable
        let p @ abi.arg0, n @ abi.arg1, acc @ abi.ret0
        let v @ abi.t0, tmp @ abi.s0
        assert_distinct p, n, tmp

        frame save abi.lr, abi.s0, locals(spill: u64), align 16
            acc = 0
            tmp := p
            mem64[stack + frame.spill] = tmp
            addr.near @v, msg
            addr_stack @v, frame.spill

            while n ~= 0
                v = mem64[p + 8]
                v = sext32(v)
                v:32 += 1
                acc += v
                acc >>>= 1
                p += 8
                n -= 1
            end

            if_arch x86
                bswap @acc:32
            elseif_arch aarch64
                rev @acc:32, @acc:32
            end

            invoke_ind @tmp // advise:contract on_span_cb
        end
        ret
    end

// Native AArch64 (LSE, PAuth, FP16/BF16, NEON)
a64_native:
    paciasp
    casal x0, x1, [x2]
    ldaddal w3, w4, [x2]
    bfdot v0.4s, v1.8h, v2.8h
    mrs x5, mdscr_el1
    adrp x4, got(ext_fn)
    ldr x4, [x4, got_lo12(ext_fn)]
    autiasp
    ret

// Native x86-64 (BMI2, x87, AVX2, AVX-512, SHA-NI)
first_set: bsf ecx, eax
    mov eax, 1 // advise:ignore smaller-immediate
    lock xadd qword [rdi + rcx*8], rax
    pext rax, rbx, rcx
    vfmadd213ps ymm0, ymm1, ymm2
    vmovdqu64 zmm0, zword [rdi]
    kmovw k1, eax
    sha256rnds2 xmm0, xmm1
    fld st(0)
    faddp st(1), st(0)
    sys_trap 60
    ret

// Emit portable shaders + raw binary payload
align 128
sh_xor:
    emit xor_rgba as gpu.target, meta=sh_xor
sh_fs:
    emit quad_fs as amd_rdna3

msg: cstr "Hello\tKyogre\x0a"
raw: byte 'K', '\0'
flt: f32 1.5, -inf, nan
blob: incbin "assets/lut.bin"
padto 512
end
