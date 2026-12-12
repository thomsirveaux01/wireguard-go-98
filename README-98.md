# wg-98 — private Win9x fork of `tailscale/wireguard-go`

Fork of [tailscale/wireguard-go](https://github.com/tailscale/wireguard-go)
(itself a mirror; the canonical source is
<https://git.zx2c4.com/wireguard-go>), carrying only the patch that lets
WireGuard initialise on Windows 98.

**Not affiliated with Tailscale Inc. or the WireGuard project.** "Tailscale" is a
registered trademark of Tailscale Inc. and WireGuard is a registered trademark of
Jason A. Donenfeld; both names are used here only to identify the upstream
projects.

## Licence

Upstream is **MIT**. `LICENSE` is unmodified. Our patch is a derivative work and
stays MIT. Do not relicense this tree.

`ts98/go.mod` consumes it with `replace github.com/tailscale/wireguard-go =>
../wireguard-go`, so **this repo must sit beside `ts98`.**

See `WIN9X.md` for provenance and the exact delta.