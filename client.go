package main

import (
	"errors"
	"fmt"
	"iter"
	"maps"
	"math"
	"net"
	"os"
	"slices"
	"strconv"
	"time"
)

const handshakePstr = "BitTorrent protocol"

type client struct {
	listener   net.Listener
	infoHash   [20]byte
	peerID     PeerID
	port       int
	tracker    tracker
	peers      map[PeerID]*peerConn
	pieces     *pieceCollection
	errChan    chan error
	isEndgame  bool
	seederAddr string
	stats      *clientStats
	complete   bool
}

func mapValuesCopySeq[Map ~map[K]V, K comparable, V any](m Map) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range slices.Values(slices.Collect(maps.Values(m))) {
			if !yield(v) {
				return
			}
		}
	}
}

func (c *client) IsEndgame() bool {
	return c.isEndgame
}

func (c *client) CheckComplete() {
	if c.complete {
		return
	}
	for i := range c.pieces.numPieces() {
		if !c.pieces.hasPiece(i) {
			return
		}
	}
	c.complete = true
	fmt.Println("completed")
	// c.sendTrackerRequest(completed)
}

func (c *client) startThreadWithErrorHandling(f func() error) {
	go func() {
		err := f()
		c.errChan <- err
	}()
}

func (c *client) sendBitfield(conn net.Conn) error {
	message := BitfieldMessage{c.pieces.bitfield()}
	if err := message.Send(conn); err != nil {
		fmt.Println("error sending bitfield message:", err)
		return err
	}
	return nil
}

func (c *client) createHandshakeMessage() HandshakeMessage {
	return HandshakeMessage{
		pstrlen:  uint8(len(handshakePstr)),
		pstr:     handshakePstr,
		reserved: [8]byte{},
		infoHash: c.infoHash,
		peerID:   c.peerID,
	}
}

func (c *client) sendHandshake(conn net.Conn) error {
	handshake := c.createHandshakeMessage()
	if err := handshake.Send(conn); err != nil {
		fmt.Println("error sending handshake message:", err)
		return err
	}
	return nil
}

func (c *client) validateHandshake(handshake HandshakeMessage) error {
	if handshake.pstr != handshakePstr {
		// return errors.New("invalid handshake pstr: " + handshake.pstr)
	}
	if handshake.infoHash != c.infoHash {
		return errors.New("handshake info hash mismatch")
	}
	return nil
}

func (c *client) receiveHandshake(conn net.Conn) (HandshakeMessage, error) {
	message := HandshakeMessage{}
	if err := message.Receive(conn); err != nil {
		fmt.Println("error receiving handshake:", err)
		return message, err
	}
	if err := c.validateHandshake(message); err != nil {
		return message, err
	}
	return message, nil
}

// Adds the peer to the hashmap, sends a bitfield, and starts main logic
func (c *client) addPeer(conn net.Conn, peerID PeerID) error {
	existingPeer, peerIsKnown := c.peers[peerID]
	if peerIsKnown {
		err := c.dropPeer(existingPeer.peerID)
		if err != nil {
			fmt.Println("error dropping peer:", err)
			return err
		}
	}
	peerConn := newPeerConn(conn, peerID, c.pieces, c, c, c.stats, c.peerID)
	c.peers[peerConn.peerID] = &peerConn
	// fmt.Println("sending bitfield...")
	if err := c.sendBitfield(conn); err != nil {
		fmt.Println("error sending bitfield on accept:", err)
		return err
	}
	// fmt.Println("sent bitfield")
	return peerConn.receive() // Main logic
}

func (c *client) dropPeer(peerID PeerID) error {
	peer, ok := c.peers[peerID]
	if ok {
		delete(c.peers, peerID)
		err := peer.conn.Close()
		if err != nil {
			return err
		}
		fmt.Println("dropping peer", peerID)
	}
	return nil
}

func (c *client) addPeerFromAccept(conn net.Conn) error {
	handshake, err := c.receiveHandshake(conn)
	if err != nil {
		fmt.Println("error receiving handshake on accept:", err)
		return err
	}
	err = c.sendHandshake(conn)
	if err != nil {
		fmt.Println("error sending handshake on accept:", err)
		return err
	}
	return c.addPeer(conn, handshake.peerID) // Starts main logic for peer and adds peer to hash map
}

func (c *client) acceptNewPeers() error {
	for {
		conn, err := c.listener.Accept() // Accepts a new peer
		if err != nil {
			fmt.Println("error accepting peer connection:", err)
			return err
		}
		go c.addPeerFromAccept(conn)
	}
}

// Sends keep alive messages to all of the peers every minute. Also checks if each
// peer connection's last message time elapsed is > 2 minutes and closes the connection if it is.
func (c *client) keepAliveRunner() error {
	for {
		time.Sleep(1 * time.Minute)
		for _, peer := range c.peers {
			message := KeepAliveMessage{}
			message.Send(peer.conn)
		}

		for _, peer := range c.peers {
			if time.Now().UnixMilli()-peer.timeSinceLastMessage > 120000 {
				peer.conn.Close()
			}
		}

	}
}

// Handshakes with peer before adding the peer to the hashmap and starts main logic for each peer
func (c *client) addPeerFromAddr(addr string) error {
	fmt.Println("dialing peer:", addr)
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("error connecting to peer:", addr, "error:", err)
		return err
	}

	err = c.sendHandshake(conn)
	if err != nil {
		fmt.Println("error sending handshake:", err)
		return err
	}

	handshake, err := c.receiveHandshake(conn)
	defer c.dropPeer(handshake.peerID)
	if err != nil {
		fmt.Println("error receiving handshake:", err)
		return err
	}
	// Adds the peer to the hash map and main logic for each peer happens here
	return c.addPeer(conn, handshake.peerID)
}

func (c *client) processTrackerResponse(res TrackerResponse) error {
	c.tracker.id = res.TrackerId
	c.tracker.reqTimer.Reset(time.Duration(res.Interval) * time.Second) // Restarts the period of receiving a tracker response

	// Spawns a thread for each peer
	for _, resPeer := range res.Peers {
		peerAddr := net.JoinHostPort(resPeer.IP, strconv.Itoa(int(resPeer.Port)))
		go c.addPeerFromAddr(peerAddr) // Handshakes and adds the peer to the hashmap and main logic started for each peer
	}
	return nil
}

// Sends an http GET request to the tracker
func (c *client) sendTrackerRequest(event clientEvent) error {
	trackerReq := trackerRequest{
		infoHash:   c.infoHash,
		peerID:     c.peerID,
		port:       c.port,
		uploaded:   c.stats.uploaded,
		downloaded: c.stats.downloaded,
		left:       c.stats.left,
		noPeerID:   false,
		event:      event,
		trackerID:  c.tracker.id,
	}
	if err := c.tracker.conn.sendRequest(trackerReq); err != nil {
		fmt.Println("error sending tracker request:", err)
		return err
	}
	return nil
}

// Starts the main logic loop of the client. Kicks off period tracker requests and processes the responses.
// Kicks off a thread accepting new peers, and each peer then has another thread ran handling the connection
func (c *client) start() error {
	// Sends the initial tracker request
	if c.seederAddr == "" {
		if err := c.sendTrackerRequest(started); err != nil {
			fmt.Println("error sending initial tracker request:", err)
			return err
		}
	} else {
		c.addPeerFromAddr(c.seederAddr)
	}

	// Handles receiving tracker responses asynchronously
	c.startThreadWithErrorHandling(func() error {
		return recvTrackerResponses(c.tracker.conn, c.tracker.resChan)
	})

	// Kicks off thread accepting new clients and puts them in the client peer conn map
	c.startThreadWithErrorHandling(c.acceptNewPeers)

	// Kicks off a thread that handles choking and unchoking peers
	c.startThreadWithErrorHandling(c.chokeRunner)

	// Kicks off a thread that sends keep alive messages every 10 seconds
	c.startThreadWithErrorHandling(c.keepAliveRunner)

	for {
		select {
		case <-c.tracker.reqTimer.C: // When tracker interval is up, send another request to the tracker
			if err := c.sendTrackerRequest(noEvent); err != nil {
				fmt.Println("error sending periodic tracker request:", err)
				return err
			}
		case trackerRes := <-c.tracker.resChan: // If the tracker gives a response, then process the response
			if err := c.processTrackerResponse(trackerRes); err != nil {
				fmt.Println("error processing tracker response:", err)
				return err
			}
		case err := <-c.errChan: // Handle all errors
			if err != nil {
				fmt.Println("error received in client error channel:", err)
				if err := c.sendTrackerRequest(stopped); err != nil {
					fmt.Println("error sending tracker stop request:", err)
				}
				return err
			}
		default:
			// Starts endgame mode if the number of pieces that are not downloaded is less than 5% of the total pieces
			count := 0
			for i := range c.pieces.numPieces() {
				if !c.pieces.hasPiece(i) {
					count++
				}
			}

			if count <= c.pieces.numPieces()/20 {
				if err := c.endgame(); err != nil {
					fmt.Println("error in endgame:", err)
					return err
				}
			}
		}

	}
}

// Initializes all of the client instance variables. Parses the .torrent file and creates a tcp connection to listen from
func startClient(port int, torrentPath string, peerID PeerID, seederAddr string) error {
	var metainfo TorrentFile

	// Parses .torrent file and places output into metainfo
	infoBytes, err := ParseTorrentFile(torrentPath, &metainfo)
	if err != nil {
		fmt.Println("error parsing torrent file:", err)
		return err
	}

	// Creates a connection to the tracker with all of the relavent information
	tracker, err := createTrackerFromURL(metainfo.Announce)
	if err != nil {
		fmt.Println("error creating tracker:", err)
		return err
	}

	// Output outFile specified in the .torrent outFile
	var outFile *os.File
	if _, err := os.Stat(metainfo.Info.Name); err == nil {
		outFile, err = os.OpenFile(metainfo.Info.Name, os.O_RDWR, 0644)
		if err != nil {
			fmt.Println("error opening destination file:", err)
			return err
		}
	} else {
		// Creates the output file to write to if it doesn't exist
		outFile, err = os.Create(metainfo.Info.Name)
		if err != nil {
			fmt.Println("error creating destination file:", err)
			return err
		}
	}

	// Creates a tcp connection on a port to accept new clients from
	listener, err := net.Listen("tcp", net.JoinHostPort("", strconv.Itoa(port)))
	if err != nil {
		fmt.Println("error opening listener connection:", err)
		return err
	}

	infoHash := infoBytes // Generates the info hash to send to the tracker
	if peerID == "" {
		peerID = GeneratePeerID()
	}
	fmt.Println("Your Peer ID is", peerID)
	peers := make(map[PeerID]*peerConn)
	numPieces := (metainfo.Info.Length + metainfo.Info.PieceLength - 1) / metainfo.Info.PieceLength
	client := client{
		listener:   listener,
		infoHash:   [20]byte(infoHash),
		peerID:     peerID,
		port:       port,
		tracker:    tracker,
		peers:      peers,
		seederAddr: seederAddr,
		stats: &clientStats{
			left: int(metainfo.Info.Length),
		},
		errChan: make(chan error),
		pieces: &pieceCollection{
			pieceOffsets:  make([]int, numPieces),
			pieceSize:     int(metainfo.Info.PieceLength),
			blockSize:     1 << 14,
			outFile:       outFile,
			peers:         mapValuesCopySeq(peers),
			totalFileSize: int(metainfo.Info.Length),
		},
	}
	return client.start()
}

func (c *client) endgame() error {
	if c.isEndgame {
		return nil
	}
	c.isEndgame = true

	// Get all remaining pieces
	remainingPieces := make([]int, 0)
	for i := 0; i < c.pieces.numPieces(); i++ {
		if !c.pieces.hasPiece(i) {
			remainingPieces = append(remainingPieces, i)
		}
	}

	// Send requests for all remaining pieces
	for _, piece := range remainingPieces {
		message := RequestMessage{
			index:           uint32(piece),
			begin:           uint32(c.pieces.getPieceOffset(piece)),
			requestedLength: uint32(math.Pow(2, 14)),
		}
		for _, peer := range c.peers {
			if err := message.Send(peer.conn); err != nil {
				fmt.Println("error sending request message:", err)
				return err
			}
		}
	}

	return nil
}
