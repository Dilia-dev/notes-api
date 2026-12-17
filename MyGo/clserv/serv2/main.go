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
	listener, err := net.Listen("tcp", ":8081")
	if err != nil {
		log.Fatal("server not started")
	}
	fmt.Println("server started on port 8081... ")
	log.Println("server start on port 8081...")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		listener.Close()
	}()

	var wg sync.WaitGroup
	var maxConecctin int = 2
	semofor := make(chan struct{}, maxConecctin) // семофор для контроля максимума подключений

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}
			log.Println("accept err")
			continue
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
		log.Println("all goroutine completed the work")
	case <-time.After(20 * time.Second):
		log.Println("stop timrout work goroutine")
	}
}

func HandleClient(conn net.Conn) {
	defer conn.Close()
	log.Printf("client %s connection", conn.RemoteAddr())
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
		fmt.Printf("client %s message: %s\n", conn.RemoteAddr(), string(buf[:n]))
		_, err = conn.Write([]byte("status Ok\ncodestatus: 200\n"))
		if err != nil {
			log.Println("err dont write responc")
			return
		}
	}
}
