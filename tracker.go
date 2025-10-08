package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"regexp"
	"strconv"
	"time"
)

// these first few utils are placeholders - will use http (TODO)

type clientEvent int

const (
	noEvent clientEvent = iota
	started
	stopped
	completed
)

type trackerRequest struct {
	infoHash   [20]byte
	peerID     PeerID
	port       int
	uploaded   int
	downloaded int
	left       int
	noPeerID   bool
	event      clientEvent
	trackerID  string
}

type netTrackerConn struct {
	conn net.Conn
	url  string
}

func (t *netTrackerConn) sendRequest(req trackerRequest) error {
	params := map[string]string{
		"info_hash":  string(req.infoHash[:]),
		"peer_id":    string(req.peerID),
		"port":       fmt.Sprintf("%d", req.port),
		"uploaded":   fmt.Sprintf("%d", req.uploaded),
		"downloaded": fmt.Sprintf("%d", req.downloaded),
		"left":       fmt.Sprintf("%d", req.left),
		// optional:
		// "ip":         fmt.Sprintf("%d", req.),
		// "numwant":    fmt.Sprintf("%d", req.numwant),
	}

	switch req.event {
	case started:
		params["event"] = "started"
	case stopped:
		params["event"] = "stopped"
	case completed:
		params["event"] = "completed"
	}

	request, err := SerializeRequest(RequestGET("/announce", params, t.url))
	if err != nil {
		return err
	}

	t.conn.Write([]byte(request))
	return nil
}

func (t *netTrackerConn) recvResponse() (TrackerResponse, error) {
	var buffer bytes.Buffer
	// read header (until first (and with HTTP/1.1 not extended, only) \r\n\r\n)
	tempBuffer := make([]byte, 1)

	print("Reading a http response\n")
	for {
		n, err := t.conn.Read([]byte(tempBuffer))
		if err != nil {
			if err == io.EOF {
				break
			}
			return TrackerResponse{}, fmt.Errorf("failed to read response: %v", err)
		}

		if n == 1 {
			buffer.Write(tempBuffer[:n])
		} else {
			return TrackerResponse{}, fmt.Errorf("error")
		}

		if bytes.Contains([]byte("\r\n\r\n"), buffer.Bytes()) {
			break
		}
	}

	if buffer.Len() == 0 {
		return TrackerResponse{}, fmt.Errorf("Empty buffer")
	}

	// read length of body from header
	pattern := regexp.MustCompile("Content-Length: (\\d+)")
	match := pattern.FindSubmatch(buffer.Bytes())

	expectedBodyLength, err := strconv.Atoi(string(match[1]))
	if err != nil {
		return TrackerResponse{}, fmt.Errorf("failed to parse content length: %v", err)
	}

	// read body up to expected length
	tempBuffer = make([]byte, expectedBodyLength)
	io.ReadFull(t.conn, tempBuffer)
	buffer.Write(tempBuffer)

	print(buffer.String())

	response, err := ParseResponse(buffer.String())

	if err != nil {
		return TrackerResponse{}, fmt.Errorf("failed to parse tracker response: %v", err)
	}

	result := TrackerResponse{}
	err = ParseTrackerResponse(response.body, &result)

	if err != nil {
		return TrackerResponse{}, fmt.Errorf("failed to parse tracker response: %v", err)
	}

	return result, nil
}

// implementation starts here

type trackerConn interface {
	sendRequest(req trackerRequest) error
	recvResponse() (TrackerResponse, error)
}

type tracker struct {
	conn     trackerConn
	id       string
	reqTimer *time.Timer
	resChan  chan TrackerResponse
}

func createTrackerFromConn(conn trackerConn) (tracker, error) {
	// create timer w/o any specified initial time
	// (this isn't used until the first tracker response is received,
	// since we send the first one manually w/ the "started" event)
	reqTimer := time.NewTimer(math.MaxInt64)
	reqTimer.Stop()
	return tracker{
		conn:     conn,
		reqTimer: reqTimer,
		resChan:  make(chan TrackerResponse),
	}, nil
}

func createTrackerFromURL(url string) (tracker, error) {

	// Remove the "http://" prefix and "announce" suffix from the URL
	re := regexp.MustCompile(`^http://`)
	url = re.ReplaceAllString(url, "")
	re = regexp.MustCompile(`/announce$`)
	url = re.ReplaceAllString(url, "")

	conn, err := net.Dial("tcp", url)
	if err != nil {
		fmt.Println("error connecting to tracker:", url)
		return tracker{}, err
	}
	return createTrackerFromConn(&netTrackerConn{conn, url})
}

func recvTrackerResponses(conn trackerConn, resChan chan TrackerResponse) error {
	res, err := conn.recvResponse()
	if err != nil && errors.Is(err, fmt.Errorf("Empty buffer")) {
		fmt.Println("error receiving tracker response:", err)
		return err
	}
	resChan <- res
	return nil
}
