package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/jackpal/bencode-go"
)

// Unit test for library
func TestParseEmptyTorrent(t *testing.T) {
	// Empty dictionary
	emptyTorrent := []byte("de")

	// Simulate a file with a buffer
	buf := bytes.NewBuffer(emptyTorrent)

	var parsed map[string]interface{}
	err := bencode.Unmarshal(buf, &parsed)
	if err != nil {
		t.Fatalf("Failed to parse empty torrent: %v", err)
	}

	if len(parsed) != 0 {
		t.Fatalf("Expected empty map, got: %v", parsed)
	}
}

// Unit test for not empty torrent
func TestParseNotEmptyTorrent(t *testing.T) {
	// Dictionary with one key-value pair
	notEmptyTorrent := []byte("d1:ad1:bi42eee")

	// Simulate a file with a buffer
	buf := bytes.NewBuffer(notEmptyTorrent)

	var parsed map[string]interface{}
	err := bencode.Unmarshal(buf, &parsed)
	if err != nil {
		t.Fatalf("Failed to parse not empty torrent: %v", err)
	}

	if len(parsed) != 1 {
		t.Fatalf("Expected map with one key, got: %v", parsed)
	}
}

// Unit test for parsing torrent file
func TestParseTorrentFile(t *testing.T) {

	// Open flatland.torrent file
	file, err := os.Open("flatland-http.torrent")
	if err != nil {
		t.Fatalf("Failed to open torrent: %v", err)
	}
	defer file.Close()

	// Parse the torrent file
	var torrentMap TorrentFile
	_, err = ParseTorrentFile("flatland-http.torrent", &torrentMap)
	if err != nil {
		t.Fatalf("Failed to parse torrent file: %v", err)
	}

	// Check if the parsed torrent file is not nil
	if torrentMap.Info.Name == "" {
		t.Fatalf("Parsed torrent file is nil")
	}
}

// Unit test for parsing tracker response
func TestParseTrackerResponse(t *testing.T) {
	// Sample tracker response
	trackerResponse := []byte("d8:intervali1800e12:min intervali900e10:tracker id8:test123410:incompletei3e8:completei5e5:peersld2:ip9:127.0.0.14:porti6881e7:peer id20:-TEST-PEER-ID-123456ed2:ip9:127.0.0.14:porti6881e7:peer id20:-TEST-PEER-ID-123456eeee")

	// Parse the tracker response
	var trackerResponseMap TrackerResponse
	err := ParseTrackerResponse(trackerResponse, &trackerResponseMap)
	if err != nil {
		t.Fatalf("Failed to parse tracker response: %v", err)
	}

	// Print the parsed tracker response
	fmt.Printf("Parsed Tracker Response: %+v\n", trackerResponseMap)
}
