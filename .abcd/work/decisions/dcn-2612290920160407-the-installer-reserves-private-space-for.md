---
id: dcn-2612290920160407
slug: the-installer-reserves-private-space-for
date: 2026-12-29
door: two-way
risk: low
reverse: "Keep directory ownership and verification checks. If automatic helper discovery changes, keep the binary-only installation and explicit search path instructions."
files: ["install.sh", ".github/tests/installer.sh"]
---
2026-12-29 — The installer reserves private space for downloads and for staging on the destination filesystem. Only these directories belong to the cleanup handler. It reuses available media and speech tools individually and checks the printed search path from another directory.
