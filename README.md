# Snapshot

A Go package that provides a retry mechanism with state management.

## Motivation

While working on a [reverse tcp proxy](https://github.com/xySaad/tcp-proxy) I needed a retry mechanism with exponential backoff; including state rollback, breakpoints and resetting.

## Installation

```bash
go get -u github.com/xySaad/snapshot
```

## Usage Examples

### Example: TCP Connection with Exponential Backoff

```go
package main

import (
	"log"
	"net"
	"snapshot"
	"time"
)

const (
	RETRY_LIMIT = 10
)

func TCPConnection(s *snapshot.Snapshot) {
	remoteServer, err := net.Dial("tcp", "0.0.0.0:1080")
	if err != nil {
		return
	}
	defer remoteServer.Close()
	s.Reset() // reset retries since connection succeeded

	// long-lived connection
	buffer := make([]byte, 4096)
	for {
		n, err := remoteServer.Read(buffer)
		if err != nil {
			log.Println("Connection lost:", err)
			return
		}
		log.Printf("Received %d bytes: %s", n, string(buffer[:n]))

		// Echo back the data
		_, err = remoteServer.Write(buffer[:n])
		if err != nil {
			log.Println("Write error:", err)
			return
		}
	}
}

func main() {
	var delay time.Duration = 1

	snapshot.Retry(RETRY_LIMIT, func(s *snapshot.Snapshot) {
		snapshot.Freeze(s, &delay) // restore inital value on each reset
		TCPConnection(s)

		// skip this code if a reset happened
		s.BreakPoint(func() {
			log.Println("Retrying after", time.Second*delay)
			<-time.Tick(time.Second * delay)
			delay *= 2
		})
	})
}
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
