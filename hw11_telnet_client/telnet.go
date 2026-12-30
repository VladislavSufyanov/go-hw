package main

import (
	"bufio"
	"io"
	"net"
	"sync/atomic"
	"time"
)

type TelnetClient interface {
	Connect() error
	io.Closer
	Send() error
	Receive() error
}

func NewTelnetClient(address string, timeout time.Duration, in io.ReadCloser, out io.Writer) TelnetClient {
	return &TCPClient{address: address, timeout: timeout, in: in, out: out}
}

type TCPClient struct {
	address  string
	timeout  time.Duration
	in       io.ReadCloser
	out      io.Writer
	sender   *bufio.ReadWriter
	receiver *bufio.ReadWriter
	conn     net.Conn
	closed   atomic.Bool
}

func (c *TCPClient) Connect() error {
	conn, err := net.DialTimeout("tcp", c.address, c.timeout)
	if err != nil {
		return err
	}
	c.closed.Store(false)
	c.conn = conn
	c.sender = bufio.NewReadWriter(bufio.NewReader(c.in), bufio.NewWriter(c.conn))
	c.receiver = bufio.NewReadWriter(bufio.NewReader(c.conn), bufio.NewWriter(c.out))
	return nil
}

func (c *TCPClient) Close() error {
	if !c.closed.Load() {
		if err := c.in.Close(); err != nil {
			return err
		}
		if err := c.conn.Close(); err != nil {
			return err
		}
		c.closed.Store(true)
	}
	return nil
}

func (c *TCPClient) Send() error {
	return readAndWrite(c.sender)
}

func (c *TCPClient) Receive() error {
	return readAndWrite(c.receiver)
}

func readAndWrite(rw *bufio.ReadWriter) error {
	message, err := rw.ReadString('\n')
	if err != nil {
		return err
	}
	_, err = rw.WriteString(message)
	if err != nil {
		return err
	}
	err = rw.Flush()
	if err != nil {
		return err
	}
	return nil
}
