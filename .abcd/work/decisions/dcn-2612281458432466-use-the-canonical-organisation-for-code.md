---
id: dcn-2612281458432466
slug: use-the-canonical-organisation-for-code
date: 2026-12-28
door: two-way
risk: low
reverse: "Pin a tested release and rerun the installer fixtures for each supported platform."
files: ["go.mod", "install.sh", ".github/tests/installer.sh"]
---
2026-12-28 — Use the canonical organisation for code and releases. Check the chosen executable and keep the release pin separate from source-only commands. Platform-specific helper setup can fail independently of the CLI.
