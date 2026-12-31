# larp-more-better (`v0.7.0-hotfix2`) — Native DXIL & `cache-v06` Suite (Go)

**larp-more-better** (`v0.7.0-hotfix2`, LMB) delivers a **Go** diagnostics and packfile utility for the `larp-more-better` Direct3D 12 branch — managing native **DXIL** shader translation, ray-traced reflection / GI denoiser presets, **OptiScaler** FSR/XeSS profiles, and parallel **`cache-v06`** shader caches.

<img width="1040" height="295" alt="image" src="https://github.com/user-attachments/assets/ea024024-d48a-4ac7-b11e-ad4d55e51eb4" />

<img width="640" height="359" alt="image" src="https://github.com/user-attachments/assets/ff2b4068-c5bc-41b3-8600-2a7b040f999b" />
<img width="797" height="385" alt="image" src="https://github.com/user-attachments/assets/b4e45c25-f6d6-4aee-b8a7-527486b9cf1b" />

## Native DXIL Translation & RT/GI Stability

- **Parallel `cache-v06` Packfiles**: Splits compiled DXIL pipeline archives into bounded worker shards so cold starts finish rapidly without disk contention.
- **RT/GI Reflection Denoiser**: Provides deterministic ray-tracing temporal accumulation limits and OptiScaler upscaling presets (`FSR`, `XeSS`, `DLSS`).
- **Clean Hotfix2 Telemetry**: Audits shader-cache version stamps (`cache-v06`) to avoid stale pipeline mismatches after updating builds.

<img width="1920" height="1080" alt="image" src="https://github.com/user-attachments/assets/bbb5a16e-567b-402a-bb8a-12316adc7670" />

## Go LMB Diagnostics CLI

```bash
go build -o lmb-diag.exe ./cmd/lmb-diag
./lmb-diag.exe -vram 16 -upscaler fsr -rtgi high
```

<img width="1200" height="675" alt="image" src="https://github.com/user-attachments/assets/66b4158b-6538-4983-b5b0-859b73a1648a" />
