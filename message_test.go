package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"
)

func TestMessageMethods(t *testing.T) {
	tests := []struct {
		name        string
		message     interface{}
		mockWrite   func([]byte) (int, error)
		mockRead    func([]byte) (int, error)
		expectedErr bool
		verify      func(t *testing.T, msg interface{})
	}{
		{
			name:    "HandshakeMessage Send success",
			message: &HandshakeMessage{},
			mockWrite: func(b []byte) (int, error) {
				return len(b), nil
			},
			expectedErr: false,
		},
		{
			name:    "HandshakeMessage Send failure",
			message: &HandshakeMessage{},
			mockWrite: func(b []byte) (int, error) {
				return 0, errors.New("mock write error")
			},
			expectedErr: true,
		},
		{
			name:    "HaveMessage Send success",
			message: &HaveMessage{pieceIndex: 42},
			mockWrite: func(b []byte) (int, error) {
				return len(b), nil
			},
			expectedErr: false,
		},
		{
			name:    "HaveMessage ReceiveData success",
			message: &HaveMessage{},
			mockRead: func(b []byte) (int, error) {
				print("hello (from inside the mock)\n")
				binary.BigEndian.PutUint32(b, 42)
				print("hello2 (from inside the mock)\n")
				return len(b), nil
			},
			expectedErr: false,
			verify: func(t *testing.T, msg interface{}) {
				haveMsg := msg.(*HaveMessage)
				if haveMsg.pieceIndex != 42 {
					t.Errorf("expected pieceIndex to be 42, got %d", haveMsg.pieceIndex)
				}
			},
		},
		{
			name:    "HaveMessage ReceiveData failure",
			message: &HaveMessage{},
			mockRead: func(b []byte) (int, error) {
				return 0, io.EOF
			},
			expectedErr: true,
		},
		{
			name:    "BitfieldMessage Send success",
			message: &BitfieldMessage{bitfield: []bool{true, false, true}},
			mockWrite: func(b []byte) (int, error) {
				return len(b), nil
			},
			expectedErr: false,
		},
		{
			name:    "BitfieldMessage Send failure",
			message: &BitfieldMessage{bitfield: []bool{true, false, true}},
			mockWrite: func(b []byte) (int, error) {
				return 0, errors.New("mock write error")
			},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockConn := &TestableMockConn{
				WriteFunc: tt.mockWrite,
				ReadFunc:  tt.mockRead,
			}

			var err error
			switch msg := tt.message.(type) {
			case *HandshakeMessage:
				err = msg.Send(mockConn)
			case *HaveMessage:
				if tt.mockRead != nil {
					print("hello\n")
					err = msg.ReceiveData(mockConn)
					print("hi\n")
				} else {
					err = msg.Send(mockConn)
				}
			case *BitfieldMessage:
				err = msg.Send(mockConn)
			default:
				t.Fatalf("unsupported message type")
			}

			if (err != nil) != tt.expectedErr {
				t.Errorf("expected error: %v, got: %v", tt.expectedErr, err != nil)
			}

			if tt.verify != nil {
				tt.verify(t, tt.message)
			}
		})
	}
}

func TestKeepAliveMessage_Send(t *testing.T) {
	tests := []struct {
		name        string
		writeFunc   func([]byte) (int, error)
		expectedErr bool
	}{
		{
			name: "successful write",
			writeFunc: func(b []byte) (int, error) {
				return len(b), nil
			},
			expectedErr: false,
		},
		{
			name: "write returns 0 bytes",
			writeFunc: func(b []byte) (int, error) {
				return 0, nil
			},
			expectedErr: false,
		},
		{
			name: "write returns an error",
			writeFunc: func(b []byte) (int, error) {
				return 0, fmt.Errorf("mock write error")
			},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockConn := &TestableMockConn{
				WriteFunc: tt.writeFunc,
			}

			message := &KeepAliveMessage{}
			err := message.Send(mockConn)

			if !tt.expectedErr && err != nil {
				t.Errorf("expected no error, got %v", err)
			} else if tt.expectedErr && err == nil {
				t.Errorf("expected error, got none")
			}
		})
	}
}

func TestMessages(t *testing.T) {
	listenChan := make(chan bool, 1)
	go SpinUpServer(listenChan)
	var isDone bool = <-listenChan
	fmt.Println(isDone)
	connection, _ := net.Dial("tcp", "127.0.0.1:9003")
	message := HaveMessage{1}
	message.Send(connection)

	message2 := HaveMessage{}
	ReceiveHeader(connection)
	message2.ReceiveData(connection)
	if fmt.Sprintf("%v", message2) != "{2}" {
		t.Fatalf("Expected {2} got %v\n", message2)
	}
}

func SpinUpServer(done chan bool) {
	listener, err := net.Listen("tcp", "127.0.0.1:9003")
	if err != nil {
		fmt.Println(err)
	}

	done <- true

	connection, err := listener.Accept()
	if err != nil {
		fmt.Println(err)
	}

	message := HaveMessage{}
	ReceiveHeader(connection)
	message.ReceiveData(connection)
	if fmt.Sprintf("%v", message) != "{1}" {
		fmt.Printf("Expected {2} got %v\n", message)
	}

	message2 := HaveMessage{2}
	message2.Send(connection)

}
