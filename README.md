# Dartmouth BASIC on Linux

A **partial May 1964 reimplementation** that runs saved BASIC programs
and provides an interactive editor. Credit transcripts as “Dartmouth BASIC
(May 1964) reimplementation.”

## Download and run v0.1.0 on Linux amd64

Download the executable on a 64-bit x86 Linux system. These commands
verify its SHA-256 checksum before marking it executable.
[GitHub release](https://github.com/janbodnar/dartmouth-basic/releases/tag/v0.1.0)

```sh
curl -fLO https://github.com/janbodnar/dartmouth-basic/releases/download/v0.1.0/basic-v0.1.0-linux-amd64 &&
  printf '%s\n' '2ff44fa1de0c29cc324ecddf1a1ffe45b48a59c30cb0f4f1abaa498d28429c45  basic-v0.1.0-linux-amd64' | sha256sum -c - &&
  chmod +x basic-v0.1.0-linux-amd64
```

Create a small saved program and run it. It prints `HELLO, DARTMOUTH`.

```sh
printf '%s\n' '10 PRINT "HELLO, DARTMOUTH"' '20 END' > hello.bas
./basic-v0.1.0-linux-amd64 run hello.bas
```

## Build and run from source

Run these commands from the repository root on Linux with Go 1.22 or later.

```sh
go build -o ./basic ./cmd/basic
./basic run testdata/original/sum.bas
```

The summation example prints `15.`.

## Interactive editing

Run `./basic session`, or `./basic-v0.1.0-linux-amd64 session` with the
downloaded executable. Enter `HELLO` to begin.
[Session walkthrough](docs/evidence.md#batch-11-interactive-session)

## Documentation

- [25 runnable BASIC examples](docs/examples.md)
- [Edition coverage, release verification, and remaining gaps](docs/compatibility.md)
