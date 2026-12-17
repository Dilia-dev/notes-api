package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

func HandleClient(conn net.Conn) {
	defer conn.Close()
	log.Printf("client %s connect", conn.RemoteAddr())
	for {
		buf := make([]byte, 1024)
		n, err := conn.Read(buf)
		if err != nil {
			switch err {
			case io.EOF:
				log.Printf("client %s clic disconnect", conn.RemoteAddr())
			default:
				log.Println("disconnect to serv")
			}
			return
		}
		fmt.Printf("client %s masage: "+string(buf[:n]), conn.RemoteAddr())
		_, err = conn.Write([]byte("status Ok\ncodestatus: 200\n"))
		if err != nil {
			log.Println("err dont write responc")
			return
		}
	}
}

func main() {

	Listener, err := net.Listen("tcp", ":8082")
	fmt.Println("Starting server ...")
	if err != nil {
		log.Fatal("Fatal start server", err)
	}
	defer Listener.Close()
	fmt.Println("Good server starn on 8082 port...")
	for {
		conn, err := Listener.Accept()
		if err != nil {
			log.Println("err connetion ", err)
			continue
		}
		go HandleClient(conn)
	}
}
