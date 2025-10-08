package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"
)

type id uint8

const (
	choke         id = 0
	unchoke       id = 1
	interested    id = 2
	notInterested id = 3
	have          id = 4
	bitfield      id = 5
	request       id = 6
	piece         id = 7
	cancel        id = 8
	port          id = 9
	keepAlive     id = 101
	messageError  id = 202
)

type Message interface {
	Send(c net.Conn) error
	Receive(c net.Conn) error
}

type HandshakeMessage struct {
	pstrlen  uint8
	pstr     string
	reserved [8]byte
	infoHash [20]byte
	peerID   PeerID
}

type KeepAliveMessage struct {
}
type ChokeMessage struct {
}
type UnchokeMessage struct {
}
type InterestedMessage struct {
}
type NotInterestedMessage struct {
}
type HaveMessage struct {
	pieceIndex uint32
}
type BitfieldMessage struct {
	bitfield []bool
}
type RequestMessage struct {
	index           uint32
	begin           uint32
	requestedLength uint32
}
type PieceMessage struct {
	index uint32
	begin uint32
	block []byte
}
type CancelMessage struct {
	index           uint32
	begin           uint32
	requestedLength uint32
}

type PortMessage struct {
}

// Receives the length of the message and id if available
func ReceiveHeader(c net.Conn) (uint32, id, error) {
	var lengthBuffer []byte = make([]byte, 4) // buffer to receive the length of the message
	_, err := io.ReadFull(c, lengthBuffer)
	if err != nil {
		return 0, messageError, fmt.Errorf("receiveHeader:%w", err)
	}

	var length uint32 = binary.BigEndian.Uint32(lengthBuffer)
	if length == 0 {
		return 0, keepAlive, nil
	}

	var idBuffer []byte = make([]byte, 1) // buffer to receive the length of the message
	_, err2 := io.ReadFull(c, idBuffer)
	if err2 != nil {
		return 0, messageError, fmt.Errorf("receiveHeader:%w", err2)
	}

	var id id = id(idBuffer[0])

	return length, id, nil

}

// Sends the handshake message
func (message *HandshakeMessage) sendHandshake(c net.Conn) error {

	var buffer []byte = make([]byte, 49+message.pstrlen)
	buffer[0] = message.pstrlen                             // Adds the length of the pstr
	copy(buffer[1:], message.pstr)                          // Adds the pstr to the buffer
	copy(buffer[1+message.pstrlen:], message.reserved[:])   // Adds the reserved bytes to the buffer
	copy(buffer[1+message.pstrlen+8:], message.infoHash[:]) // Adds the info hash to the buffer
	copy(buffer[1+message.pstrlen+8+20:], message.peerID)   // Adds the peer id to the buffer

	bytesWritten, err := c.Write(buffer) // Write to the tcp connection

	//Error handling
	if bytesWritten == 0 {
		return fmt.Errorf("message: sendHandshake: didn't send any bytes")
	}

	if err != nil {
		return fmt.Errorf("message: sendHandshake: %w", err)
	}

	return nil
}

// Sends a message with the length and id, should be used in conjunction with another message's send
func sendControlMessage(c net.Conn, length int, messageID id) error {
	var buffer []byte = make([]byte, 5) // Create a buffer of 5 bytes, length(4) + id(1)

	binary.BigEndian.PutUint32(buffer, uint32(length)) // Add the length of the message
	buffer[4] = byte(messageID)                        // Add the id of the message

	bytesWritten, err := c.Write(buffer) // Write to the tcp connection

	//Error handling
	if bytesWritten == 0 {
		return fmt.Errorf("message: sendControlMessage: didn't send any bytes")
	}

	if err != nil {
		return fmt.Errorf("message: sendControlMessage: %w", err)
	}

	return nil

}

// Send: sends a message given a tcp connection
func (m *KeepAliveMessage) Send(c net.Conn) error {
	var buffer []byte = make([]byte, 4)   // Creates an empty buffer of bytes of size 4
	binary.BigEndian.PutUint32(buffer, 0) // Adds a length of 0 to the buffer

	bytesWritten, err := c.Write(buffer) // Write to the tcp connection

	// Error handling
	if bytesWritten == 0 {
		return fmt.Errorf("message: send: didn't send any bytes")
	}
	if err != nil {
		return fmt.Errorf("message:send:%w", err)
	}

	return nil
}

// Shouldn't need to do anything since keepAliveMessage is all headers
func (m *KeepAliveMessage) Receive(c net.Conn) error {
	return nil
}

// Sends the handshake message
func (m *HandshakeMessage) Send(c net.Conn) error {
	err := m.sendHandshake(c) // Sends the handshake message
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	return nil
}

func (m *HandshakeMessage) Receive(c net.Conn) error {

	// var buffer []byte = make([]byte, 0)
	// buffer[0] = message.pstrlen                             // Adds the length of the pstr
	// copy(buffer[1:], message.pstr)                          // Adds the pstr to the buffer
	// copy(buffer[1+message.pstrlen:], message.reserved[:])   // Adds the reserved bytes to the buffer
	// copy(buffer[1+message.pstrlen+8:], message.infoHash[:]) // Adds the info hash to the buffer
	// copy(buffer[1+message.pstrlen+8+20:], message.peerID)   // Adds the peer id to the buffer
	//
	// bytesWritten, err := c.Write(buffer) // Write to the tcp connection

	time.Sleep(5 * time.Second)
	var lengthBuffer []byte = make([]byte, 1)
	bytesRead, err := io.ReadFull(c, lengthBuffer)
	//Error handling
	if bytesRead == 0 {
		return fmt.Errorf("message: receive handshake: didn't receive any bytes")
	}
	if err != nil {
		return fmt.Errorf("message: recieve handshake: %w", err)
	}

	var length uint8 = lengthBuffer[0]

	var pstrBuffer []byte = make([]byte, length)
	_, err2 := io.ReadFull(c, pstrBuffer)
	if err2 != nil {
		return err2
	}

	var dataBuffer []byte = make([]byte, 8+20+20)
	_, err3 := io.ReadFull(c, dataBuffer)
	if err3 != nil {
		return err3
	}

	m.pstrlen = length
	m.pstr = string(pstrBuffer)
	m.infoHash = [20]byte(dataBuffer[8:(20 + 8)])
	m.peerID = PeerID(dataBuffer[(20 + 8):(8 + 20 + 20)])

	return nil
}

// Sends the choke message
func (m *ChokeMessage) Send(c net.Conn) error {
	err := sendControlMessage(c, 1, choke)
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	return nil
}

// Sends the unchoke message
func (m *UnchokeMessage) Send(c net.Conn) error {
	err := sendControlMessage(c, 1, unchoke)
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	return nil
}

// Sends the interested message
func (m *InterestedMessage) Send(c net.Conn) error {
	err := sendControlMessage(c, 1, interested)
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	return nil
}

// Sends the not interested message
func (m *NotInterestedMessage) Send(c net.Conn) error {
	err := sendControlMessage(c, 1, notInterested)
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	return nil
}

// Sends the have message
func (m *HaveMessage) Send(c net.Conn) error {
	err := sendControlMessage(c, 5, have) // Sends the control message first
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}

	var buffer []byte = make([]byte, 4) // Sends the index of what piece that you have
	binary.BigEndian.PutUint32(buffer, m.pieceIndex)
	_, err2 := c.Write(buffer)
	if err2 != nil {
		return fmt.Errorf("send: %w", err2)
	}

	return nil
}

// Receives the data portion of the HaveMessage
func (m *HaveMessage) ReceiveData(c net.Conn) error {
	var buffer []byte = make([]byte, 4) // Creates a buffer for the 4 bytes of the piece index

	_, err := io.ReadFull(c, buffer) // Reads into the buffer
	if err != nil {
		return fmt.Errorf("message:receive:%w", err)
	}

	pieceIndex := binary.BigEndian.Uint32(buffer)
	m.pieceIndex = pieceIndex // Updates instance variable

	return nil
}

// Sends the bitfield message
func (m *BitfieldMessage) Send(c net.Conn) error {
	bitfieldBytes := bitfieldBoolsToBytes(m.bitfield)
	err := sendControlMessage(c, 1+len(bitfieldBytes), bitfield) // sends a control message
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}

	_, err2 := c.Write(bitfieldBytes) // Sends the bitfield, which is an array of bytes
	if err2 != nil {
		return fmt.Errorf("send: %w", err2)
	}

	return nil
}

// Receives the data portion of the HaveMessage
// TODO: Fix the length parameter for bitfieldBytesToBools
func (m *BitfieldMessage) ReceiveData(c net.Conn, length int) error {
	var buffer []byte = make([]byte, length-1) // Creates a buffer for the length of the bitfield

	_, err := io.ReadFull(c, buffer) // Reads into the buffer
	if err != nil {
		return fmt.Errorf("message:receive:%w", err)
	}

	m.bitfield = bitfieldBytesToBools(buffer, (length-1)*8) // Updates the instance variable

	return nil
}

// Sends a request message
func (m *RequestMessage) Send(c net.Conn) error {
	err := sendControlMessage(c, 13, request) // Sends the request control message
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}

	// Sends all of the instance variables
	var buffer []byte = make([]byte, 0)
	buffer = binary.BigEndian.AppendUint32(buffer, m.index)
	buffer = binary.BigEndian.AppendUint32(buffer, m.begin)
	buffer = binary.BigEndian.AppendUint32(buffer, m.requestedLength)
	_, err2 := c.Write(buffer)
	if err2 != nil {
		return fmt.Errorf("send: %w", err2)
	}

	return nil
}

// Receives the data portion of the Request Message
func (m *RequestMessage) ReceiveData(c net.Conn) error {
	var buffer []byte = make([]byte, 12) // Creates a buffer for the 12 bytes of instance vars

	_, err := io.ReadFull(c, buffer) // Reads into the buffer
	if err != nil {
		return fmt.Errorf("message:receive:%w", err)
	}

	// Updates instance variables
	m.index = binary.BigEndian.Uint32(buffer)
	m.begin = binary.BigEndian.Uint32(buffer[4:8])
	m.requestedLength = binary.BigEndian.Uint32(buffer[8:12])

	return nil
}

// Sends a Piece Message
func (m *PieceMessage) Send(c net.Conn) error {
	err := sendControlMessage(c, 9+len(m.block), piece) // Sends a control message for piece message
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}

	// Add to the buffer the index, begin, and the block of data
	var buffer []byte = make([]byte, 0)
	buffer = binary.BigEndian.AppendUint32(buffer, m.index)
	buffer = binary.BigEndian.AppendUint32(buffer, m.begin)
	buffer = append(buffer, m.block...)

	_, err2 := c.Write(buffer) // Write to the connection
	if err2 != nil {
		return fmt.Errorf("send: %w", err2)
	}

	return nil
}

// Receive the data for a piece message
func (m *PieceMessage) ReceiveData(c net.Conn, length int) error {
	var buffer []byte = make([]byte, length-1) // Creates a buffer for the instance vars

	_, err := io.ReadFull(c, buffer) // Reads into the buffer
	if err != nil {
		return fmt.Errorf("message:receive:%w", err)
	}

	// Updates the instance vars
	m.index = binary.BigEndian.Uint32(buffer)
	m.begin = binary.BigEndian.Uint32(buffer[4:8])
	m.block = buffer[8:]

	return nil
}

// Sends a cancel message
func (m *CancelMessage) Send(c net.Conn) error {
	err := sendControlMessage(c, 13, cancel)
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}

	var buffer []byte = make([]byte, 0)
	buffer = binary.BigEndian.AppendUint32(buffer, m.index)
	buffer = binary.BigEndian.AppendUint32(buffer, m.begin)
	buffer = binary.BigEndian.AppendUint32(buffer, m.requestedLength)
	_, err2 := c.Write(buffer)
	if err2 != nil {
		return fmt.Errorf("send: %w", err2)
	}

	return nil
}

// Receives the data portion of the cancel message
func (m *CancelMessage) ReceiveData(c net.Conn) error {
	var buffer []byte = make([]byte, 12) // Creates a buffer for the 12 bytes of instance vars

	_, err := io.ReadFull(c, buffer) // Reads into the buffer
	if err != nil {
		return fmt.Errorf("message:receive:%w", err)
	}
	// Update the instance vars
	m.index = binary.BigEndian.Uint32(buffer)
	m.begin = binary.BigEndian.Uint32(buffer[4:8])
	m.requestedLength = binary.BigEndian.Uint32(buffer[8:12])

	return nil
}

// Receives the data portion of the Port Message, just goes into the void
func (m *PortMessage) ReceiveData(c net.Conn) error {
	var buffer []byte = make([]byte, 2) // Creates a buffer for the instance vars

	_, err := io.ReadFull(c, buffer) // Reads into the buffer
	if err != nil {
		return fmt.Errorf("message:receive:%w", err)
	}

	return nil
}
