package main

import (
	"fmt"
	"time"
)

func (p *peerConn) startDownloadingIfAble() error {
	// fmt.Println(p.clientID, p.peerID, p.amInterested, !p.peerChoking, !p.amDownloading)
	if p.amInterested && !p.peerChoking && !p.amDownloading {
		p.amDownloading = true
		err := p.clientPieces.sendRarestPieceRequestMessage(p.conn, p.bitfield)
		if err != nil {
			fmt.Println("error sending piece request message:", err)
			return err
		}
		p.timeSinceRequest = time.Now().UnixMilli()
	} else {
		p.amDownloading = false
	}
	return nil
}

func (p *peerConn) receivePieceMessage(length int) error {
	message := PieceMessage{}
	if err := message.ReceiveData(p.conn, length); err != nil {
		fmt.Println("error receiving piece message:", err)
		return err
	}

	// fmt.Println(p.clientID, message.index, "<-", p.peerID, message.index, "(", message.begin, ")", ":", message.block[0])

	// If in endgame mode, send cancel messages to all other peers
	if p.endgame.IsEndgame() {
		cancel := CancelMessage{
			index:           message.index,
			begin:           message.begin,
			requestedLength: uint32(len(message.block)),
		}

		for peer := range p.clientPieces.peers {
			if peer != p {
				if err := cancel.Send(peer.conn); err != nil {
					fmt.Println("error sending cancel message:", err)
					return err
				}
			}
		}
	}

	p.amDownloading = false

	// discard messages w/ data we already have
	// this check is sufficient because the hypothetical situation where we already have some of the data but not all of it is impossible
	// (since blocks are always the same size, with the possible exception of the last one in a piece)
	if message.begin < uint32(p.clientPieces.getPieceOffset(int(message.index))) {
		return nil
	}

	if err := p.clientPieces.writePiece(int(message.index), int(message.begin), message.block); err != nil {
		fmt.Println("error writing block to file:", err)
		return err
	}

	fmt.Printf("downloaded %d bytes\n", len(message.block))
	p.stats.downloaded += len(message.block)

	p.clientPieces.setPieceOffset(int(message.index), int(message.begin)+len(message.block))

	if p.clientPieces.hasPiece(int(message.index)) {
		p.stats.left -= p.clientPieces.getPieceOffset(int(message.index))
		if err := p.clientPieces.advertiseHaveMessage(int(message.index)); err != nil {
			fmt.Println("error sending have message:", err)
			return err
		}
		p.clientPieces.refreshInterest()
		p.completer.CheckComplete()
	}
	return p.startDownloadingIfAble()
}
