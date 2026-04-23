package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	zmq4 "github.com/go-zeromq/zmq4"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(2)

	go peer1(&wg)
	go peer2(&wg)

	wg.Wait()
	fmt.Println("Main done")
}

func peer1(wg *sync.WaitGroup) {
	defer wg.Done()

	ctx := context.Background()
	socket := zmq4.NewPair(ctx)
	defer socket.Close()

	err := socket.Dial("tcp://localhost:5555")
	if err != nil {
		fmt.Println("Peer1 dial error:", err)
		return
	}
	fmt.Println("Peer1 connected to Peer2")

	go func() {
		for i := 0; i < 5; i++ {
			msg, err := socket.Recv()
			if err != nil {
				fmt.Println("Peer1 recv error:", err)
				return
			}
			fmt.Printf("Peer1 received: %s\n", msg.Frames[0])
		}
	}()

	for i := 0; i < 5; i++ {
		msg := fmt.Sprintf("Peer1 message %d", i)
		err := socket.Send(zmq4.NewMsgString(msg))
		if err != nil {
			fmt.Println("Peer1 send error:", err)
			return
		}
		fmt.Printf("Peer1 sent: %s\n", msg)
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println("Peer1 finished")
}

func peer2(wg *sync.WaitGroup) {
	defer wg.Done()

	ctx := context.Background()
	socket := zmq4.NewPair(ctx)
	defer socket.Close()

	err := socket.Listen("tcp://*:5555")
	if err != nil {
		fmt.Println("Peer2 listen error:", err)
		return
	}
	fmt.Println("Peer2 listening on port 5555")

	go func() {
		for i := 0; i < 5; i++ {
			msg, err := socket.Recv()
			if err != nil {
				fmt.Println("Peer2 recv error:", err)
				return
			}
			fmt.Printf("Peer2 received: %s\n", msg.Frames[0])
		}
	}()

	for i := 0; i < 5; i++ {
		msg := fmt.Sprintf("Peer2 message %d", i)
		err := socket.Send(zmq4.NewMsgString(msg))
		if err != nil {
			fmt.Println("Peer2 send error:", err)
			return
		}
		fmt.Printf("Peer2 sent: %s\n", msg)
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println("Peer2 finished")
}