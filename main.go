package main

import (
	"flag"
	"fmt"
)

func main() {
	// Parse command line args
	port := flag.Int("port", -1, "Port for the BitTorrent client to run on")
	torrentPath := flag.String("path", "", "Path of the .torrent file")
	peerID := flag.String("peerID", "", "Forced peer ID")
	seederAddr := flag.String("seeder", "", "Seeder to contact to receive the file")
	flag.Parse()

	if err := startClient(*port, *torrentPath, PeerID(*peerID), *seederAddr); err != nil {
		fmt.Println(err)
	}
}
