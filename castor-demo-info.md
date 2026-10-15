# Castor Demo Branch

`castor-support-demo` adds Castor TKey support to `tkey-ssh-agent`
while leaving Bellatrix behavior, derived keys, and the existing
release binary unchanged. This is reference info for this branch
only; see `README.md` for everything else.

## What this branch changes

- Two device-app binaries are embedded. `GetApp()` selects between
  them by USB product ID at connect time: Bellatrix/Acrab product IDs
  get `signer.bin-v1.0.2`, byte-identical to the `v1.0.2` tagged
  release of `tkey-device-signer` — no rebuild, so existing SSH keys
  don't change. Castor/EngSample product IDs get
  `signer.bin-TK1-Q-beta-1_dev0`.
- The Castor binary is built from `tkey-device-signer`'s own
  `castor-support-demo` branch: migrated to tkey-libs `TK1-Q-beta-1`,
  adds the standardized reset command (`CMD_RESET`), and the LED is
  off while idle, on only while booting, loading, or signing.
- `connect()` now does automatic reset-and-reclaim: if a different
  app is already loaded and it implements `CMD_RESET`, the agent
  resets and reloads the signer automatically instead of requiring a
  manual unplug/replug. Falls back to the existing "please remove and
  plug in again" notice if the running app doesn't support it.
- New `-r`/`--reset` flag: hands the TKey back to its default boot
  path (e.g. `tkey-fido2`) instead of reclaiming it for the signer.
  Errors if the TKey is already in firmware mode with nothing loaded
  to ask.
- No build-flag or per-OS changes versus `README.md`'s normal build
  steps — same `make`/`go build` everywhere. Rebuilding the Castor
  binary itself requires `tkey-device-signer`'s `castor-support-demo`
  branch as a sibling checkout; see that repo's own top-of-README
  notice.

## Running a demo instance alongside an already-installed agent

Nothing is "installed" here — just run the binary with its own socket
and point `SSH_AUTH_SOCK` at it. An existing installation doesn't need
to change.

### Linux

```bash
./tkey-ssh-agent -a ~/.tkey-ssh-agent-castor-demo.sock &
export SSH_AUTH_SOCK=~/.tkey-ssh-agent-castor-demo.sock
```

To persist across logins, point a systemd user unit (or the existing
`system/tkey-ssh-agent.service.tmpl`) at this binary with a distinct
`--agent-path`, without touching whatever unit already runs the
installed agent.

### macOS

Same socket-plus-env approach for per-shell testing. If installed via
Homebrew it runs as a LaunchAgent (`brew services list`,
`~/Library/LaunchAgents/homebrew.mxcl.tkey-ssh-agent.plist`). To swap
it out persistently instead: `brew services stop tkey-ssh-agent` (also
removes its plist symlink, so it won't reload at login), then load
your own `~/Library/LaunchAgents/<label>.plist` pointing at this
binary with its own socket. `brew services start tkey-ssh-agent`
reverses it.

### Windows

`-a` takes a pipe name, not a path; it's prefixed with `\\.\pipe\`
automatically:

```powershell
.\tkey-ssh-agent.exe -a tkey-ssh-agent-castor-demo
$env:SSH_AUTH_SOCK = '\\.\pipe\tkey-ssh-agent-castor-demo'
```

## USS

`--uss` (and optionally `--pinentry <path>`) works the same way on
every platform. Default pinentry program when `--pinentry` is
omitted: a built-in prompt on macOS, the system `pinentry` on Linux,
Gpg4win's pinentry on Windows (`winget install GnuPG.Gpg4win`).

## Testing

- `--show-pubkey` writes the key to stdout only (loading/SHA512 noise
  goes to stderr) — redirect it to a file and add it to the target
  account's `authorized_keys` before testing pubkey auth.
- Castor path: real Castor hardware, or qemu's `tk1-castor` machine.
- Bellatrix path: real Bellatrix hardware, or qemu's `tk1` machine —
  regression-check only, since that code path is unchanged here.

## Rollback

Kill the demo instance (and remove its socket file if
`tkey-ssh-agent` refuses to start a new one with "Is an agent already
running?"), unset or re-point `SSH_AUTH_SOCK`, and restart whatever
agent was running before.
