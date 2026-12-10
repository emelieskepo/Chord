package main

import (
	"log"
	"math/big"
	"sync"
	"time"
)

// Bound for the number of hops in an iterative lookup.
const maxLookupSteps = 32

// Information needed to indentify and contact a Chord node
type NodeRef struct {
	// Concatenation of ip and port: "<IP>:<Port>"
	Address string
	ID      *big.Int
}

// The state of a Chord node
type Node struct {
	mu          sync.RWMutex
	SelfRef     NodeRef
	Successors  []NodeRef
	Predecessor *NodeRef
	FingerTable []NodeRef // 1-indexed, index 0 is unused

	Files map[string]string
	next  int // index of the next finger to fix
}

// Builds a node from the configuration. It starts a new ring if no
// join address is given, otherwise it only initializes empty state (the
// caller is expected to call join).
func newNode(cfg Config) *Node {
	n := &Node{
		SelfRef: NodeRef{Address: cfg.address(), ID: cfg.id()},
	}

	if cfg.JoinAddress == "" {
		n.create(cfg.SuccessorCount)
	} else {
		n.init(cfg.SuccessorCount)
	}

	return n
}

// Allocates the node's data structures.
func (n *Node) init(successorCount int) {
	n.Successors = make([]NodeRef, successorCount)
	n.FingerTable = initFingerTable(n.SelfRef)
	n.Predecessor = nil
	n.Files = make(map[string]string)
	n.next = 0
}

// Starts a new ring consisting only of this node.
func (n *Node) create(successorCount int) {
	n.init(successorCount)

	// In a new ring, all successors point to this node.
	for i := range n.Successors {
		n.Successors[i] = n.SelfRef
	}
}

// Joins the ring that the n_prim node is part of, by finding this
// node's successor and initializing the successor list from it.
func (n *Node) join(n_prim NodeRef) error {
	// Ask the n_prim node for its information (including its ID).
	n_prim, err := fetchNodeInfo(n_prim.Address)
	if err != nil {
		return err
	}

	successor, err := findSuccessor(n.SelfRef.ID, n_prim, maxLookupSteps)
	if err != nil {
		return err
	}

	successors, err := fetchSuccessors(successor.Address)
	if err != nil {
		return err
	}

	n.setSuccessors(successor, successors)

	// Retrieve files that now belong to this node.
	files, err := fetchTransferFiles(successor.Address, n.SelfRef.ID)
	if err != nil {
		return err
	}

	// Store the transferred files locally.
	n.mu.Lock()
	for filename, content := range files {
		n.Files[filename] = content
	}
	n.mu.Unlock()

	// Delete the transferred files from the successor.
	if err := deleteTransferredFiles(successor.Address, files); err != nil {
		return err
	}

	return nil
}

// Replaces the successor list with first followed by the
// entries of rest. Missing entries are filled with this node itself.
func (n *Node) setSuccessors(first NodeRef, rest []NodeRef) {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.Successors[0] = first

	for i := 1; i < len(n.Successors); i++ {
		if i-1 < len(rest) {
			n.Successors[i] = rest[i-1]
		} else {
			n.Successors[i] = n.SelfRef
		}
	}
}

// An RPC handler returning this node's reference.
func (n *Node) GetNodeInfo(args *EmptyArgs, reply *NodeInfoReply) error {
	n.mu.RLock()
	defer n.mu.RUnlock()

	reply.Node = n.SelfRef
	return nil
}

// Starts stabilize, fix fingers and check predecessor
// in their own goroutines.
func (n *Node) startBackgroundTasks(cfg Config) {
	go runPeriodically(cfg.StabilizeInterval, "Stabilize", n.stabilize)
	go runPeriodically(cfg.FixFingersInterval, "Fix fingers", n.fixFingers)
	go runPeriodically(cfg.CheckPredecessorInterval, "Check predecessor", n.checkPredecessor)
}

// Calls task every interval milliseconds and logs any error
// it returns. It never returns.
func runPeriodically(interval int, name string, task func() error) {
	ticker := time.NewTicker(time.Duration(interval) * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		if err := task(); err != nil {
			log.Println(name, "error:", err)
		}
	}
}
