package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"modernc.org/libc/time"
)

const (
	upstreamAddr = "chat.protohackers.com:16963"
	tonyAddr     = "7YWHMfk9JZe0LM0g1ZauHuiSxhI"
)

var (
	ErrAddrInvalidPrefix = errors.New("address must start with '7'")
	ErrAddrTooShort      = errors.New("address must be at least 26 characters")
	ErrAddrTooLong       = errors.New("address must be at most 35 characters")
	ErrAddrNotFound      = errors.New("address not found")
)

func validateAddr(addr []byte) error {
	if addr[0] != '7' {
		return ErrAddrInvalidPrefix
	}
	if len(addr) < 26 {
		return ErrAddrTooShort
	}
	if len(addr) > 35 {
		return ErrAddrTooLong
	}
	return nil
}

func addrIndex(b []byte) (int, int, error) {
	spaceByte := []byte(" ")

	id := bytes.LastIndex(b, spaceByte)
	if id == -1 {
		return -1, -1, errors.New("no spaces in line")
	}

	s, e := id+1, len(b)

	if err := validateAddr(b[s:e]); err != nil {
		id := bytes.Index(b, spaceByte)
		s, e = 0, id
		if err := validateAddr(b[s:e]); err != nil {
			return 0, 0, ErrAddrNotFound
		}
	}

	return s, e, nil
}

func replaceAddr(b []byte) ([]byte, error) {
	s, e, err := addrIndex(b)
	if err != nil {
		return nil, err
	}
	return bytes.Replace(b, b[s:e], []byte(tonyAddr), 1), nil
}

type ProxyServer struct {
	Addr string
}

func newProxyServer(addr string) *ProxyServer {
	return &ProxyServer{
		Addr: addr,
	}
}

func (s *ProxyServer) Shutdown(ctx context.Context) error {
	return nil
}

func (s *ProxyServer) handleClientConn(downstream net.Conn) error {
	defer downstream.Close()

	upstream, err := net.Dial("tcp", upstreamAddr)
	if err != nil {
		return err
	}
	defer upstream.Close()

	go func() {
		upstreamScan := bufio.NewScanner(upstream)
		for upstreamScan.Scan() {
			b := upstreamScan.Bytes()
			b = append(b, '\n')
			if _, err := downstream.Write(b); err != nil {
			}
		}
	}()

	scanner := bufio.NewScanner(downstream)
	for scanner.Scan() {
		b := scanner.Bytes()

		msg, err := replaceAddr(b)
		if err != nil {
			fmt.Println("error when trying to replace the address:", err)
			msg = b
		}

		msg = append(msg, '\n')
		if _, err := upstream.Write(msg); err != nil {
			fmt.Println("failed to write message to upstream server:", err)
		}
	}

	return scanner.Err()
}

func (s *ProxyServer) Start(ctx context.Context) error {
	addr, err := net.ResolveTCPAddr("tcp", s.Addr)
	if err != nil {
		return err
	}

	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			conn, err := l.Accept()
			if err != nil {
				return err
			}
			go s.handleClientConn(conn)
		}
	}
}

func main() {
	port := flag.Uint64("port", 8080, "")
	flag.Parse()

	addr := fmt.Sprintf("localhost:%d", *port)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	srv := newProxyServer(addr)

	go func() {
		log.Println("proxy server running on port:")
		if err := srv.Start(ctx); err != nil {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to close during shutdown: %v", err)
	}

	log.Println("Graceful shutdown completed successfully.")
}
