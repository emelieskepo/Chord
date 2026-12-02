package main

import (
	"flag"
	"log"
	"fmt"
	"crypto/sha1"
	"math/big"
)


func main() {
	// Required arguments
	ip := flag.String("a", "", "IP address")
	port := flag.Int("p", 0, "Port")

	// Optional arguments
	joinAddress := flag.String("ja", "", "IP address of an existing node")
	joinPort := flag.Int("jp", 0, "Port of an existing node")

	stabilizeInterval := flag.Int("ts", 1000, "Stabilize interval in milliseconds")
	fixFingersInterval := flag.Int("tff", 1000, "Fix fingers interval in milliseconds")
	checkPredecessorInterval := flag.Int("tcp", 1000, "Check predecessor interval in milliseconds")

	successorCount := flag.Int("r", 4, "Number of successors")
	nodeID := flag.String("i", "", "Optional node ID")

	flag.Parse()

	// Validate required arguments
	if *ip == "" {
		log.Fatal("Missing required argument: -a")
	}

	if *port < 1 || *port > 65535 { // Highest valid network port number for TCP
		log.Fatal("Invalid or missing port: -p must be between 1 and 65535")
	}

	// Validate join arguments
	if (*joinAddress == "") != (*joinPort == 0) {
		log.Fatal("--ja and --jp must be specified together")
	}

	// Validate intervals
	if *stabilizeInterval < 1 || *stabilizeInterval > 60000 {
		log.Fatal("--ts must be between 1 and 60000")
	}

	if *fixFingersInterval < 1 || *fixFingersInterval > 60000 {
		log.Fatal("--tff must be between 1 and 60000")
	}

	if *checkPredecessorInterval < 1 || *checkPredecessorInterval > 60000 {
		log.Fatal("--tcp must be between 1 and 60000")
	}

	if *successorCount < 1 || *successorCount > 32 {
		log.Fatal("-r must be between 1 and 32")
	}

	// Validate nodeID
	if *nodeID != "" {
		_, ok := new(big.Int).SetString(*nodeID, 10)
		
		if !ok {
			log.Fatal("-i is not a valid nodeID")
		}
	}
	
	

	client(*ip, *port, *joinAddress, *joinPort,
		*stabilizeInterval, *fixFingersInterval,
		*checkPredecessorInterval, *successorCount, *nodeID)
}

// FIXA INNAN INLÄMNING ATT DET INTE STÅR PÅ EN RAD!!
func client(ip string, port int, joinAddress string, joinPort int, stabilizeInterval int, fixFingersInterval int, checkPredecessorInterval int, successorCount int, nodeID string) {

	address := fmt.Sprintf("%s:%d", ip, port)
	
	var id *big.Int

	if nodeID != "" {
		id, _ = new(big.Int).SetString(nodeID, 10)
	} else {
		id = hashString(address)
	}
	
	n_ref := NodeRef{Address: address, ID: id}
	n := Node{SelfRef: n_ref}

	if joinAddress == "" {
		n.create(successorCount)
	} else {
		joinAddressFull := fmt.Sprintf("%s:%d", joinAddress, joinPort)
	
		n_prim := NodeRef{
			Address: joinAddressFull,
			ID:      nil, 
		}
	// ska ändras när vi skrivit join
		n.join(n_prim)
	}
}

func hashString(input string) *big.Int {
    hasher := sha1.New()
    hasher.Write([]byte(input))
    return new(big.Int).SetBytes(hasher.Sum(nil))
}

