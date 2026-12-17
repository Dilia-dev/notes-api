package main

import (
	"fmt"
	"io"
	"log"
	"net"
	
)

func HandlerClient(conn net.Conn) {
	defer conn.Close()
	fmt.Println("новый клиент", conn.RemoteAddr())
	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				log.Println("клиент прирвал соединение ", conn.RemoteAddr())
				return
			}
			log.Println("ошибка соединения:", err)
			return
		}
		fmt.Printf("полученно от клиента %s : сообщение : %s", conn.RemoteAddr(), buf[:n])
		_, err = conn.Write([]byte("Спасибо , сервер удачно получил ваше сообщение: - " + string(buf[:n])))
		if err != nil {
			log.Printf("не удалось записать ответ для клиента %s, по причине %v", conn.RemoteAddr(), err)
			return
		}
	}
}

func main() {
	listiner, err := net.Listen("tcp", ":8081")
	fmt.Println("запускаем сервер...")
	if err != nil {
		log.Fatal("не удалось создать сервер", err)
		return
	}
	defer listiner.Close()
	fmt.Println("сервер запущен на порту :8081")
	for {
		conn, err := listiner.Accept()
		if err != nil {
			log.Println("ошибка приёма соединения", err)
			continue
		}
		go HandlerClient(conn)
	}
}
