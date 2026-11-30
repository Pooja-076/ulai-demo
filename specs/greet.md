# Feature: Greet CLI

## User Scenario

As someone checking that the forge works end to end, I want the smallest
possible command-line program built from a spec, so that a red or green
result says something about the forge and nothing about the problem.

This spec is **greenfield**: the repository has no application code. Ulai
builds the whole program from this spec and the derived assertions.

## Target shape

- A **Go** command-line program, standard `cmd/` layout.
- Entrypoint: `cmd/greet`.
- No network, no database, no upstream services.

## Functional Requirements

FR-001: greet-by-name
  Given: the program is built
  When:  it is run with a single argument, the name "Ada"
  Then:  it prints exactly "Hello, Ada" followed by a newline on stdout
         and exits with status 0

## Edge Cases

EC-001: missing-name
  Run with no arguments -> prints "usage: greet <name>" on stderr
  and exits with status 2

## Out of scope

- Multiple names, flags, localisation, colour output.
- Reading the name from standard input or an environment variable.
