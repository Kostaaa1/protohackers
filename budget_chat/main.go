package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"protohackers/internal"
	"regexp"
	"sync"
)

var (
	welcomeMsg = "Welcome to budgetchat! What shall I call you?"
)

type Client struct {
	Name string
	w    io.Writer
}

func (c *Client) sendMessage(msg string) error {
	_, err := fmt.Fprintf(c.w, "%s\n", msg)
	return err
}

type BudgetChat struct {
	mu      sync.Mutex
	Clients map[net.Conn]*Client
}

var nameRegex = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

func validateName(name []byte) error {
	if len(name) == 0 {
		return errors.New("name must contain at least 1 character")
	}
	if !nameRegex.Match(name) {
		return errors.New("name must contain only alphanumeric characters")
	}
	return nil
}

func (c *BudgetChat) announce(newclient *Client) error {
	msg := "* The room contains: "

	i := 0
	for _, client := range c.Clients {
		i++
		msg += client.Name
		if i != len(c.Clients) {
			msg += ", "
		}
		joinmsg := fmt.Sprintf("* %s has entered the room", newclient.Name)
		if err := client.sendMessage(joinmsg); err != nil {
			return err
		}
	}

	return newclient.sendMessage(msg)
}

func (c *BudgetChat) welcome(conn net.Conn, scanner *bufio.Scanner, w io.Writer) (*Client, error) {
	client := &Client{w: w}
	if err := client.sendMessage(welcomeMsg); err != nil {
		return nil, err
	}

	if ok := scanner.Scan(); !ok {
		return nil, nil
	}
	name := scanner.Bytes()
	if err := validateName(name); err != nil {
		return nil, err
	}
	client.Name = string(name)

	// announce presence
	if err := c.announce(client); err != nil {
		return nil, err
	}

	c.Clients[conn] = client

	return client, nil
}

func (c *BudgetChat) disconnect(conn net.Conn) {
	clients := c.Clients
	got, ok := clients[conn]
	if !ok {
		return
	}

	for _, notifier := range clients {
		msg := fmt.Sprintf("* %s has left the room", got.Name)
		if err := notifier.sendMessage(msg); err != nil {
			fmt.Println("failed to notify client about leaving", err)
		}
	}

	delete(c.Clients, conn)
}

func (c *BudgetChat) handleMsg(notifier *Client, text string) error {
	for _, client := range c.Clients {
		if notifier == client {
			continue
		}

		msg := fmt.Sprintf("[%s] %s", notifier.Name, text)

		if err := client.sendMessage(msg); err != nil {
			fmt.Println("failed to send message", err)
			return err
		}
	}

	return nil
}

func (c *BudgetChat) handleConn(conn net.Conn) error {
	defer conn.Close()
	defer c.disconnect(conn)

	w, r := internal.NewTee(conn)
	scanner := bufio.NewScanner(r)

	// prompt welcome message, await for name
	newclient, err := c.welcome(conn, scanner, w)
	if err != nil {
		return err
	}

	// read loop for its messages
	for scanner.Scan() {
		if err := c.handleMsg(newclient, scanner.Text()); err != nil {
			return err
		}
	}

	return nil
}

func main() {
	addr, err := net.ResolveTCPAddr("tcp", "localhost:60023")
	if err != nil {
		log.Fatal(err)
	}

	b := BudgetChat{
		Clients: make(map[net.Conn]*Client),
	}

	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go b.handleConn(conn)
	}
}
