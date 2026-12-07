# Vendored libredfish

Upstream: https://github.com/NVIDIA/libredfish (dsx-ai-factory/libredfish)
Base: tag v0.47.5 (the version pinned by NICo release/v2.1), library sources only
(`Cargo.toml`, `LICENSE`, `README.md`, `src/`); upstream `tests/` is not included.

The commits that follow this one on the branch are upstream Supermicro fixes,
cherry-picked onto v0.47.5 (`git cherry-pick -x`); each keeps its upstream author,
message and `cherry picked from commit` line.

Remove this directory and restore the git dependency in the workspace
`Cargo.toml` once the deployment moves to a NICo release whose libredfish
already contains these fixes (libredfish v0.47.25 or later).
