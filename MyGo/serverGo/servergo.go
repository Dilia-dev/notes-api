package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	fmt.Println("Сервер запускается...")
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("неудалось создать сервер", err)
		return
	}
	defer listener.Close()
	fmt.Println("Сервер успешно запускаетился на порту :8080")
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("ошибка приёма соединения", err)
			continue
		}
		go HandleClient(conn)
	}
}

func HandleClient(conn net.Conn) {
	defer conn.Close()
	fmt.Println("новый клиент:", conn.RemoteAddr())
	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				log.Println("клиент прирвар соединение", conn.RemoteAddr())
				return
			}

		}
		fmt.Printf("получино от %s: %s", conn.RemoteAddr(), buf[:n])
		_, err = conn.Write([]byte("Эхо :" + string(buf[:n])))
		if err != nil {
			log.Println("неудалось записать ответ", err)
		}
	}
}
