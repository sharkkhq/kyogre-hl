// Kyogre Highlighter syntax sample
/* Multi-line block comment covering x86-64, AArch64,
   contracts, structs, frames, regions, and scoped extensions. */

if_arch aarch64
import "std/abi/linux.asm" as lsys
elseif_arch x86_64
include once "std/mem.asm" as mem
end

export sum_u64 function
extern ext_fn function

bits 64
org 0x400000

BUF_SIZE = 4096
PI_F32   = 3.1415926
HEX_FLT  = 0x1.8p+1
MASK_BIN = 0b10101100

struct Span
    ptr: u64
    len: u64
    pad 8
    align 16
end
assert Span.SIZE == 32

enum Mode
    RAW = 0
    ELF64_OBJ
end

region ram, address=0x80000000
scratch: reserve u8[4096], align=4096
end

contract sum_u64
    inputs    x0, x1
    outputs   x0
    clobbers  x1..x3, v0..v3, flags
    stack_max 0
    stack_net 0
end

region text, requires=asimd, align=16
sum_u64:
    frame save x29, x30, x19..x22, outargs 16, locals(tmp: u64, buf: u8[32]) align 16
        addr x9, msg
        movi w2, 0x3F800000
        vcall x0, 16 using x8
        do
            let ptr @ x0, n @ x1, acc @ x2, v @ x3
            acc = 0
            while n ~= 0
                v = mem64[ptr + 8]
                acc += v
                ptr += 8
                n -= 1
            end
            match acc
                when 0 goto .zero
                when 1, 2 then
                    acc <<= 1
                else
                    break
            end
            if acc <u 100 then
                x0 = acc
            elseif ~flags.z then
                continue
            end
        end
    .zero:
        adrp x4, got(ext_fn)
        ldr x4, [x4, got_lo12(ext_fn)]
        fadd v0.4s, v1.4s, v2.4s
        ret
    end

// x86-64 snippet
first_set: bsf ecx, eax
    mov eax, 1 // advise:ignore smaller-immediate
    lock xadd qword [rdi + rcx*8], rax
    rep movsb
    vfmadd213ps ymm0, ymm1, ymm2
    lea rax, [rel msg]
    ret

msg: cstr "Hello\tKyogre\x0a"
raw: byte 'K', '\0'
flt: f32 1.5, -inf, nan
padto 512
end
