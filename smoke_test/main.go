package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
)

func handleConn(conn net.Conn) {
	fmt.Println("received conn", conn.RemoteAddr())
	buf := make([]byte, 0)

	for {
		temp := make([]byte, 1024)

		n, err := conn.Read(temp)
		if err != nil {
			if errors.Is(err, io.EOF) {
				log.Println("received io.EOF, finished reading")
				break
			}
			log.Fatal(err)
		}

		log.Println("appending buffer to buf:", n)
		buf = append(buf, temp[:n]...)
	}

	log.Println("echoing data back")
	log.Println(string(buf))

	_, err := conn.Write(buf)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("closing the connection")
	if err := conn.Close(); err != nil {
		log.Fatal(err)
	}
}

func main() {
	addr, err := net.ResolveTCPAddr("tcp", "0.0.0.0:60023")
	if err != nil {
		log.Fatal(err)
	}

	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("listening on addr:", addr)

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go handleConn(conn)
	}
}
