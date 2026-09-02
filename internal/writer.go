package internal

import (
	"io"
	"log"
	"net"
)

type tee struct{ dir string }

func (t tee) Write(b []byte) (int, error) {
	log.Printf("%s %q\n", t.dir, b)
	return len(b), nil
}

func NewTee(conn net.Conn) (io.Writer, io.Reader) {
	r := io.TeeReader(conn, tee{"<--"})
	w := io.MultiWriter(conn, tee{"-->"})
	return w, r
}
