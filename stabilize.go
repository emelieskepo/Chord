package main

import (
	"fmt"
	"log"
)

// stabilize verifies this node's immediate successor and tells it about
// this node. It tries each entry in the successor list until one works,
// which lets the node recover from successor failures.
func (n *Node) stabilize() error {
	n.mu.RLock()
	successors := append([]NodeRef(nil), n.Successors...)
	n.mu.RUnlock()

	if len(successors) == 0 {
		return fmt.Errorf("successor list is empty")
	}

	for _, candidate := range successors {
		if err := n.stabilizeVia(candidate); err == nil {
			return nil
		}
	}

	return fmt.Errorf("no reachable successor found")
}

// stabilizeVia runs one stabilization round using candidate as the current
// successor. It returns an error if candidate (or the node chosen instead)
// cannot be reached.
func (n *Node) stabilizeVia(candidate NodeRef) error {
	var predecessorReply PredecessorReply

	err := call(
		candidate.Address,
		"Node.GetPredecessor",
		&EmptyArgs{},
		&predecessorReply,
	)
	if err != nil {
		return err
	}

	successor := n.betterSuccessor(candidate, predecessorReply)

	// Notify the selected successor.
	var notifyReply NotifyReply

	err = call(
		successor.Address,
		"Node.Notify",
		&NotifyRequest{Candidate: n.SelfRef},
		&notifyReply,
	)
	if err != nil {
		return err
	}

	// Adopt the successor's successor list.
	successors, err := fetchSuccessors(successor.Address)
	if err != nil {
		return err
	}

	n.setSuccessors(successor, successors)
	log.Println("Stabilize successful. Successor:", successor.Address)

	return nil
}

// betterSuccessor returns the candidate's predecessor if it lies between
// this node and the candidate and is reachable, otherwise the candidate.
func (n *Node) betterSuccessor(candidate NodeRef, reply PredecessorReply) NodeRef {
	if !reply.HasPredecessor ||
		!between(reply.Predecessor.ID, n.SelfRef.ID, candidate.ID, false) {
		return candidate
	}

	// Only switch if the new node is actually alive.
	if _, err := fetchNodeInfo(reply.Predecessor.Address); err != nil {
		return candidate
	}

	return reply.Predecessor
}

// GetSuccessors is an RPC handler returning a copy of the successor list.
func (n *Node) GetSuccessors(args *EmptyArgs, reply *SuccessorsReply) error {
	n.mu.RLock()
	defer n.mu.RUnlock()

	reply.Successors = append([]NodeRef(nil), n.Successors...)
	return nil
}
