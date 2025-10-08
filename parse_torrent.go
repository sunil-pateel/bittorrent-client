package main

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"math/rand"
	"os"

	"github.com/jackpal/bencode-go"
)

type TorrentFile struct {
	Info         InfoDict
	Announce     string
	AnnounceList [][]string
	CreationDate int64
	Comment      string
	CreatedBy    string
	Encoding     string
}

type InfoDict struct {
	PieceLength int64
	Pieces      string
	Private     int64
	Name        string
	Length      int64
}

type TrackerResponse struct {
	FailureReason string
	Interval      int64
	MinInterval   int64
	TrackerId     string
	Complete      int64
	Incomplete    int64
	Peers         []Peer
}

type PeerID string

type Peer struct {
	PeerID PeerID
	IP     string
	Port   int64
}

// Returns a new random peer ID
func GeneratePeerID() PeerID {
	// Generate a random 20-byte peer ID
	peerID := make([]byte, 20)
	prefix := []byte("-BT0001-")

	// Fill the peer ID with the prefix and RANDOM digits
	copy(peerID, prefix)
	for i := len(prefix); i < 20; i++ {
		peerID[i] = '0' + byte(rand.Intn(10))
	}

	return PeerID(peerID)
}

// Takes in .torrent file path and returns a map of the file contents, returns nil if successful
func ParseTorrentFile(filepath string, output *TorrentFile) ([]byte, error) {

	// Print the hash of the torrent file
	hash, _ := GetInfoHash(filepath)

	// Open the torrent file
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Read the file contents
	fileContents, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	// Print file contents
	// fmt.Println("File contents:", string(fileContents))

	// Decode the bencoded data
	parseResult, err := bencode.Decode(bytes.NewReader(fileContents))
	if err != nil {
		return nil, err
	}

	// Parse the map out of the interface
	parsedMap, ok := parseResult.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("failed to parse torrent file: root element is not a dictionary")
	}

	/* Transfer the parsed result to the TorrentFile output */

	// Info
	if infoRaw, ok := parsedMap["info"]; ok {

		infoMap, ok := infoRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("info is not a dictionary")
		}

		output.Info = InfoDict{}

		if pieceLength, ok := infoMap["piece length"].(int64); ok {
			output.Info.PieceLength = pieceLength
		} else {
			return nil, fmt.Errorf("piece length key not found in torrent file")
		}

		if pieces, ok := infoMap["pieces"].(string); ok {
			output.Info.Pieces = pieces
		} else {
			return nil, fmt.Errorf("pieces key not found in torrent file")
		}

		if private, ok := infoMap["private"].(int64); ok {
			output.Info.Private = private
		} else {
			output.Info.Private = 0
		}

		if name, ok := infoMap["name"].(string); ok {
			output.Info.Name = name
		} else {
			output.Info.Name = ""
		}

		if length, ok := infoMap["length"].(int64); ok {
			output.Info.Length = length
		} else {
			return nil, fmt.Errorf("length key not found in torrent file")
		}

	} else {
		return nil, fmt.Errorf("info key not found in torrent file")
	}

	// Announce
	if announce, ok := parsedMap["announce"]; ok {
		output.Announce = announce.(string)
	} else {
		return nil, fmt.Errorf("announce key not found in torrent file")
	}

	// Use empty list for AnnounceList (optional)
	output.AnnounceList = make([][]string, 0)

	// Creation date (optional)
	if creationDate, ok := parsedMap["creation date"]; ok {
		output.CreationDate = creationDate.(int64)
	} else {
		output.CreationDate = 0
	}

	// Comment (optional)
	if comment, ok := parsedMap["comment"]; ok {
		output.Comment = comment.(string)
	} else {
		output.Comment = ""
	}

	// Created by (optional)
	if createdBy, ok := parsedMap["created by"]; ok {
		output.CreatedBy = createdBy.(string)
	} else {
		output.CreatedBy = ""
	}

	// Encoding (optional)
	if encoding, ok := parsedMap["encoding"]; ok {
		output.Encoding = encoding.(string)
	} else {
		output.Encoding = ""
	}

	return hash, nil

}

func ParseTrackerResponse(response []byte, output *TrackerResponse) error {

	// Get the info string to hash

	// Decode the bencoded data
	parseResult, err := bencode.Decode(bytes.NewReader(response))
	if err != nil {
		return err
	}

	// Parse the map out of the interface
	parsedMap, ok := parseResult.(map[string]interface{})
	if !ok {
		return fmt.Errorf("failed to parse tracker response: root element is not a dictionary")
	}

	// Failure reason (optional)
	if failureReason, ok := parsedMap["failure reason"]; ok {
		output.FailureReason = failureReason.(string)
		return fmt.Errorf("tracker response failure: %s", output.FailureReason)
	} else {
		output.FailureReason = ""
	}

	// Interval
	if interval, ok := parsedMap["interval"]; ok {
		output.Interval = interval.(int64)
	} else {
		return fmt.Errorf("tracker response missing interval")
	}

	// Min interval (optional)
	if minInterval, ok := parsedMap["min interval"]; ok {
		output.MinInterval = minInterval.(int64)
	} else {
		output.MinInterval = -1
	}

	// Tracker ID (optional)
	if trackerId, ok := parsedMap["tracker id"]; ok {
		output.TrackerId = trackerId.(string)
	}

	// Complete
	if complete, ok := parsedMap["complete"]; ok {
		output.Complete = complete.(int64)
	} else {
		//return fmt.Errorf("tracker response missing complete")
		output.Complete = 0
	}

	// Incomplete
	if incomplete, ok := parsedMap["incomplete"]; ok {
		output.Incomplete = incomplete.(int64)
	} else {
		//return fmt.Errorf("tracker response missing incomplete")
		output.Incomplete = 0
	}

	// Peers
	if peers, ok := parsedMap["peers"]; ok {
		// Check if peers is a byte array
		if peerBytes, ok := peers.([]byte); ok {

			// Convert byte array to Peer structs, iterate over 6 byte chunks (4 for IP, 2 for port)
			for i := 0; i < len(peerBytes); i += 6 {
				peer := Peer{
					// Use empty string for Peer ID
					PeerID: "",
					// Convert the 4 bytes to an IP address
					IP: fmt.Sprintf("%d.%d.%d.%d", peerBytes[i], peerBytes[i+1], peerBytes[i+2], peerBytes[i+3]),
					// 2 bytes in binary for the port
					Port: int64(peerBytes[i+4])<<8 | int64(peerBytes[i+5]),
				}
				output.Peers = append(output.Peers, peer)
			}

			// Check if peers is a list of dictionaries
		} else {
			if peerList, ok := peers.([]interface{}); ok {
				for _, peer := range peerList {
					peerMap, ok := peer.(map[string]interface{})
					if !ok {
						return fmt.Errorf("peer is not a dictionary")
					}

					// Extract fields
					peerID, _ := peerMap["peer id"].(string)
					ip, _ := peerMap["ip"].(string)
					port, _ := peerMap["port"].(int64)

					// Add to output
					output.Peers = append(output.Peers, Peer{
						PeerID: PeerID(peerID),
						IP:     ip,
						Port:   port,
					})
				}
			} else {
				return fmt.Errorf("peers is not a byte array or list")
			}
		}
	} else {
		return fmt.Errorf("tracker response missing peers")
	}

	return nil

}

// Parse .torrent file and extract info hash
func GetInfoHash(filepath string) ([]byte, error) {
	// Read file contents
	fileData, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	// Decode dict
	parseResult, err := bencode.Decode(bytes.NewReader(fileData))
	if err != nil {
		return nil, err
	}

	torrent, ok := parseResult.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("failed to parse torrent file: root element is not a dictionary")
	}

	// Extract info dict
	infoDict, ok := torrent["info"]
	if !ok {
		return nil, fmt.Errorf("info dictionary not found")
	}

	// Re-encode info dict to byte array
	var buf bytes.Buffer
	err = bencode.Marshal(&buf, infoDict)
	if err != nil {
		return nil, err
	}

	// Compute SHA-1 hash of bencoded info dict
	hash := sha1.Sum(buf.Bytes())
	return hash[:], nil
}
