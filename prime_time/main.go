package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"protohackers/internal"
)

var (
	ErrNotString = errors.New("provided `number` must not be string")
	ErrNotFloat  = errors.New("provided `number` must not be float")
	ErrNotNumber = errors.New("provided `number` must be number")
)

type response struct {
	Method string `json:"method"`
	Prime  bool   `json:"prime"`
}

type request struct {
	Method *string          `json:"method"`
	Number *json.RawMessage `json:"number"`
}

func writeMalformedResponse(w io.Writer) {
	b := []byte("malformed response")
	b = append(b, '\n')
	w.Write(b)
}

func (r request) validate() error {
	if r.Method == nil {
		return errors.New("method must be provided")
	}
	if r.Number == nil {
		return errors.New("number must be provided")
	}
	if *r.Method != "isPrime" {
		return errors.New("methud must be 'isPrime'")
	}

	if len(*r.Number) == 0 {
		return errors.New("number message length must not be 0")
	}

	num := *r.Number

	switch {
	case num[0] == '"':
		return ErrNotString
	case bytes.Contains(num, []byte(".")):
		return ErrNotFloat
	}

	isnum := num[0] == '-' || (num[0] >= '0' && num[0] <= '9')
	if !isnum {
		return ErrNotNumber
	}

	return nil
}

func isPrime(n json.RawMessage) bool {
	b, ok := new(big.Int).SetString(string(n), 10)
	return ok && b.ProbablyPrime(20)
}

func respond(w io.Writer, prime bool) error {
	r := response{Method: "isPrime", Prime: prime}
	return json.NewEncoder(w).Encode(r)
}

func handleConn(conn net.Conn) error {
	defer conn.Close()

	fmt.Println("new connection:", conn.RemoteAddr())

	w, r := internal.NewTee(conn)
	s := bufio.NewScanner(r)

	for s.Scan() {
		var req request
		if err := json.Unmarshal(s.Bytes(), &req); err != nil {
			writeMalformedResponse(w)
			continue
		}

		if err := req.validate(); err != nil {
			if errors.Is(err, ErrNotFloat) {
				return respond(w, false)
			}
			writeMalformedResponse(w)
			continue
		}

		if err := respond(w, isPrime(*req.Number)); err != nil {
			return err
		}
	}

	return s.Err()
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
				fmt.Println("handle conn error:", conn)
			}
		}()
	}
}

func main() {
	if err := server(); err != nil {
		log.Fatal(err)
	}
}
