package main

import (
	"fmt"
	"log"
	"math/big"
	"sync"
	"time"
)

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
	FingerTable []NodeRef

	Files map[string]string
	next  int
}

func (n *Node) create(successorCount int) {
	n.init(successorCount)

	// In a new ring, all successors point to this node.
	for i := range n.Successors {
		n.Successors[i] = n.SelfRef
	}
}

func (n *Node) join(n_prim NodeRef) error {
	// Ask the bootstrap node for its information.
	var reply NodeInfoReply

	err := call(
		n_prim.Address,
		"Node.GetNodeInfo",
		&EmptyArgs{},
		&reply,
	)
	if err != nil {
		return err
	}

	// Get the bootstrap node's ID.
	n_prim = reply.Node

	// Find the successor of this node's ID.
	successor, err := findSuccessor(n.SelfRef.ID, n_prim, 32)
	if err != nil {
		return err
	}

	// Retrieve the successor's successor list.
	var successorsReply SuccessorsReply

	err = call(
		successor.Address,
		"Node.GetSuccessors",
		&EmptyArgs{},
		&successorsReply,
	)
	if err != nil {
		return err
	}

	// Initialize the local successor list.
	n.mu.Lock()
	defer n.mu.Unlock()

	n.Successors[0] = successor

	for i := 1; i < len(n.Successors); i++ {
		if i-1 < len(successorsReply.Successors) {
			n.Successors[i] = successorsReply.Successors[i-1]
		} else {
			n.Successors[i] = n.SelfRef
		}
	}

	return nil
}

func findSuccessor(id *big.Int, start NodeRef, maxSteps int) (NodeRef, error) {
	current := start

	for i := 0; i < maxSteps; i++ {
		var reply FindSuccessorReply

		err := call(
			current.Address,
			"Node.FindSuccessorStep",
			&FindSuccessorRequest{ID: id},
			&reply,
		)

		if err != nil {
			return NodeRef{}, err
		}

		if reply.Found {
			return reply.Node, nil
		}

		current = reply.Node
	}

	return NodeRef{}, fmt.Errorf("successor lookup exceeded maximum steps")
}

func (n *Node) stabilize() error {
	// Copy the successor list.
	n.mu.RLock()
	successors := append([]NodeRef(nil), n.Successors...)
	n.mu.RUnlock()

	if len(successors) == 0 {
		return fmt.Errorf("successor list is empty")
	}

	// Try each successor until a working one is found.
	for _, candidate := range successors {

		// Ask the candidate for its predecessor.
		var predecessorReply PredecessorReply

		err := call(
			candidate.Address,
			"Node.GetPredecessor",
			&EmptyArgs{},
			&predecessorReply,
		)
		if err != nil {
			continue
		}

		successor := candidate

		// Check if the candidate's predecessor is a better successor.
		if predecessorReply.HasPredecessor &&
			between(
				predecessorReply.Predecessor.ID,
				n.SelfRef.ID,
				candidate.ID,
				false,
			) {

			var info NodeInfoReply

			err := call(
				predecessorReply.Predecessor.Address,
				"Node.GetNodeInfo",
				&EmptyArgs{},
				&info,
			)

			if err == nil {
				successor = predecessorReply.Predecessor
			}
		}

		// Notify the selected successor.
		var notifyReply NotifyReply

		err = call(
			successor.Address,
			"Node.Notify",
			&NotifyRequest{Candidate: n.SelfRef},
			&notifyReply,
		)
		if err != nil {
			continue
		}

		// Retrieve the selected successor's successor list.
		var successorsReply SuccessorsReply

		err = call(
			successor.Address,
			"Node.GetSuccessors",
			&EmptyArgs{},
			&successorsReply,
		)
		if err != nil {
			continue
		}

		// Update the local successor list.
		n.mu.Lock()

		if len(n.Successors) == 0 {
			n.mu.Unlock()
			return fmt.Errorf("successor list is empty")
		}

		n.Successors[0] = successor

		for i := 1; i < len(n.Successors); i++ {
			if i-1 < len(successorsReply.Successors) {
				n.Successors[i] = successorsReply.Successors[i-1]
			} else {
				n.Successors[i] = n.SelfRef
			}
		}

		n.mu.Unlock()
		log.Println("Stabilize successful. Successor:", successor.Address)

		return nil
	}

	return fmt.Errorf("no reachable successor found")
}

func (n *Node) runStabilize(interval int) {
	ticker := time.NewTicker(
		time.Duration(interval) * time.Millisecond,
	)
	defer ticker.Stop()

	for range ticker.C {
		err := n.stabilize()
		if err != nil {
			log.Println("Stabilize error:", err)
		}
	}
}

func (n *Node) GetSuccessors(args *EmptyArgs, reply *SuccessorsReply) error {

	n.mu.RLock()
	defer n.mu.RUnlock()

	reply.Successors = append([]NodeRef(nil), n.Successors...)
	return nil
}

func (n *Node) GetPredecessor(args *EmptyArgs, reply *PredecessorReply) error {

	n.mu.RLock()
	defer n.mu.RUnlock()

	if n.Predecessor == nil {
		reply.HasPredecessor = false
		return nil
	}

	reply.HasPredecessor = true
	reply.Predecessor = *n.Predecessor

	return nil
}

func (n *Node) Notify(request *NotifyRequest, reply *NotifyReply) error {

	n.mu.Lock()
	defer n.mu.Unlock()

	if n.Predecessor == nil ||
		between(
			request.Candidate.ID,
			n.Predecessor.ID,
			n.SelfRef.ID,
			false,
		) {

		candidate := request.Candidate
		n.Predecessor = &candidate
	}

	return nil
}

func (n *Node) fixFingers() error {

	n.mu.Lock()

	// Move to the next finger table entry.
	n.next = n.next%m + 1
	next := n.next

	n.mu.Unlock()

	// Calculate the start value for this finger.
	start := jump(n.SelfRef.ID, next)

	// Find the successor of the start value.
	successor, err := findSuccessor(start, n.SelfRef, 32)
	if err != nil {
		return err
	}

	// Update the finger table entry.
	n.mu.Lock()
	n.FingerTable[next] = successor
	n.mu.Unlock()

	return nil
}

func (n *Node) runFixFingers(interval int) {
	ticker := time.NewTicker(
		time.Duration(interval) * time.Millisecond,
	)
	defer ticker.Stop()

	for range ticker.C {
		err := n.fixFingers()
		if err != nil {
			log.Println("Fix fingers error:", err)
		}
	}
}

func (n *Node) checkPredecessor() error {
	n.mu.RLock()

	if n.Predecessor == nil {
		n.mu.RUnlock()
		return nil
	}

	predecessor := *n.Predecessor
	n.mu.RUnlock()

	var reply NodeInfoReply

	err := call(
		predecessor.Address,
		"Node.GetNodeInfo",
		&EmptyArgs{},
		&reply,
	)

	// Remove the predecessor only if it is still the same node that failed.
	if err != nil {
		n.mu.Lock()

		if n.Predecessor != nil &&
			n.Predecessor.Address == predecessor.Address {
			n.Predecessor = nil
		}

		n.mu.Unlock()
	}

	return nil
}

func (n *Node) runCheckPredecessor(interval int) {
	ticker := time.NewTicker(
		time.Duration(interval) * time.Millisecond,
	)
	defer ticker.Stop()

	for range ticker.C {
		err := n.checkPredecessor()
		if err != nil {
			log.Println("Check predecessor error:", err)
		}
	}
}

func initFingerTable(self NodeRef) []NodeRef {
	fingerTable := make([]NodeRef, m+1)

	for i := 1; i <= m; i++ {
		fingerTable[i] = self
	}

	return fingerTable
}

func (n *Node) GetNodeInfo(args *EmptyArgs, reply *NodeInfoReply) error {
	n.mu.RLock()
	defer n.mu.RUnlock()

	reply.Node = n.SelfRef
	return nil
}

func (n *Node) StoreFile(request *StoreFileRequest, reply *NotifyReply) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.Files[request.Filename] = request.Content

	return nil
}

func (n *Node) GetFile(request *GetFileRequest, reply *GetFileReply) error {
	n.mu.RLock()
	defer n.mu.RUnlock()

	content, exists := n.Files[request.Filename]

	reply.Found = exists
	if exists {
		reply.Content = content
	}

	return nil
}

func (n *Node) FindSuccessorStep(request *FindSuccessorRequest, reply *FindSuccessorReply) error {
	n.mu.RLock()
	defer n.mu.RUnlock()

	if len(n.Successors) == 0 {
		return fmt.Errorf("successor list is not initialized")
	}

	successor := n.Successors[0]

	if between(request.ID, n.SelfRef.ID, successor.ID, true) {
		reply.Found = true
		reply.Node = successor
	} else {
		reply.Found = false
		reply.Node = n.closestPrecedingNode(request.ID)
	}

	return nil
}

func (n *Node) closestPrecedingNode(id *big.Int) NodeRef {
	for i := m; i >= 1; i-- {
		finger := n.FingerTable[i]

		if between(finger.ID, n.SelfRef.ID, id, false) {
			return finger
		}
	}

	return n.Successors[0]
}
func (n *Node) init(successorCount int) {
	n.Successors = make([]NodeRef, successorCount)
	n.FingerTable = initFingerTable(n.SelfRef)
	n.Predecessor = nil
	n.Files = make(map[string]string)
	n.next = 0
}
