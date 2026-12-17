package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

func main() {

	listener, err := net.Listen("tcp", ":8083")
	if err != nil {
		log.Fatal("server not build", err)
	}
	defer listener.Close()
	fmt.Println("server starts on 8083 port...")
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(" err conn , disconnect ")
			continue
		}
		go HandleClient(conn)
	}
}

func HandleClient(conn net.Conn) {
	defer conn.Close()
	log.Printf("client %s connect...", conn.RemoteAddr())

	for {
		buf := make([]byte, 1024)
		n, err := conn.Read(buf)
		if err != nil {
			switch err {
			case io.EOF:
				log.Printf("slient %s clic dusconnect", conn.RemoteAddr())
			default:
				log.Printf("err connect client:%s", conn.RemoteAddr())
			}
			return
		}
		fmt.Printf("client %s mesage: %s", conn.RemoteAddr(), string(buf[:n]))
		_, err = conn.Write([]byte("status reqvest: 200\n"))
		if err != nil {
			log.Println("err dont write responc")
			return
		}
	}
}
