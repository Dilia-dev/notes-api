package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("error server not started")
	}
	fmt.Println("Server started on port :8080")
	log.Println("server started in :8080 port")

	chanSignal := make(chan os.Signal, 1)
	signal.Notify(chanSignal, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-chanSignal
		listener.Close()
	}()

	var wg sync.WaitGroup
	var maxConections int = 10
	semofor := make(chan struct{}, maxConections)

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}
			log.Println("error accept conn")
		}
		semofor <- struct{}{}
		wg.Add(1)
		go func(conn net.Conn) {
			defer func() {
				<-semofor
				wg.Done()
			}()
			HandleClient(conn)
		}(conn)
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("all gorutins complited the work")
	case <-time.After(20 * time.Second):
		log.Println("stop the work - timeout ")
	}
}

func HandleClient(conn net.Conn) {
	defer conn.Close()
	log.Printf("client %s connect", conn.RemoteAddr())
	buf := make([]byte, 1024)

	for {
		conn.SetReadDeadline(time.Now().Add(20 * time.Second))
		n, err := conn.Read(buf)
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				log.Printf("client:%s timeuot err:%v", conn.RemoteAddr(), err)
				return
			}
			if errors.Is(err, io.EOF) {
				log.Printf("client:%s clic diconnect err:%v", conn.RemoteAddr(), err)
				return
			}
			log.Printf("client:%s - conecction err: %v", conn.RemoteAddr(), err)
			return
		}
		fmt.Printf("client:%s measege:%s", conn.RemoteAddr(), string(buf[:n]))
		_, err = conn.Write([]byte("status Ok\ncodestatus: 200\n"))
		if err != nil {
			log.Printf("errors dont write responce for client:%s", conn.RemoteAddr())
			return
		}

	}
}
