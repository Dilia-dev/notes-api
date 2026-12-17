package main

import (
	"fmt"
	"io"
	"log"
	"net"
	
)

func main(){
	listener,err:= net.Listen("tcp", ":8085")
	if err!= nil{
		log.Fatal("fatal build server")
	}
	defer listener.Close()
	fmt.Println("good start server in 8085 port...")

	for{
		conn,err:= listener.Accept()
		if err!= nil{
			log.Println("disconnect")
			continue
		}
		
		go HandleClient(conn)
	}
}

func HandleClient(conn net.Conn){
	defer conn.Close()
	log.Printf("client %s connection...", conn.RemoteAddr())

	for{
		buf:= make([]byte, 1024)
		n,err:= conn.Read(buf)
		if err!= nil{
			switch err{
			case io.EOF:
				log.Printf("client %s clic disconnect", conn.RemoteAddr())
			default:
				log.Printf(" err connection : %v client: %s",conn.RemoteAddr(), err)
			}
			return
		}
		log.Printf("user:%s request received: %s ", conn.RemoteAddr(), string(buf[:n]))
		_,err= conn.Write([]byte("status OK! ...working...\n"))
		if err!= nil{
			fmt.Println("error write responce")
			log.Printf("error write responce: %v for client:%s",err , conn.RemoteAddr())
			return
		}

	}
}