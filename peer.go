package main

import (
	"fmt"
	"net"
	"time"
)

type endgamer interface {
	IsEndgame() bool
}

type completer interface {
	CheckComplete()
}

type clientStats struct {
	downloaded int
	uploaded   int
	left       int
}

type peerConn struct {
	conn                 net.Conn
	peerID               PeerID
	numBlocksReceived    int
	cumulativeTime       int64
	timeSinceRequest     int64
	timeSinceLastMessage int64
	amChoking            bool
	amInterested         bool
	amDownloading        bool
	peerChoking          bool
	peerInterested       bool
	bitfield             []bool
	clientPieces         *pieceCollection
	clientID             PeerID // for convenience when logging in tests
	pendingRequest       *RequestMessage
	endgame              endgamer
	completer            completer
	stats                *clientStats
}

func newPeerConn(conn net.Conn, peerID PeerID, clientPieces *pieceCollection, endgame endgamer, completer completer, stats *clientStats, clientID PeerID) peerConn {
	return peerConn{
		conn:           conn,
		peerID:         peerID,
		amChoking:      true,
		amInterested:   false,
		amDownloading:  false,
		peerChoking:    true,
		peerInterested: false,
		bitfield:       make([]bool, clientPieces.numPieces()),
		clientPieces:   clientPieces,
		clientID:       clientID,
		endgame:        endgame,
		completer:      completer,
		stats:          stats,
	}
}

func (p *peerConn) updateAmChoking(v bool) error {
	if v == p.amChoking {
		return nil
	}
	p.amChoking = v
	if v {
		message := ChokeMessage{}
		if err := message.Send(p.conn); err != nil {
			fmt.Println("error sending choke message:", err)
			return err
		}
	} else {
		message := UnchokeMessage{}
		if err := message.Send(p.conn); err != nil {
			fmt.Println("error sending unchoke message:", err)
			return err
		}
	}
	return nil
}

func (p *peerConn) updateAmInterested(v bool) error {
	if v == p.amInterested {
		return nil
	}
	p.amInterested = v
	if v {
		message := InterestedMessage{}
		if err := message.Send(p.conn); err != nil {
			fmt.Println("error sending interested message:", err)
			return err
		}
	} else {
		message := NotInterestedMessage{}
		if err := message.Send(p.conn); err != nil {
			fmt.Println("error sending not interested message:", err)
			return err
		}
	}
	return p.startDownloadingIfAble()
}

func (p *peerConn) receiveChokeMessage() {
	p.peerChoking = true
}

func (p *peerConn) receiveUnchokeMessage() error {
	p.peerChoking = false
	return p.startDownloadingIfAble()
}

func (p *peerConn) receiveInterestedMessage(status bool) {
	p.peerInterested = status
}

func (p *peerConn) receiveHaveMessage() error {
	message := HaveMessage{}
	if err := message.ReceiveData(p.conn); err != nil {
		fmt.Println("error receiving have message:", err)
		return err
	}
	p.bitfield[message.pieceIndex] = true
	if !p.clientPieces.hasPiece(int(message.pieceIndex)) {
		if err := p.updateAmInterested(true); err != nil {
			fmt.Println("error updating interest in peer:", err)
			return err
		}
	}
	return nil
}

func (p *peerConn) receiveBitfieldMessage(length int) error {
	message := BitfieldMessage{}
	if err := message.ReceiveData(p.conn, length); err != nil {
		fmt.Println("error receiving bitfield message:", err)
		return err
	}
	p.bitfield = message.bitfield[:len(p.bitfield)]
	for i, b := range p.bitfield {
		if b && !p.clientPieces.hasPiece(i) {
			if err := p.updateAmInterested(true); err != nil {
				fmt.Println("error updating interest in peer:", err)
				return err
			}
			break
		}
	}
	return nil
}

func (p *peerConn) receiveCancelMessage() error {
	message := CancelMessage{}
	if err := message.ReceiveData(p.conn); err != nil {
		fmt.Println("error receiving cancel message:", err)
		return err
	}

	// Cancel the pending request if it matches
	if p.pendingRequest != nil && p.pendingRequest.index == message.index && p.pendingRequest.begin == message.begin {
		p.pendingRequest = nil
	} else {
		fmt.Println("cancel message does not match pending request")
	}

	return nil
}

func (p *peerConn) receive() error {
	for {
		length, id, err := ReceiveHeader(p.conn)
		// fmt.Println("received", id, length)
		if err != nil {
			fmt.Println("encountered while receiving message header:", err)
			return err
		}
		switch id {
		case choke:
			p.receiveChokeMessage()
		case unchoke:
			err = p.receiveUnchokeMessage()
		case interested:
			p.receiveInterestedMessage(true)
		case notInterested:
			p.receiveInterestedMessage(false)
		case have:
			err = p.receiveHaveMessage()
		case bitfield:
			err = p.receiveBitfieldMessage(int(length))
		case request:
			err = p.receiveRequestMessage()
		case piece:
			err = p.receivePieceMessage(int(length))

			p.numBlocksReceived++
			p.cumulativeTime += time.Now().UnixMilli() - p.timeSinceRequest
		case cancel:
			err = p.receiveCancelMessage()

		case port:

		case keepAlive:

		case messageError:

		}
		if err != nil {
			fmt.Println("error receiving message:", err)
			return err
		}

		p.timeSinceLastMessage = time.Now().UnixMilli()
	}
}
