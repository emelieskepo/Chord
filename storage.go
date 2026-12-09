package main

// StoreFile is an RPC handler that stores a file on this node.
func (n *Node) StoreFile(request *StoreFileRequest, reply *NotifyReply) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.Files[request.Filename] = request.Content

	return nil
}

// GetFile is an RPC handler returning the content of a file stored on this
// node, if present.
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
