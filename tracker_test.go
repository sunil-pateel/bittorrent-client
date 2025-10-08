package main

import (
	"fmt"
	"net"
	"testing"
)

// Mock bencoded content for testing
const bencodedContent = "d8:intervali1800e12:min intervali900e10:tracker id8:test123410:incompletei3e8:completei5e5:peersld2:ip9:127.0.0.14:porti6881e7:peer id20:-TEST-PEER-ID-123456ed2:ip9:127.0.0.14:porti6881e7:peer id20:-TEST-PEER-ID-123456eeee"

// TestRecvResponse tests the recvResponse function
func TestRecvResponse(t *testing.T) {
	// Start a TCP server to simulate the tracker
	listener, err := net.Listen("tcp", "127.0.0.1:0") // Use a random available port
	if err != nil {
		t.Fatalf("Failed to start TCP server: %v", err)
	}
	defer listener.Close()

	// Get the server's address
	serverAddr := listener.Addr().String()
	// __AUTO_GENERATED_PRINTF_START__
	fmt.Println("TestRecvResponse 1") // __AUTO_GENERATED_PRINTF_END__

	// Channel to signal when the server is ready
	serverReady := make(chan struct{})

	// Start the server in a goroutine
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			t.Errorf("Failed to accept connection: %v", err)
			return
		}
		defer conn.Close()

		// Send an HTTP response with bencoded content
		httpResponse := fmt.Sprintf(
			"HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s",
			len(bencodedContent), bencodedContent,
		)
		conn.Write([]byte(httpResponse))

		// Signal that the server is ready
		close(serverReady)
	}()

	// __AUTO_GENERATED_PRINTF_START__
	fmt.Println("TestRecvResponse 2") // __AUTO_GENERATED_PRINTF_END__

	// Connect to the server as a client
	clientConn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	defer clientConn.Close()

	// Wait for the server to be ready
	<-serverReady

	// Create a netTrackerConn instance
	trackerConn := &netTrackerConn{conn: clientConn}
	// __AUTO_GENERATED_PRINTF_START__
	fmt.Println("TestRecvResponse 3") // __AUTO_GENERATED_PRINTF_END__

	// Call recvResponse and check the result
	response, err := trackerConn.recvResponse()
	if err != nil {
		t.Fatalf("recvResponse failed: %v", err)
	}

	// Verify the parsed response
	var expectedInterval int64 = 1800
	var expectedMinInterval int64 = 900
	// __AUTO_GENERATED_PRINTF_START__
	fmt.Println("TestRecvResponse 4") // __AUTO_GENERATED_PRINTF_END__

	if response.Interval != expectedInterval {
		t.Errorf("Expected interval %d, got %d", expectedInterval, response.Interval)
	}

	if response.MinInterval != expectedMinInterval {
		t.Errorf("Expected min interval %d, got %d", expectedMinInterval, response.MinInterval)
	}

	// __AUTO_GENERATED_PRINTF_START__
	fmt.Println("TestRecvResponse 5") // __AUTO_GENERATED_PRINTF_END__
}
