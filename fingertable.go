package main

// Returns a 1-indexed finger table where every entry points at self.
func initFingerTable(self NodeRef) []NodeRef {
	fingerTable := make([]NodeRef, m+1)

	for i := 1; i <= m; i++ {
		fingerTable[i] = self
	}

	return fingerTable
}

// Advances the finger counter and returns the
// index of the finger that should be fixed next (1..m).
func (n *Node) nextFingerIndex() int {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.next = n.next%m + 1
	return n.next
}

// Refreshes one finger table entry per call, cycling through
// all entries over time.
func (n *Node) fixFingers() error {
	next := n.nextFingerIndex()

	start := jump(n.SelfRef.ID, next)

	successor, err := findSuccessor(start, n.SelfRef, maxLookupSteps)
	if err != nil {
		return err
	}

	n.mu.Lock()
	n.FingerTable[next] = successor
	n.mu.Unlock()

	return nil
}
