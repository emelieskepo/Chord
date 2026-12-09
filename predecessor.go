package main

// GetPredecessor is an RPC handler returning this node's predecessor, if any.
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

// Notify is an RPC handler called by a node that believes it might be this
// node's predecessor. The candidate is accepted if there is no predecessor
// or the candidate lies between the current predecessor and this node.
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

// checkPredecessor clears the predecessor if it no longer responds.
func (n *Node) checkPredecessor() error {
	n.mu.RLock()

	if n.Predecessor == nil {
		n.mu.RUnlock()
		return nil
	}

	predecessor := *n.Predecessor
	n.mu.RUnlock()

	_, err := fetchNodeInfo(predecessor.Address)
	if err != nil {
		n.clearPredecessor(predecessor)
	}

	return nil
}

// clearPredecessor removes the predecessor, but only if it is still the
// same node that was found to have failed.
func (n *Node) clearPredecessor(failed NodeRef) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.Predecessor != nil && n.Predecessor.Address == failed.Address {
		n.Predecessor = nil
	}
}
