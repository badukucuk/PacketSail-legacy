# AI Agent Guide for PacketSail-legacy

PacketSail-legacy is a local HTTP CONNECT and SOCKS5 proxy written in Go. Agents can review the source, fix bugs, build and test the application, and perform defensive security reviews. The macOS version can manage system HTTPS proxy settings when running in HTTP proxy mode. The Windows tray implementation described in this guide was reviewed in a local checkout. The Windows steps apply to checkouts that include `build-windows.ps1`.

## Working environment

- Check the Git status and repository instructions first. The working tree may contain uncommitted changes, including Windows support.
- Keep listeners bound to `127.0.0.1`. Use the existing test servers and mock DNS responses to keep network tests independent of external destinations and system proxy settings.
- On macOS, use `--http-proxy --no-auto-proxy` for a manual HTTP proxy smoke test that leaves the system proxy settings intact. Verify proxy activation and restoration in a dedicated macOS test environment.
- On Windows, run `build-windows.ps1` in PowerShell 7.7. Verify that the application starts without a console, a left-click on the tray icon opens the **Exit** menu, and exiting closes the local listener.

## Verification

Run these checks from the repository root. Use an installed copy of `govulncheck` and an up-to-date Go vulnerability database.

```text
go version
go test -count=1 ./...
go vet ./...
govulncheck ./...
```

When reviewing a release artifact, use `go version -m <file>` to verify its compiler version and `govulncheck -mode binary <file>` to scan that exact file. Run runtime checks on the target operating system. Compare scanner findings with the conditions in the official advisory and the project's call paths. Record the platform, Go version, checks performed, and any behavior that still needs verification.

## Known security findings

The December 10, 2026 review identified the following open findings. Check them against the current source when evaluating a change.

- **Local proxy access.** HTTP CONNECT and SOCKS5 accept unauthenticated connections. Review the destination address rules for both literal IP addresses and DNS results in `internal/httpproxy/server.go` and `internal/socks5/server.go`.
- **Resource limits.** Check concurrent connection limits, tunnel idle timeouts, and the total time allowed for outbound connection attempts.
- **macOS proxy restoration.** `internal/macosproxy/configure_darwin.go` restores settings in two commands. Check whether a previously disabled proxy can remain enabled if the second command fails.
- **Go version and distribution.** The CI configuration selected Go 1.27.3 at the time of review. `govulncheck` flagged `GO-2026-6859` in the macOS binary built with that toolchain. The source review found no calls to the APIs required to trigger the issue. The scan found no match in the Windows binary built with Go 1.27.5. Also review log size limits, commit SHA pinning for release actions, and artifact signing. [Go vulnerability advisory](https://pkg.go.dev/vuln/GO-2026-6859)

The Windows tests and `go vet` passed during the review. The rebuilt Windows x64 binary matched the SHA-256 hash of the previously delivered file. macOS verification covered cross-compilation of the test binaries. These results apply to the source and artifacts reviewed.
