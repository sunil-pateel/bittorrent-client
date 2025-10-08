package main

import (
	"errors"
	"fmt"
	"iter"
	"math/rand"
	"net"
	"slices"
	"sort"
)

type pieceFile interface {
	ReadAt(b []byte, off int64) (n int, err error)
	WriteAt(b []byte, off int64) (n int, err error)
}

type pieceCollection struct {
	pieceOffsets  []int
	pieceSize     int
	blockSize     int
	outFile       pieceFile
	peers         iter.Seq[*peerConn]
	totalFileSize int
}

func (p *pieceCollection) collectPeers() []*peerConn {
	return slices.Collect(p.peers)
}

func (p *pieceCollection) readPiece(index int, begin int, length int) ([]byte, error) {
	result := make([]byte, length)
	_, err := p.outFile.ReadAt(result, int64(index)*int64(p.pieceSize)+int64(begin))
	return result, err
}

func (p *pieceCollection) writePiece(index int, begin int, block []byte) error {
	_, err := p.outFile.WriteAt(block, int64(index)*int64(p.pieceSize)+int64(begin))
	return err
}

func (p *pieceCollection) hasPiece(index int) bool {
	if index == len(p.pieceOffsets)-1 {
		return p.pieceOffsets[index] == p.totalFileSize-p.pieceSize*(len(p.pieceOffsets)-1)
	}
	return p.pieceOffsets[index] == p.pieceSize
}

func (p *pieceCollection) getPieceOffset(index int) int {
	return p.pieceOffsets[index]
}

func (p *pieceCollection) setPieceOffset(index int, offset int) {
	p.pieceOffsets[index] = offset
}

func (p *pieceCollection) numPieces() int {
	return len(p.pieceOffsets)
}

func (p *pieceCollection) bitfield() []bool {
	bitfield := make([]bool, p.numPieces())
	for i := range bitfield {
		bitfield[i] = p.hasPiece(i)
	}
	return bitfield
}

// Gets the rarest piece and returns a request message with that piece
func (p *pieceCollection) getRarestPieceRequestMessage(bitfield []bool) (RequestMessage, error) {
	var pieceCountArray [][2]int = make([][2]int, p.numPieces())
	for peer := range p.peers { // Iterate over all peers
		for index, peerHasPiece := range peer.bitfield { // Iterate over all pieces in peer bitfield
			// if they have the piece, we don't, and it's in the bitfield
			if peerHasPiece && !p.hasPiece(index) && bitfield[index] {
				pieceCountArray[index][0]++
				pieceCountArray[index][1] = index
			}
		}
	}

	// Sorts the piece count array so the minimum is at the beginning
	sort.Slice(pieceCountArray, func(i int, j int) bool {
		return pieceCountArray[i][0] < pieceCountArray[j][0]
	})

	// Filter out pieces that aren't in the bitfield or nobody has
	for len(pieceCountArray) > 0 && pieceCountArray[0][0] == 0 {
		pieceCountArray = pieceCountArray[1:]
	}

	if len(pieceCountArray) == 0 {
		return RequestMessage{}, errors.New("no pieces found to request")
	}

	// Since we are randomly selecting the first 5% of the rarest pieces, make sure total piece count is > 20
	if len(pieceCountArray) < 20 {
		message := RequestMessage{}
		message.index = uint32(pieceCountArray[0][1])
		message.begin = uint32(p.getPieceOffset(pieceCountArray[0][1]))
		if message.index == uint32(p.numPieces())-1 {
			message.requestedLength = uint32(p.totalFileSize) - uint32(p.pieceSize)*uint32(p.numPieces()-1)
		} else {
			message.requestedLength = uint32(p.blockSize)
		}
		return message, nil
	}

	// Select a random index from the rarest 5% of pieces
	randomIndex := rand.Intn(len(pieceCountArray) / 20)
	message := RequestMessage{}
	message.index = uint32(pieceCountArray[randomIndex][1])
	message.begin = uint32(p.getPieceOffset(pieceCountArray[randomIndex][1]))
	if message.index == uint32(p.numPieces())-1 {
		message.requestedLength = uint32(p.totalFileSize) - uint32(p.pieceSize)*uint32(p.numPieces()-1)
	} else {
		message.requestedLength = uint32(p.blockSize)
	}
	return message, nil
}

func (p *pieceCollection) sendRarestPieceRequestMessage(conn net.Conn, bitfield []bool) error {
	message, err := p.getRarestPieceRequestMessage(bitfield)
	if err != nil {
		if err.Error() == "no pieces found to request" {
			return nil
		}
		fmt.Println("error creating rarest piece request message")
		return err
	}
	return message.Send(conn)
}

func (p *pieceCollection) advertiseHaveMessage(index int) error {
	message := HaveMessage{
		pieceIndex: uint32(index),
	}
	for p := range p.peers {
		err := message.Send(p.conn)
		if err != nil {
			fmt.Println("error sending have message:", err)
			return err
		}
	}
	return nil
}

func (p *pieceCollection) refreshInterest() {
	for peer := range p.peers {
		if peer.amInterested {
			stillInterested := false
			for i, peerHasPiece := range peer.bitfield {
				if peerHasPiece && !peer.clientPieces.hasPiece(i) {
					stillInterested = true
					break
				}
			}
			if !stillInterested {
				// fmt.Println(peer.clientID, peer.peerID, peer.bitfield, p.bitfield())
				peer.updateAmInterested(false)
			}
		}
	}
}
