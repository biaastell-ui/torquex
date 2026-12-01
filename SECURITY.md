# Security policy

Report privately through **[Security advisories → Report a vulnerability][advisory]** on this
repository. That opens a draft advisory only you and I can see, and it keeps the thread
attached to the fix.

[advisory]: https://github.com/biaastell-ui/torquex/security/advisories/new

If you would rather use email, `biaastell-ui@users.noreply.github.com` reaches me. Do not
open a public issue for anything exploitable.

## Scope

This repository is packaging plus a rebrand of ARTEX v0.3.30. In scope:

- the image: build context, entrypoint, shipped defaults, file permissions
- `docker-compose.yml`: published ports, volumes, secret handling
- the build script and its cleanliness checks
- anything in `src/` that differs from upstream

Out of scope here, and better reported [upstream][upstream]: scanner behaviour, agent
prompting, tool execution, the exploration engine.

[upstream]: https://github.com/RuoJi6/ARTEX/issues

## What to expect

- acknowledgement within 72 hours, or a note saying I am away
- an advisory published with the release that contains the fix, credited to you unless you
  ask otherwise
- if it is my mistake and cheap to fix, a patch release rather than a milestone

## Not a vulnerability

Everything below is documented behaviour, not a bug:

- the console has no TLS: put it behind a reverse proxy, the README has an example
- `down -v` deletes state
- the image is not signed; verify `SHA256SUMS` from the release instead
- ARTEX stores model keys unencrypted at rest in PostgreSQL, as upstream does

## Alongside upstream

If a flaw exists in both, report it upstream as well; I will take the fix from there rather
than diverge. Divergence is limited to packaging, so a fix that touches the engine should
land in ARTEX first.
