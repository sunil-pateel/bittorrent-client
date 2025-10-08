// MockConn is a mock implementation of net.Conn for testing purposes.
package main

import (
	"net"
	"time"
)

type TestableMockConn struct {
	sendChan    chan byte
	receiveChan chan byte

	WriteFunc  func([]byte) (int, error)
	ReadFunc   func([]byte) (int, error)
	ReadBuffer []byte // Buffer to simulate data for Read
}

func NewTestableMockConn() *TestableMockConn {
	return &TestableMockConn{
		sendChan:    make(chan byte, 1024), // Buffered channel for non-blocking writes
		receiveChan: make(chan byte, 1024), // Buffered channel for non-blocking reads
	}
}

func (m *TestableMockConn) Write(b []byte) (int, error) {
	if m.WriteFunc != nil {
		return m.WriteFunc(b)
	}

	// Simulate non-blocking write to sendChan
	for _, byteVal := range b {
		select {
		case m.sendChan <- byteVal:
		default:
			// Channel is full, simulate partial write
			return len(b) - len(b), nil
		}
	}
	return len(b), nil
}

func (m *TestableMockConn) Read(b []byte) (int, error) {
	if m.ReadFunc != nil {
		return m.ReadFunc(b)
	}

	// Simulate non-blocking read from receiveChan
	n := 0
	for i := 0; i < len(b); i++ {
		select {
		case byteVal := <-m.receiveChan:
			b[i] = byteVal
			n++
		default:
			// No more data available in the channel
			return n, nil
		}
	}
	return n, nil
}

func (m *TestableMockConn) Close() error {
	return nil
}

func (m *TestableMockConn) LocalAddr() net.Addr {
	return nil
}

func (m *TestableMockConn) RemoteAddr() net.Addr {
	return nil
}

func (m *TestableMockConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *TestableMockConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *TestableMockConn) SetWriteDeadline(t time.Time) error {
	return nil
}
