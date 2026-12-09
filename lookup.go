package main

import (
	"fmt"
	"math/big"
)

// findSuccessor iteratively finds the successor of id, starting at start.
// Each step asks a node either for the answer or for a node closer to id.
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

// FindSuccessorStep is an RPC handler performing one step of a lookup using
// only local knowledge. It either returns the successor of the requested ID
// (Found = true) or the closest preceding node to continue the search at.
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

// closestPrecedingNode searches the finger table, from the farthest entry,
// for the node that most closely precedes id. Falls back to the successor.
// The caller must hold n.mu.
func (n *Node) closestPrecedingNode(id *big.Int) NodeRef {
	for i := m; i >= 1; i-- {
		finger := n.FingerTable[i]

		if between(finger.ID, n.SelfRef.ID, id, false) {
			return finger
		}
	}

	return n.Successors[0]
}
