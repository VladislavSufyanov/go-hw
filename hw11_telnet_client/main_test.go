package main

import (
	"context"
	"io"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type TelnetClientMock struct {
	connectReturn error
	closeReturn   error
	sendReturn    error
	receiveReturn error
}

func (c *TelnetClientMock) Connect() error {
	time.Sleep(time.Millisecond * 100)
	return c.connectReturn
}

func (c *TelnetClientMock) Close() error {
	time.Sleep(time.Millisecond * 100)
	return c.closeReturn
}

func (c *TelnetClientMock) Send() error {
	time.Sleep(time.Millisecond * 100)
	return c.sendReturn
}

func (c *TelnetClientMock) Receive() error {
	time.Sleep(time.Millisecond * 100)
	return c.receiveReturn
}

func NewTelnetClientMock(connectReturn, closeReturn, sendReturn, receiveReturn error) *TelnetClientMock {
	return &TelnetClientMock{
		connectReturn: connectReturn,
		closeReturn:   closeReturn,
		sendReturn:    sendReturn,
		receiveReturn: receiveReturn,
	}
}

func TestSend(t *testing.T) {
	t.Run("test send errors", func(t *testing.T) {
		sendErrors := []error{io.EOF, os.ErrClosed, net.ErrClosed}
		for _, e := range sendErrors {
			ctx, cancel := context.WithCancel(context.Background())
			mockClient := NewTelnetClientMock(nil, nil, e, nil)
			doneCh := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer close(doneCh)
				send(ctx, mockClient)
			}()
			select {
			case <-doneCh:
			case <-time.Tick(time.Second):
				cancel()
				require.Fail(t, "send not complete execution")
			}
			cancel()
			wg.Wait()
		}
	})

	t.Run("test send context done", func(t *testing.T) {
		mockClient := NewTelnetClientMock(nil, nil, nil, nil)
		ctx, cancel := context.WithCancel(context.Background())
		doneCh := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer close(doneCh)
			send(ctx, mockClient)
		}()
		cancel()
		select {
		case <-doneCh:
		case <-time.Tick(time.Second):
			require.Fail(t, "send not complete execution")
		}
		wg.Wait()
	})
}

func TestReceive(t *testing.T) {
	t.Run("test receive errors", func(t *testing.T) {
		receiveErrors := []error{io.EOF, net.ErrClosed}
		for _, e := range receiveErrors {
			ctx, cancel := context.WithCancel(context.Background())
			mockClient := NewTelnetClientMock(nil, nil, nil, e)
			doneCh := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer close(doneCh)
				receive(ctx, mockClient)
			}()
			select {
			case <-doneCh:
			case <-time.Tick(time.Second):
				cancel()
				require.Fail(t, "receive not complete execution")
			}
			cancel()
			wg.Wait()
		}
	})

	t.Run("test receive context done", func(t *testing.T) {
		mockClient := NewTelnetClientMock(nil, nil, nil, nil)
		ctx, cancel := context.WithCancel(context.Background())
		doneCh := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer close(doneCh)
			receive(ctx, mockClient)
		}()
		cancel()
		select {
		case <-doneCh:
		case <-time.Tick(time.Second):
			require.Fail(t, "receive not complete execution")
		}
		wg.Wait()
	})
}
