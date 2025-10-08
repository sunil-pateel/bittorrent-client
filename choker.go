package main

import (
	"math/rand/v2"
	"sort"
	"time"
)

type downloadRate struct {
	downloadRate float64
	peer         *peerConn
}

func (c *client) chokeRunner() error {
	numCycles := 0 // Keeps track of how many times the loops is run since every 30 seconds you optimistically unchoke someone
	for {
		time.Sleep(10 * time.Second)
		var downloadRateArray []downloadRate = make([]downloadRate, 0)
		for _, peer := range c.peers { // Iterate through the peers and add to a download rate array
			if !peer.peerInterested { // Only check download speed if peer is interested
				continue
			}

			var downloadSpeed float64
			if peer.numBlocksReceived == 0 {
				downloadSpeed = 0
			} else {
				downloadSpeed = float64(peer.numBlocksReceived) / float64(peer.cumulativeTime) // Calculate download speed based off of time and blocks
			}

			downloadRateArray = append(downloadRateArray, downloadRate{downloadRate: downloadSpeed, peer: peer})
		}

		if len(downloadRateArray) == 0 {
			continue
		}

		sort.Slice(downloadRateArray, func(i, j int) bool { // Sort array in descending order to find the max download speed
			return downloadRateArray[i].downloadRate > downloadRateArray[j].downloadRate
		})
		for i, downloadRate := range downloadRateArray { // Iterate through download array and update choking status
			if i < 3 && downloadRate.peer.amChoking { // If top 3 download speed and currently choke, then unchoke them
				downloadRate.peer.updateAmChoking(false)

				// Serve the pending request if there is one
				if downloadRate.peer.pendingRequest != nil {
					downloadRate.peer.servePendingRequest()
				}
			}

			if i > 3 && !downloadRate.peer.amChoking { // If out of the top 3 and is currently unchoked, then choke them
				downloadRate.peer.updateAmChoking(true)
			}
		}

		if numCycles%3 == 0 { // If 30 seconds has passed unchoke a random peer
			downloadRateArray = downloadRateArray[min(3, len(downloadRateArray)):] // Pop off those elements from the array

			if len(downloadRateArray) == 0 { // Skip if there are no more elements in the array
				continue
			}

			arrayLength := len(downloadRateArray)

			// Add new nodes to the list 2 more times
			for index := range arrayLength {
				isNew := false

				// Check if their bitfield has no pieces
				for _, hasPiece := range downloadRateArray[index].peer.bitfield {
					if hasPiece {
						isNew = true
						break
					}
				}

				if isNew {
					downloadRateArray = append(downloadRateArray, downloadRateArray[index])
					downloadRateArray = append(downloadRateArray, downloadRateArray[index])
				}
			}

			randomIndex := rand.IntN(len(downloadRateArray) - 1)       // Find a random index from the array
			downloadRateArray[randomIndex].peer.updateAmChoking(false) // Send an unchoke message

			if downloadRateArray[randomIndex].peer.pendingRequest != nil { // Serve the pending request if there is one
				downloadRateArray[randomIndex].peer.servePendingRequest()
			}

		}

		numCycles++
	}
}
