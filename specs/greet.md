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

## Settled
- Restated: a Go CLI, greet, built from cmd/greet, that prints "Hello, <name>" for one name and a usage message on stderr with exit 2 when no name is given
- Language: Go
- Artifact: command-line program named greet, entrypoint cmd/greet, standard cmd/ layout
- Persistence: none
- Upstreams: none
- Interface: greet <name>
- Out of scope: multiple names, flags, localisation, colour output, reading the name from standard input or an environment variable
- Unit greet: FR-001, EC-001, NFR-001
- FR-001 (from "FR-001: greet-by-name", from "it is run with a single argument, the name", from "followed by a newline on stdout"): greet run with a single name argument prints exactly Hello, <name> followed by a newline on stdout and exits with status 0
- AC-001 (FR-001, from "followed by a newline on stdout"): greet Ada prints exactly "Hello, Ada\n" on stdout and exits with status 0
- EC-001 (from "EC-001: missing-name", from "and exits with status 2"): greet run with no arguments prints usage: greet <name> on stderr and exits with status 2
- AC-002 (EC-001, from "and exits with status 2"): greet with no arguments prints "usage: greet <name>" on stderr and exits with status 2
- NFR-001 (from "No network, no database, no upstream services."): the program uses no network, no database and no upstream services
- AC-003 (NFR-001, from "No network, no database, no upstream services."): greet Ada run with no network access and no database or other service available prints "Hello, Ada" and a newline on stdout and exits with status 0
