package main

import "fmt"

// printState prints the node's local state: own information, stored files,
// successor list, finger table and predecessor.
func (n *Node) printState() {
	n.mu.RLock()
	defer n.mu.RUnlock()

	n.printNodeInfo()
	n.printFiles()
	n.printSuccessors()
	n.printFingerTable()
	n.printPredecessor()

	fmt.Println()
}

func (n *Node) printNodeInfo() {
	fmt.Println("\n--- Node Information ---")
	fmt.Println("Node ID:", n.SelfRef.ID)
	fmt.Println("Address:", n.SelfRef.Address)
}

func (n *Node) printFiles() {
	fmt.Println("\n--- Stored Files ---")

	if len(n.Files) == 0 {
		fmt.Println("No files stored.")
		return
	}

	for filename := range n.Files {
		fmt.Println("Filename:", filename)
	}
}

func (n *Node) printSuccessors() {
	fmt.Println("\n--- Successor List ---")

	for i, successor := range n.Successors {
		fmt.Printf("[%d] ID: %s, Address: %s\n",
			i+1, successor.ID, successor.Address)
	}
}

// printFingerTable prints the finger table, skipping entries that are equal
// to the previously printed one.
func (n *Node) printFingerTable() {
	fmt.Println("\n--- Finger Table ---")

	var previous NodeRef

	for i := 1; i < len(n.FingerTable); i++ {
		finger := n.FingerTable[i]

		if i > 1 && previous.ID.Cmp(finger.ID) == 0 {
			continue
		}

		fmt.Printf("[%d] ID: %s, Address: %s\n",
			i, finger.ID, finger.Address)

		previous = finger
	}
}

func (n *Node) printPredecessor() {
	fmt.Println("\n--- Predecessor ---")

	if n.Predecessor == nil {
		fmt.Println("No predecessor.")
		return
	}

	fmt.Println("ID:", n.Predecessor.ID)
	fmt.Println("Address:", n.Predecessor.Address)
}
