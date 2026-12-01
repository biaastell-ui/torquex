---
name: Bug report
about: Something in the distribution is broken
labels: bug
---

**What happened**

<!-- one paragraph, no logs yet -->

**What you expected**

**Reproduce**

```sh
# exact commands, starting from a clean checkout
```

**Environment**

- install: Docker compose / release binary / source build
- TORQUEX version (`/api/version`, or the tag):
- host: OS, arch, Docker version if relevant

**Logs**

```
docker compose logs --tail=80 artex
```

If the console never started, include the `open stores` line: a database that is not ready
is the usual cause.
