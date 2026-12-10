package main

import "fmt"

// An RPC handler that stores a file on this node.
func (n *Node) StoreFile(request *StoreFileRequest, reply *NotifyReply) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.Files[request.Filename] = request.Content

	return nil
}

// An RPC handler returning the content of a file stored on this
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

// An RPC handler returning files that belong to a newly joined node.
func (n *Node) TransferFiles(request *TransferFilesRequest, reply *TransferFilesReply) error {
	n.mu.RLock()
	defer n.mu.RUnlock()

	reply.Files = make(map[string]string)

	if request.NewNodeID == nil {
		return fmt.Errorf("new node ID is nil")
	}

	// Use this node itself if it has no predecessor.
	predecessorID := n.SelfRef.ID
	if n.Predecessor != nil {
		predecessorID = n.Predecessor.ID
	}

	// Transfer files in the interval (predecessor, new node].
	for filename, content := range n.Files {
		fileID := hashString(filename)

		if between(fileID, predecessorID, request.NewNodeID, true) {
			reply.Files[filename] = content
		}
	}

	return nil
}

// An RPC handler deleting files after they have been
// successfully transferred to another node.
func (n *Node) DeleteTransferredFiles(
	request *DeleteTransferredFilesRequest,
	reply *NotifyReply,
) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	for filename, transferredContent := range request.Files {
		// Only delete the file if its content has not changed.
		if currentContent, exists := n.Files[filename]; exists &&
			currentContent == transferredContent {
			delete(n.Files, filename)
		}
	}

	return nil
}
