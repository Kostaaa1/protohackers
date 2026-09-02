package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
)

type msgType int

const (
	MsgInsert msgType = iota
	MsgQuery
)

type InsertMessage struct {
	Timestamp int32
	Price     int32
}

type session struct {
	messages []InsertMessage
}

func (s *session) insert(timestamp, price int32) {
	msg := InsertMessage{Timestamp: timestamp, Price: price}
	s.messages = append(s.messages, msg)
}

// todo: optimize
func (s *session) query(min, max int32) uint32 {
	if min > max {
		return 0
	}

	var sum, occurred int64

	for i := 0; i < len(s.messages); i++ {
		msg := s.messages[i]
		if msg.Timestamp >= min && msg.Timestamp <= max {
			occurred++
			sum += int64(msg.Price)
		}
	}

	if occurred == 0 {
		return 0
	}

	return uint32(sum / occurred)
}

func handleConn(conn net.Conn) error {
	defer conn.Close()

	addr := conn.RemoteAddr()
	fmt.Println("new connection:", addr)

	s := session{
		messages: make([]InsertMessage, 0),
	}

	for {
		var buf [9]byte
		if _, err := io.ReadFull(conn, buf[:]); err != nil {
			return err
		}

		i := int32(binary.BigEndian.Uint32(buf[1:5]))
		i2 := int32(binary.BigEndian.Uint32(buf[5:9]))

		switch buf[0] {
		case 'Q':
			mean := s.query(i, i2)
			var buf [4]byte
			binary.BigEndian.PutUint32(buf[:], mean)
			if _, err := conn.Write(buf[:]); err != nil {
				return err
			}
		case 'I':
			s.insert(i, i2)
		}
	}
}

func server() error {
	addr, err := net.ResolveTCPAddr("tcp", "localhost:60023")
	if err != nil {
		return err
	}

	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return err
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("failed to accept conn:", conn)
			continue
		}
		go func() {
			if err := handleConn(conn); err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				fmt.Println("handle conn error:", err)
			}
		}()
	}
}

func main() {
	if err := server(); err != nil {
		log.Fatal(err)
	}
}
