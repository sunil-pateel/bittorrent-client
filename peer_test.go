package main

import (
	"fmt"
	"net"
	"reflect"
	"testing"
	"time"
)

func startTestThreadWithErrorHandling(t *testing.T, f func() error) {
	go func() {
		checkErr(t, f())
	}()
}

type mockConn struct {
	id             PeerID
	sendChan       chan byte
	receiveChan    chan byte
	enableLogging  bool
	receiveHistory [][]byte
	sendHistory    [][]byte
}

func (c *mockConn) log(code string, id PeerID, buf []byte) {
	if c.enableLogging {
		bufCutoff := 20
		if len(buf) > bufCutoff {
			fmt.Println(code, id, buf[:bufCutoff], "...", len(buf))
		} else {
			fmt.Println(code, id, buf)
		}
	}
}

func (c *mockConn) Read(buf []byte) (int, error) {
	for i := range buf {
		buf[i] = <-c.receiveChan
	}
	c.log("R", c.id, buf)
	c.receiveHistory = append(c.receiveHistory, buf)
	return len(buf), nil
}

func (c *mockConn) Write(buf []byte) (int, error) {
	c.log("W", c.id, buf)
	for _, b := range buf {
		c.sendChan <- b
	}
	c.sendHistory = append(c.sendHistory, buf)
	return len(buf), nil
}

func (c *mockConn) Close() error {
	return nil
}

func (c *mockConn) LocalAddr() net.Addr {
	return nil
}

func (c *mockConn) RemoteAddr() net.Addr {
	return nil
}

func (c *mockConn) SetDeadline(t time.Time) error {
	return nil
}

func (c *mockConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (c *mockConn) SetWriteDeadline(t time.Time) error {
	return nil
}

type mockEndgamer struct{}

func (e *mockEndgamer) IsEndgame() bool {
	return false
}

type mockCompleter struct{}

func (c *mockCompleter) CheckComplete() {}

type mockPieceFile struct {
	buffer []byte
}

func (f *mockPieceFile) ReadAt(buf []byte, off int64) (n int, err error) {
	for i := range buf {
		buf[i] = f.buffer[int(off)+i]
	}
	return len(buf), nil
}

func (f *mockPieceFile) WriteAt(buf []byte, off int64) (n int, err error) {
	for i, b := range buf {
		f.buffer[int(off)+i] = b
	}
	return len(buf), nil
}

type testContext struct {
	t                 *testing.T
	pieceSize         int
	blockSize         int
	numPieces         int
	peers             []*peerConn
	enableConnLogging bool
}

type clientContext struct {
	peerID PeerID
	pieces *pieceCollection
	outBuf []byte
}

func (ctx *testContext) createPieceCollection(buf []byte) *pieceCollection {
	return &pieceCollection{
		pieceOffsets:  make([]int, ctx.numPieces),
		blockSize:     ctx.blockSize,
		pieceSize:     ctx.pieceSize,
		outFile:       &mockPieceFile{buf},
		totalFileSize: ctx.numPieces * ctx.pieceSize,
		peers: func(yield func(*peerConn) bool) {
			for _, p := range ctx.peers {
				if !yield(p) {
					return
				}
			}
		},
	}
}

func (ctx *testContext) createClientContext(peerID PeerID) *clientContext {
	outBuf := make([]byte, ctx.numPieces*ctx.pieceSize)
	return &clientContext{
		peerID: peerID,
		pieces: ctx.createPieceCollection(outBuf),
		outBuf: outBuf,
	}
}

func (ctx *testContext) createAndStartTestPeer(conn net.Conn, fromID PeerID, toID PeerID, pieces *pieceCollection) *peerConn {
	peerConn := newPeerConn(conn, toID, pieces, &mockEndgamer{}, &mockCompleter{}, &clientStats{}, fromID)
	ctx.peers = append(ctx.peers, &peerConn)
	startTestThreadWithErrorHandling(ctx.t, peerConn.receive)
	return &peerConn
}

func (ctx *testContext) createAndStartTestConnection(a *clientContext, b *clientContext) (*peerConn, *peerConn) {
	chanSize := ctx.blockSize * 2
	abChan := make(chan byte, chanSize)
	baChan := make(chan byte, chanSize)
	abID := a.peerID + b.peerID
	baID := b.peerID + a.peerID
	return ctx.createAndStartTestPeer(&mockConn{abID, abChan, baChan, ctx.enableConnLogging, nil, nil}, a.peerID, b.peerID, a.pieces),
		ctx.createAndStartTestPeer(&mockConn{baID, baChan, abChan, ctx.enableConnLogging, nil, nil}, b.peerID, a.peerID, b.pieces)
}

func (ctx *testContext) sendBitfield(client *clientContext, peerConn *peerConn) {
	bitfieldMessage := BitfieldMessage{client.pieces.bitfield()}
	err := bitfieldMessage.Send(peerConn.conn)
	checkErr(ctx.t, err)
	time.Sleep(50 * time.Millisecond)
}

func (ctx *testContext) unchoke(peerConn *peerConn) {
	err := peerConn.updateAmChoking(false)
	checkErr(ctx.t, err)
	time.Sleep(50 * time.Millisecond)
}

func (ctx *testContext) assertMatchingFiles(clientA *clientContext, clientB *clientContext) {
	if !reflect.DeepEqual(clientA.outBuf, clientB.outBuf) {
		ctx.t.Log("client buffer mismatch")
		ctx.t.FailNow()
	}
}

func TestPeerSimple1Way(t *testing.T) {
	ctx := testContext{
		t:         t,
		blockSize: 32,
		pieceSize: 32 * 2,
		numPieces: 2,
	}

	clientA := ctx.createClientContext("A")
	clientB := ctx.createClientContext("B")
	peerAB, peerBA := ctx.createAndStartTestConnection(clientA, clientB)

	// Set data in both blocks of the second piece
	clientB.outBuf[ctx.pieceSize+ctx.blockSize*0] = 1
	clientB.outBuf[ctx.pieceSize+ctx.blockSize*1] = 1
	clientB.pieces.pieceOffsets[1] = ctx.pieceSize
	peerAB.bitfield[1] = true

	err := peerBA.updateAmChoking(false)
	checkErr(t, err)

	err = peerAB.updateAmInterested(true)
	checkErr(t, err)

	time.Sleep(100 * time.Millisecond)

	ctx.assertMatchingFiles(clientA, clientB)
}

func TestPeer2Way(t *testing.T) {
	ctx := testContext{
		t:                 t,
		blockSize:         32,
		pieceSize:         32 * 2,
		numPieces:         2,
		enableConnLogging: false,
	}

	clientA := ctx.createClientContext("A")
	clientB := ctx.createClientContext("B")
	peerAB, peerBA := ctx.createAndStartTestConnection(clientA, clientB)

	// Set data in the second block of the first piece
	clientA.outBuf[ctx.blockSize*1] = 1
	clientA.pieces.pieceOffsets[0] = ctx.pieceSize

	// Set data in both blocks of the second piece
	clientB.outBuf[ctx.pieceSize+ctx.blockSize*0] = 1
	clientB.outBuf[ctx.pieceSize+ctx.blockSize*1] = 1
	clientB.pieces.pieceOffsets[1] = ctx.pieceSize

	ctx.sendBitfield(clientA, peerAB)
	ctx.sendBitfield(clientB, peerBA)

	ctx.unchoke(peerAB)
	ctx.unchoke(peerBA)

	time.Sleep(100 * time.Millisecond)

	ctx.assertMatchingFiles(clientA, clientB)
}

func TestPeer3Way(t *testing.T) {
	ctx := testContext{
		t:                 t,
		blockSize:         32,
		pieceSize:         32 * 3,
		numPieces:         3,
		enableConnLogging: false,
	}

	clientA := ctx.createClientContext("A")
	clientB := ctx.createClientContext("B")
	clientC := ctx.createClientContext("C")
	peerAB, peerBA := ctx.createAndStartTestConnection(clientA, clientB)
	peerAC, peerCA := ctx.createAndStartTestConnection(clientA, clientC)
	peerBC, peerCB := ctx.createAndStartTestConnection(clientB, clientC)

	// Set data in the first piece
	clientA.outBuf[ctx.pieceSize*0] = 1
	clientA.pieces.pieceOffsets[0] = ctx.pieceSize

	// Set data in the second piece
	clientB.outBuf[ctx.pieceSize*1] = 1
	clientB.pieces.pieceOffsets[1] = ctx.pieceSize

	// Set data in the third piece
	clientC.outBuf[ctx.pieceSize*2] = 1
	clientC.pieces.pieceOffsets[2] = ctx.pieceSize

	ctx.sendBitfield(clientA, peerAB)
	ctx.sendBitfield(clientA, peerAC)
	ctx.sendBitfield(clientB, peerBA)
	ctx.sendBitfield(clientB, peerBC)
	ctx.sendBitfield(clientC, peerCA)
	ctx.sendBitfield(clientC, peerCB)

	ctx.unchoke(peerAB)
	ctx.unchoke(peerAC)
	ctx.unchoke(peerBA)
	ctx.unchoke(peerBC)
	ctx.unchoke(peerCA)
	ctx.unchoke(peerCB)

	time.Sleep(100 * time.Millisecond)

	ctx.assertMatchingFiles(clientA, clientB)
	ctx.assertMatchingFiles(clientA, clientC)
}
