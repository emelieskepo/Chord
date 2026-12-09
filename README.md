# Chord – distributed file storage in Go

An implementation of the [Chord](http://www.cs.berkeley.edu/~istoica/papers/2003/chord-ton.pdf)
protocol with a simple distributed storage layer for text files (Lab 3).
Lookups are iterative, nodes communicate over TCP using Go's `net/rpc`, and
node and key identifiers are 160-bit SHA-1 values (`math/big`).

## Build

```sh
go build -o chord .
```

## Usage

Start a new ring:

```sh
./chord -a 127.0.0.1 -p 4170 --ts 1000 --tff 300 --tcp 1000 -r 4
```

Join an existing ring:

```sh
./chord -a 127.0.0.1 -p 4171 --ja 127.0.0.1 --jp 4170 --ts 1000 --tff 300 --tcp 1000 -r 4
```

| Flag    | Description                                                              | Default |
|---------|--------------------------------------------------------------------------|---------|
| `-a`    | IP address to bind to and advertise (required)                           | –       |
| `-p`    | Port to listen on (required, 1–65535)                                    | –       |
| `--ja`  | IP address of a node in the ring to join (must be given with `--jp`)     | –       |
| `--jp`  | Port of a node in the ring to join (must be given with `--ja`)           | –       |
| `--ts`  | Milliseconds between `stabilize` calls (1–60000)                         | 1000    |
| `--tff` | Milliseconds between `fix fingers` calls (1–60000)                       | 1000    |
| `--tcp` | Milliseconds between `check predecessor` calls (1–60000)                 | 1000    |
| `-r`    | Number of successors in the successor list (1–32)                        | 4       |
| `-i`    | Node ID (decimal), overrides SHA-1 of `"<ip>:<port>"`                    | –       |

If neither `--ja` nor `--jp` is given, a new ring is created.

## Commands

Commands are read from stdin:

| Command                | Description                                                                                          |
|------------------------|------------------------------------------------------------------------------------------------------|
| `StoreFile <path>`     | Reads a local file and uploads it to the node that owns the hash of its filename.                    |
| `Lookup <filename>`    | Finds the owner of the filename's hash and prints its ID, address and the file contents.             |
| `PrintState`           | Prints own node info, stored files, successor list, finger table (duplicates skipped) and predecessor. |

Example:

```
> StoreFile ./Hello.txt
File Hello.txt stored at node 127.0.0.1:4171
> Lookup Hello.txt
```

## Project structure

| File             | Contents                                                                                   |
|------------------|--------------------------------------------------------------------------------------------|
| `main.go`        | Entry point: parses flags, creates/joins the ring, starts background tasks and command loop |
| `config.go`      | `Config` struct, flag parsing and validation                                               |
| `node.go`        | `Node`/`NodeRef`, `create`, `join`, successor list updates, periodic task runner           |
| `lookup.go`      | Iterative `findSuccessor`, `FindSuccessorStep` and `closestPrecedingNode`                  |
| `stabilize.go`   | `stabilize` and successor-list handling                                                    |
| `predecessor.go` | `Notify`, `GetPredecessor` and `checkPredecessor`                                          |
| `fingertable.go` | Finger table initialization and `fixFingers`                                               |
| `ring.go`        | Ring arithmetic: `m`, `hashString`, `jump`, `between`                                      |
| `storage.go`     | RPC handlers for storing and fetching files on a node                                      |
| `rpc.go`         | RPC request/reply types, `call` helper, RPC server                                         |
| `command.go`     | Command loop and the `StoreFile` / `Lookup` commands                                       |
| `state.go`       | `PrintState` output                                                                        |

## How it works

- **Identifiers:** `ID = SHA-1("<ip>:<port>")` unless overridden with `-i`.
  Filenames are hashed the same way, and a file is stored on the successor of its hash.
- **Lookup:** each node answers `FindSuccessorStep` using only local knowledge,
  either returning the successor or the closest preceding finger. The caller
  repeats this for at most 32 steps.
- **Join:** the new node asks the given node to find its successor and copies
  that node's successor list. Predecessor and fingers are filled in by the periodic tasks.
- **Maintenance:** three goroutines run periodically.
  - `stabilize` verifies the successor, notifies it and refreshes the successor
    list. If the first successor is down, the next one in the list is used.
  - `fixFingers` refreshes one finger per call, in round-robin order.
  - `checkPredecessor` clears the predecessor if it stops responding.
- **Concurrency:** all node state is protected by a `sync.RWMutex`. Network
  calls are made without holding the lock.

## Limitations

- Files are not replicated. If the owner of a file dies, the file is lost.
- A new TCP connection is opened for every RPC.
