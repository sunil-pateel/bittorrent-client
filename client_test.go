package main

import (
	"errors"
	"net"
	"reflect"
	"testing"
	"time"
)

func checkErr(t *testing.T, err error) {
	if err != nil && err.Error() != "success" {
		t.Fatal(err)
	}
}

type mockPeriodicTrackerConn struct {
	t             *testing.T
	reqChan       chan trackerRequest
	initialTime   time.Time
	reqTimes      []time.Duration
	expectedTimes []time.Duration
}

func (t *mockPeriodicTrackerConn) sendRequest(req trackerRequest) error {
	if req.event == started {
		if len(t.reqTimes) > 0 {
			t.t.Log(t.reqTimes)
			t.t.Log("received 'started' event after first tracker request")
			t.t.FailNow()
		}
	}
	t.reqTimes = append(t.reqTimes, time.Since(t.initialTime).Round(time.Second))
	if len(t.reqTimes) == len(t.expectedTimes) {
		if reflect.DeepEqual(t.reqTimes, t.expectedTimes) {
			return errors.New("success")
		} else {
			t.t.Log("req times did not match:", t.reqTimes)
			t.t.FailNow()
		}
	}
	t.reqChan <- req
	return nil
}

func (t *mockPeriodicTrackerConn) recvResponse() (TrackerResponse, error) {
	<-t.reqChan
	return TrackerResponse{Interval: int64(len(t.reqTimes))}, nil
}

func createTestClient(t *testing.T, trackerConn trackerConn, peers map[PeerID]*peerConn, pieces *pieceCollection) client {
	listener, err := net.Listen("tcp", ":1234")
	checkErr(t, err)
	tracker, err := createTrackerFromConn(trackerConn)
	checkErr(t, err)
	return client{
		listener: listener,
		tracker:  tracker,
		peers:    peers,
		pieces:   pieces,
		errChan:  make(chan error),
	}
}

func TestPeriodicTrackerRequests(t *testing.T) {
	trackerConn := mockPeriodicTrackerConn{
		t:           t,
		reqChan:     make(chan trackerRequest, 1),
		initialTime: time.Now(),
		expectedTimes: []time.Duration{
			(0) * time.Second,
			(0 + 1) * time.Second,
			(0 + 1 + 2) * time.Second,
		},
	}
	client := createTestClient(t, &trackerConn, make(map[PeerID]*peerConn), &pieceCollection{})
	client.start()
}
