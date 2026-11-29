# Ulai demo: greet CLI

A tiny project for testing Ulai's flow end to end. It holds one spec (`specs/greet.md`). Ulai should build a Go `greet` program from it, check it, and deliver a branch plus an EvidencePack.

In this setup the judge that Ulai normally takes from OpenRouter (jev) is replaced by a local open decision model, Laya, through a small shim. The coding agents use Anthropic directly.

## Files

| File | Purpose |
|---|---|
| `specs/greet.md` | The spec Ulai builds from |
| `initconfig.yaml` | Input for `ulai init` (secrets by reference only) |
| `env.example` | Template for the credentials file |

## Findings from setting this up (verified by running it)

| Finding | Detail |
|---|---|
| Git remote must be `https://` | Plain `http://` fails at settle's last step: `internal/phase/hostconfig.go:105` writes pod git credentials only for `https://` remotes. SSH fails in the init container: the key is mounted root-owned with mode 0600 and the pod runs as user 1000 with no `fsGroup`. |
| Images are x86-only upstream | `images/ulai-phase-runner/Dockerfile` downloads x86-64 Node, nix, devbox and beads, so it does not build on Apple Silicon without arm64 changes. |
| Native crash on Apple M-series CPUs | `cryptography` 50.x (Rust extension) dies with SIGILL in the Docker VM. Versions 43 to 46 work. |
| Laya as jev | Response format is compatible. Ulai's pinned model name `typesafe/jev-1.13` is rejected (422), and long evidence is silently truncated, so a shim is needed. |

## Caveats
- A single converged run on this spec is not a convergence rate.
- Laya's probabilities on correct evidence were mostly under 0.77, so judge quality is unproven.
