# Welvet book examples

One `main.go` per runnable chapter (118 chapters total).

Apple GPU: chapters 82–88; run `./run_apple.sh` on Apple silicon macOS with both native libraries installed. See `82-apple-metal/README.md` for setup and `apple_stress_test/README.md` for benchmarks.

NVIDIA GPU: chapters 89–95; run `./run_nvidia.sh` on Linux/Windows amd64 with `libwelvet_cuda` + NVIDIA runtime. Mount works on both OSes; JSON/mixed routing is Linux amd64. Soft-SKIP without a GPU.

AMD GPU: chapters 96–102; run `./run_amd.sh` on Linux/Windows amd64 with `libwelvet_rocm` + HIP runtime (sibling github.com/openfluke/welvet.rocm). Mount works on both OSes; JSON/mixed routing is Linux amd64. Soft-SKIP without a GPU; compute untested until ROCm-capable HSA.

Vulkan GPU: chapters 103–109; run `./run_vulkan.sh` on Linux amd64 with `libwelvet_vulkan` + Vulkan loader/runtime (sibling github.com/openfluke/welvet.vulkan). Soft-SKIP without a GPU. No silent host fallback labeled as Vulkan.

Apple MLX (v1.7): chapters 110–113; run `./run_mlx.sh` on Apple silicon macOS with `libwelvet_mlx` installed (sibling github.com/openfluke/welvet.mlx). Forward-only `nativemlx` / `BackendMLX` / `SyncToMLX`; validate with w2a `go_v_mlx`. No TrainMSE on MLX.

Python C-ABI (v1.7.3 / PyPI 1.1.2): chapters 114–117; run `./run_python.sh` or `pip install welvet==1.1.2 && python3 main.py`. Soft-SKIP when an accelerator lib is present but no device.

OpenCL (v1.8.x): chapters 118–119; front **Install** page for all OS × backends. Run `./run_opencl.sh` (or `go run -tags welvet_opencl .`) with `libwelvet_opencl` on Linux amd64, Windows amd64/ARM64, or Android. Env scripts: sibling example/install (`activate opencl`). GPU-only — no CPU fallback. Validate with w2a `go_v_opencl`.

TypeScript / WASM (npm @openfluke/welvet 1.1.1): chapters 120–122; run `./run_typescript.sh` or `npm install @openfluke/welvet@1.1.1 && npx tsx main.ts`. Browser: `initBrowser('/assets/main.wasm')`. Source: sibling w2a/typescript.

```bash
cd welvet/examples/01-welvet
source ../env.sh   # shared GOCACHE — required for webgpu/CGO examples
go run .
```

Regenerate HTML + capture all outputs:

```bash
cd openfluke.github.io && python3 _gen_welvet_book.py --run
```
