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
		log.Fatal("failed to create the server.")
	}
	fmt.Println("the server is running on port 8080... ")
	log.Println("status: Ok , server start on port 8080...")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		listener.Close()
	}()

	var wg sync.WaitGroup
	var maxConnections int = 3
	sem := make(chan struct{}, maxConnections)

AcceptLoop:
	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break AcceptLoop
			}
			log.Println("accept err")
			continue

		}
		sem <- struct{}{}
		wg.Add(1)
		go func(conn net.Conn) {
			defer func() {
				<-sem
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
		log.Println("all clients finish standart")
	case <-time.After(20 * time.Second):
		log.Println("Deadline timeout")
		return
	}
}

func HandleClient(conn net.Conn) {
	defer conn.Close()
	log.Printf("client %s connect", conn.RemoteAddr())
	buf := make([]byte, 1024)
	for {
		conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		n, err := conn.Read(buf)
		if err != nil {
			if errors.Is(err, io.EOF) {
				log.Printf("client %s clic disconnect", conn.RemoteAddr())
				return
			}
			if errors.Is(err, os.ErrDeadlineExceeded){
				log.Printf("client:%s timeout read", conn.RemoteAddr())
				return
			}
			log.Printf("disconnect to serv: %v", err)
			return
		}
		fmt.Printf("client %s message: %s\n", conn.RemoteAddr(), string(buf[:n]))
		_, err = conn.Write([]byte("status Ok\ncodestatus: 200\n"))
		if err != nil {
			log.Println("err dont write responc")
			return
		}
	}
}
