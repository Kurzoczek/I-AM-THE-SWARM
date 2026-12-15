# Opt-in scale regression tests (10 and 100 logical nodes)

From the repository root in Windows PowerShell:

```powershell
.\scripts\test\SWARM-SCALE-10-100-v3.ps1 -Core (Join-Path (Get-Location) 'core')
```

The runner creates temporary tests in `core` and removes its own files after the run. The two complete Go sources in `swarm-scale-sources` are reference copies of the embedded tests (not automatically run by the ordinary Go suite).

10 logical nodes: 1 coordinator and 9 race-instrumented helper processes. 100 logical nodes: 1 race-instrumented coordinator and 99 non-race helper processes by default; `-Nodes 100 -FullRace100` explicitly opts into full worker instrumentation. The 768 MiB host-memory guard remains active. A memory-blocked result is not a pass.

The scheduler tests use simulated device reports; the transport tests use actual local TCP/TLS and SHA-256 challenge responses. They do not prove physical multi-device inference, coordinator failover, or long-duration stability. The Windows 100-node v3 run verified 395/395 responses; the fully race-instrumented worker run was blocked by host memory. No Prometheus required.
