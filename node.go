package main

import (
    "fmt"
    "math/big"
)

// Information needed to indentify and contact a Chord node
type NodeRef struct {
	// Concatenation of ip and port: "<IP>:<Port>"
	Address string
	ID      *big.Int
}

// The state of a Chord node
type Node struct {
	SelfRef     NodeRef
	Successors  []NodeRef
	Predecessor *NodeRef
	FingerTable []NodeRef

	Files map[string]string
}


func (n *Node) create(successorCount int) {
	// Initialize successor list
    n.Successors = make([]NodeRef, successorCount)

    for i := range n.Successors {
        n.Successors[i] = n.SelfRef
    }

    // Initialize finger table
    n.FingerTable = initFingerTable(n.SelfRef)

    // Initialize predecessor
    n.Predecessor = nil

    // Initialize file storage
    n.Files = make(map[string]string)
}

func (n *Node) join(n_prim NodeRef) error {
    // Ask the existing node for its information.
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

    // Initialize the successor list with the discovered successor.
    for i := range n.Successors {
        n.Successors[i] = successor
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

func stabilize() {

}

func notify(n_prim NodeRef) {

}

func fixFingers() {

}

func checkPredecessor() {

}

func initFingerTable(self NodeRef) []NodeRef {
    fingerTable := make([]NodeRef, m+1)

    for i := 1; i <= m; i++ {
        fingerTable[i] = self
    }

    return fingerTable
}

func (n *Node) GetNodeInfo(args *EmptyArgs, reply *NodeInfoReply) error {
    reply.Node = n.SelfRef
    return nil
}

func (n *Node) FindSuccessorStep(request *FindSuccessorRequest, reply *FindSuccessorReply) error {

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

