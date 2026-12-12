# WIN9X.md — provenance of the Win9x patch

## The pin

| | |
|---|---|
| upstream | `https://github.com/tailscale/wireguard-go` (mirror; canonical is <https://git.zx2c4.com/wireguard-go>) |
| base | the tree imported by commit `555a20c` |
| live branch | **`pin-v1.106.4`** |
| hand-written delta | **5 files, 1–2 lines each** |

**Unresolved:** the import commit is described as "re-based on v1.106.4 pin
(wireguard-go `5d2f71d36889`)", but `ts98/go.mod` requires
`v0.0.0-20261205212735-fa9c992be7d8`. Those are different commits and I have not
verified which the tree matches — the upstream objects were not present locally.
**Resolve this the first time upstream is fetched**, and correct this file.

## The delta

Almost all of the line count is **generated** code. The real hand-written patch is
five files:

| file | change |
|---|---|
| `ipc/uapi_fake.go` | the actual fix — the `ipc` package's `init()` panicked on Win9x over the NT-only SDDL conversion API |
| `conn/controlfns_unix.go` | 1 line |
| `rwcancel/rwcancel.go` | 1 line |
| `rwcancel/rwcancel_stub.go` | 1 line |
| `.gitignore`, `tests/netns.sh`, `tsasm/arm/regen/regen.sh` | incidental |

Plus `tsasm/amd64/chacha20poly1305/_asm/` (2,756 lines) — **generated** assembly
output, not hand-written. Do not count it as our work.

## Rebasing

No remotes are configured. To move the base:

```
git remote add upstream https://github.com/tailscale/wireguard-go
git config remote.upstream.pushurl no-push://invalid
git fetch upstream
```

then re-apply the five-file patch onto the new tree. Because the patch is that
small, re-application is cheaper than a rebase here — unlike `ts-98`, where the
eight modified upstream files make `git rebase --onto` the right tool.