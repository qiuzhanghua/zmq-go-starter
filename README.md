# ZeroMQ Go Starter

Full-duplex ZeroMQ communication example using pure Go implementation.

## Requirements

- Go 1.21+
- `github.com/go-zeromq/zmq4` v0.5.0

## Quick Start

```bash
go run main.go
```

## Architecture

- **PAIR socket**: Provides 1-to-1 full-duplex communication
- **Peer1**: Dials and connects to `tcp://localhost:5555`
- **Peer2**: Listens on `tcp://*:5555`

## How It Works

1. Peer2 starts listening on port 5555
2. Peer1 dials and connects to Peer2
3. Both peers exchange 5 messages each simultaneously
4. Communication continues until both peers finish

## Output Example

```
Peer2 listening on port 5555
Peer1 connected to Peer2
Peer1 sent: Peer1 message 0
Peer2 received: Peer1 message 0
Peer2 sent: Peer2 message 0
Peer1 received: Peer2 message 0
...
Peer1 finished
Peer2 finished
Main done
```
