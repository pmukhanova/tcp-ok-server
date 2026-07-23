package main

import (
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		_, err = conn.Write([]byte("OK\n"))
		if err != nil {
			log.Println(err)
		}

		conn.Close()
	}
}
