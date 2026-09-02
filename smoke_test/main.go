package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"protohackers/internal"
)

func handleConn(conn net.Conn) {
	defer conn.Close()

	w, r := internal.NewTee(conn)
	buf := make([]byte, 0)

	for {
		temp := make([]byte, 1024)

		n, err := r.Read(temp)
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

	log.Println("echoing data back:", string(buf))

	_, err := w.Write(buf)
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	addr, err := net.ResolveTCPAddr("tcp", "localhost:60023")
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
