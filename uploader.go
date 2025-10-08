package main

import "fmt"

func (p *peerConn) receiveRequestMessage() error {
	request := RequestMessage{}
	if err := request.ReceiveData(p.conn); err != nil {
		fmt.Println("error receiving request message:", err)
		return err
	}
	if p.amChoking {
		// send a choke message, just as a reminder this peer is being choked
		choke := ChokeMessage{}
		choke.Send(p.conn)

		// Add to pending request
		p.pendingRequest = &request

	} else if p.clientPieces.hasPiece(int(request.index)) {
		block, err := p.clientPieces.readPiece(int(request.index), int(request.begin), int(request.requestedLength))
		if err != nil {
			fmt.Println("error reading block from file:", err)
			return err
		}
		fmt.Printf("uploaded %d bytes\n", request.requestedLength)
		p.stats.uploaded += int(request.requestedLength)
		response := PieceMessage{
			index: request.index,
			begin: request.begin,
			block: block,
		}
		response.Send(p.conn)
	}
	return nil
}

func (p *peerConn) servePendingRequest() error {
	if p.pendingRequest != nil {
		block, err := p.clientPieces.readPiece(int(p.pendingRequest.index), int(p.pendingRequest.begin), int(p.pendingRequest.requestedLength))
		if err != nil {
			fmt.Println("error reading block from file:", err)
			return err
		}
		p.stats.uploaded += int(p.pendingRequest.requestedLength)
		response := PieceMessage{
			index: p.pendingRequest.index,
			begin: p.pendingRequest.begin,
			block: block,
		}
		response.Send(p.conn)
		p.pendingRequest = nil
	}
	return nil
}
