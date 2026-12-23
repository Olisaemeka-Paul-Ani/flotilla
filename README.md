<p align="center">
  <img src="docs/flotilla-banner.png" alt="Flotilla: five ships sailing in formation" width="600">
</p>

# flotilla

A replicated key-value store in Go, built on the Raft consensus algorithm and tested with a deterministic fault-injection simulator.

## Overview

flotilla keeps a key-value store consistent across a cluster of servers, even when servers crash and the network drops, delays, duplicates, reorders or partitions messages. It follows the [Raft paper](https://raft.github.io/raft.pdf) and is written from scratch in Go, with no consensus library.

The test simulator is built around one idea: every run is driven by a single seed. A failure found on a given seed can be replayed exactly, step for step.

## Goals

- Implement Raft from the paper: leader election, log replication, safety, persistence, and client interaction
- Check correctness with invariant checkers and a linearizability checker, not only example tests
- Replay any failing run exactly from its seed
- Write clean, idiomatic Go

## Design

- **Deterministic core.** Raft logic never reads a clock or starts a goroutine. It reacts to inputs (a message arrives, a tick fires) and returns outputs (messages to send, state to persist, entries to apply). That is what lets a simulator drive it with a virtual clock and a seeded random source.
- **Simulated environment.** A simulated network delays, drops, duplicates, reorders and partitions messages. Servers can crash and restart with their persisted state.
- **Invariant checking.** The Raft safety properties (Election Safety, Log Matching, Leader Completeness, State Machine Safety) are checked after every simulator step.
- **Linearizability.** Client operation histories recorded during a run are checked for linearizability.
- **Configurable cluster size.** Five servers by default, three also tested. Majority is always `N/2 + 1`.

## Scope

Covers the core of the paper (§5) and client interaction (§8). Cluster membership changes (§6) and log compaction (§7) are not included.

## Layout

```
raft/    consensus node: election, replication, persistence
kv/      key-value state machine and client sessions
sim/     virtual clock, seeded randomness, simulated network, fault injection
check/   invariant and linearizability checkers
cmd/
  simrun/  run simulations and replay a run by seed
```

## Reference

Diego Ongaro and John Ousterhout, [In Search of an Understandable Consensus Algorithm (Extended Version)](https://raft.github.io/raft.pdf).

## Author

Olisaemeka Paul Ani · [olisa.dev](https://olisa.dev)