package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func send(ctx context.Context, client TelnetClient) {
	for {
		err := client.Send()
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, os.ErrClosed) || errors.Is(err, net.ErrClosed) {
				return
			}
			fmt.Fprintf(os.Stderr, "send error: %v\n", err)
		}
		if ctx.Err() != nil {
			return
		}
	}
}

func receive(ctx context.Context, client TelnetClient) {
	for {
		err := client.Receive()
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
				return
			}
			fmt.Fprintf(os.Stderr, "receive error: %v\n", err)
		}
		if ctx.Err() != nil {
			return
		}
	}
}

func main() {
	var timeout time.Duration
	flag.DurationVar(&timeout, "timeout", time.Second*10, "connection timeout")
	flag.Parse()
	args := flag.Args()
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "not enough arguments\n")
		os.Exit(1)
	}
	ctxSignal, _ := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	ctxMain, mainCancel := context.WithCancel(ctxSignal)
	client := NewTelnetClient(net.JoinHostPort(args[0], args[1]), timeout, os.Stdin, os.Stdout)
	if err := client.Connect(); err != nil {
		mainCancel()
		fmt.Fprintf(os.Stderr, "connection error: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := client.Close(); err != nil {
			mainCancel()
			fmt.Fprintf(os.Stderr, "connection close error: %v\n", err)
			os.Exit(1)
		}
	}()
	var wg sync.WaitGroup
	sendDone := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(sendDone)
		send(ctxMain, client)
	}()
	receiveDone := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(receiveDone)
		receive(ctxMain, client)
	}()
	select {
	case <-ctxSignal.Done():
	case <-sendDone:
	case <-receiveDone:
	}
	err := client.Close()
	if err != nil {
		mainCancel()
		fmt.Fprintf(os.Stderr, "connection close error: %v\n", err)
		os.Exit(1) //nolint:gocritic
	}
	mainCancel()
	wg.Wait()
}
