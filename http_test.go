package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

func TestMakeGETRequest(t *testing.T) {
	// Create a request with a specific method and path
	host := "localhost:8080"
	path := "/"
	params := map[string]string{"hikey": "hi this is a long param"}
	request := RequestGET(path, params, host)
	if request.header.requestURI != "/?hikey=hi%20this%20is%20a%20long%20param" {
		t.Fatalf("Expected request URI: %s, got: %s", "/?hikey=hi%20this%20is%20a%20long%20param", request.header.requestURI)
	}

	if request.header.method != HTTP_GET {
		t.Fatalf("Expected method: %s, got: %s", method_strings[HTTP_GET], method_strings[request.header.method])
	}

	observedPath, _, err := parseURL(request.header.requestURI)
	if err != nil {
		t.Fatalf("Failed to parse URL: %v", err)
	}

	if observedPath != path {
		t.Fatalf("Expected path: %s, got: %s", path, request.header.requestURI)
	}
}

// Unit test for the ParseTorrentFile function
func TestSerializeRequestRaw(t *testing.T) {
	host := "localhost:8080"
	path := "/"
	params := map[string]string{"hikey": "hi this is a long param", "hello": "this is another param"}
	request := RequestGET(path, params, host)

	serialized, err := SerializeRequest(request)
	if err != nil {
		t.Fatalf("Failed to serialize request: %v", err)
	}
	expected := []string{"GET", "/", "HTTP/1.1\r\n", "hikey=hi%20this%20is%20a%20long%20param", "hello=this%20is%20another%20param"}
	for _, v := range expected {
		if !strings.Contains(serialized, v) {
			t.Fatalf("Expected serialized request containing \"%s\", got: %s", v, serialized)
		}
	}
}

func TestParseGET(t *testing.T) {
	req, err := http.NewRequest("GET", "http://localhost:8080/?param1=hi&param2=hello", nil)
	if err != nil {
		t.Fatalf("Failed to make GET request: %v", err)
	}

	buf := bytes.NewBuffer(nil)
	err = req.Write(buf)

	reqParsed, err := ParseRequest(buf.String())
	if err != nil {
		t.Fatalf("Failed to parse request: %v", err)
	}

	if reqParsed.header.method != HTTP_GET {
		t.Fatalf("Expected method: %s, got: %s", method_strings[HTTP_GET], method_strings[reqParsed.header.method])
	}

	if reqParsed.header.requestURI != "/?param1=hi&param2=hello" {
		t.Fatalf("Expected request URI: %s, got: %s", "/?param1=hi&param2=hello", reqParsed.header.requestURI)
	}
}

func TestParsePOST(t *testing.T) {
	bodyBuf := bytes.NewBuffer([]byte("hi this is a body"))

	req, err := http.NewRequest("POST", "http://localhost:8080/?param1=hi&param2=hello", bodyBuf)
	if err != nil {
		t.Fatalf("Failed to make GET request: %v", err)
	}

	buf := bytes.NewBuffer(nil)
	err = req.Write(buf)

	reqParsed, err := ParseRequest(buf.String())
	if err != nil {
		t.Fatalf("Failed to parse request: %v", err)
	}

	if reqParsed.header.method != HTTP_POST {
		t.Fatalf("Expected method: %s, got: %s", method_strings[HTTP_POST], method_strings[reqParsed.header.method])
	}

	if reqParsed.header.requestURI != "/?param1=hi&param2=hello" {
		t.Fatalf("Expected request URI: %s, got: %s", "/?param1=hi&param2=hello", reqParsed.header.requestURI)
	}

	if string(reqParsed.body) != "hi this is a body" {
		t.Fatalf("Expected body: %s, got: %s", "hi this is a body", reqParsed.body)
	}
}

func TestParseResponse(t *testing.T) {
	respBuf := new(bytes.Buffer)

	resp := &http.Response{
		StatusCode: http.StatusOK,
		Status:     "feeling fine today",
		Body:       io.NopCloser(strings.NewReader("hi this is a body")),
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
	}

	err := resp.Write(respBuf)
	if err != nil {
		t.Fatalf("Failed to make GET request: %v", err)
	}

	respParsed, err := ParseResponse(respBuf.String())
	// print("---")
	// print(respParsed.body)
	// print("---")
	if err != nil {
		t.Fatalf("Failed to parse request: %v", err)
	}

	if respParsed.header.statusCode != http.StatusOK {
		t.Fatalf("Expected status code: %d, got: %d", http.StatusOK, respParsed.header.statusCode)
	}

	if respParsed.header.reasonPhrase != "feeling fine today" {
		t.Fatalf("Expected status code: %d, got: %d", http.StatusOK, respParsed.header.statusCode)
	}

	if string(respParsed.body) != "hi this is a body" {
		t.Fatalf("Expected body: %s, got: %s", "hi this is a body", respParsed.body)
	}

}

// // Unit test for the ParseTorrentFile function
//
//	func TestSendNirupamRequestRaw(t *testing.T) {
//		method := HTTP_GET
//		path := "~nirupam/index.html"
//		host := "www.cs.umd.edu:80"
//
//		request := MakeHttpRequestRaw(method, path, host, nil)
//
//		// init TCP for short send
//		conn, err := net.Dial("tcp", host)
//		if err != nil {
//			fmt.Println("Error connecting to server:", err)
//			return
//		}
//		defer conn.Close()
//
//		// serialize test message
//		res, err := SerializeRequest(request)
//		if err != nil {
//			t.Fatalf("Failed to serialize request: %v", err)
//		}
//
//		n := 0
//
//		// and send it
//		for n < len(res) {
//			tempn, err := conn.Write([]byte(res))
//			if err != nil {
//				t.Fatalf("Failed to send request: %v", err)
//			}
//			n += tempn
//		}
//		print("sent\n")
//
//		// then wait for response
//		buffer := make([]byte, 1024)
//		n, err = conn.Read([]byte(buffer))
//		if err != nil {
//			t.Fatalf("Failed to read response: %v", err)
//		}
//
//		if !strings.HasPrefix(string(buffer), "HTTP/1.1 302 OK\r\n") {
//			print(res)
//			print(string(buffer))
//			t.Fatalf("Expected response to start with 'HTTP/1.1 200 OK', got: %s", string(buffer))
//		}
//		print(string(buffer))
//	}
//
// Unit test for the ParseTorrentFile function

func TestSendGaiaRequest(t *testing.T) {
	path := "/kurose_ross/interactive/"
	host := "gaia.cs.umass.edu:80"

	request := RequestGET(path, map[string]string{"hi": "hivalue"}, host)
	print(request.header.requestHeaders["Host"])

	// init TCP for short send
	conn, err := net.Dial("tcp", host)
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}
	defer conn.Close()

	// serialize test message
	message, err := SerializeRequest(request)
	if err != nil {
		t.Fatalf("Failed to serialize request: %v", err)
	}

	n := 0

	// and send it
	for n < len(message) {
		tempn, err := conn.Write([]byte(message))
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		n += tempn
	}
	print("sent")

	// then wait for response
	buffer := make([]byte, 1024)
	n, err = conn.Read([]byte(buffer))
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	if !strings.HasPrefix(string(buffer), "HTTP/1.1 200 OK\r\n") {
		print("request was:\n" + string(message))
		print(string(buffer))
		t.Fatalf("Expected response to start with 'HTTP/1.1 200 OK', got: %s", string(buffer))
	} else {
		print("success (200)\n")

	}
}

//
// // Unit test for the ParseTorrentFile function
// func TestSend417RequestRaw(t *testing.T) {
// 	method := HTTP_GET
// 	path := "/class/spring2025/cmsc417/index.html"
// 	host := "cs.umd.edu:80"
//
// 	request := MakeHttpRequestRaw(method, path, host, nil)
//
// 	// init TCP for short send
// 	conn, err := net.Dial("tcp", host)
// 	if err != nil {
// 		fmt.Println("Error connecting to server:", err)
// 		return
// 	}
// 	defer conn.Close()
//
// 	// serialize test message
// 	message, err := SerializeRequest(request)
// 	if err != nil {
// 		t.Fatalf("Failed to serialize request: %v", err)
// 	}
//
// 	n := 0
//
// 	// and send it
// 	for n < len(message) {
// 		tempn, err := conn.Write([]byte(message))
// 		if err != nil {
// 			t.Fatalf("Failed to send request: %v", err)
// 		}
// 		n += tempn
// 	}
// 	print("sent")
//
// 	// then wait for response
// 	buffer := make([]byte, 1024)
// 	n, err = conn.Read([]byte(buffer))
// 	if err != nil {
// 		t.Fatalf("Failed to read response: %v", err)
// 	}
//
// 	if !strings.HasPrefix(string(buffer), "HTTP/1.1 200 OK\r\n") {
// 		print(string(buffer))
// 		t.Fatalf("Expected response to start with 'HTTP/1.1 200 OK', got: %s", string(buffer))
// 	}
// }
