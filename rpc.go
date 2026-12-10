package main

import (
	"math/big"
	"net"
	"net/rpc"
	"time"
)

// Request for retrieving information about a node.
type EmptyArgs struct{}

// Reply containing the node's reference.
type NodeInfoReply struct {
	Node NodeRef
}

// Request for retrieving a node's successor.
type FindSuccessorRequest struct {
	ID *big.Int
}

// Reply containing if a successor has been found an a reference to it.
type FindSuccessorReply struct {
	Found bool
	Node  NodeRef
}

// Reply containing a node's predecessor.
type PredecessorReply struct {
	HasPredecessor bool
	Predecessor    NodeRef
}

// Request to notify a node about a potential predecessor.
type NotifyRequest struct {
	Candidate NodeRef
}

// Empty reply for RPCs that return no data.
type NotifyReply struct{}

// Reply containing a node's successor list.
type SuccessorsReply struct {
	Successors []NodeRef
}

// Request to store a file.
type StoreFileRequest struct {
	Filename string
	Content  string
}

// Request to get a file.
type GetFileRequest struct {
	Filename string
}

// Reply containing if the file was found and the file's content.
type GetFileReply struct {
	Found   bool
	Content string
}

// Request for retrieving files that should be transferred
// to a newly joined node.
type TransferFilesRequest struct {
	NewNodeID *big.Int
}

// Reply containing files that should be transferred.
type TransferFilesReply struct {
	Files map[string]string
}

// Request to delete files after they have been
// successfully transferred to another node.
type DeleteTransferredFilesRequest struct {
	Files map[string]string
}

// Performs a synchronous RPC to the node at address. A new connection is opened for every call.
func call(address string, method string, request interface{}, reply interface{}) error {
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Set a deadline for the entire RPC communication.
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return err
	}

	client := rpc.NewClient(conn)
	defer client.Close()

	return client.Call(method, request, reply)
}

// Asks the node at address for its NodeRef. It also works as
// a liveness check.
func fetchNodeInfo(address string) (NodeRef, error) {
	var reply NodeInfoReply

	err := call(address, "Node.GetNodeInfo", &EmptyArgs{}, &reply)
	if err != nil {
		return NodeRef{}, err
	}

	return reply.Node, nil
}

// Retrieves the successor list of the node at address.
func fetchSuccessors(address string) ([]NodeRef, error) {
	var reply SuccessorsReply

	err := call(address, "Node.GetSuccessors", &EmptyArgs{}, &reply)
	if err != nil {
		return nil, err
	}

	return reply.Successors, nil
}

// Fetches the files that belong to the newly joined node from its successor
func fetchTransferFiles(address string, newNodeID *big.Int) (map[string]string, error) {
	var reply TransferFilesReply

	err := call(
		address,
		"Node.TransferFiles",
		&TransferFilesRequest{NewNodeID: newNodeID},
		&reply,
	)
	if err != nil {
		return nil, err
	}

	return reply.Files, nil
}

// Asks another node to delete files that have been
// successfully transferred.
func deleteTransferredFiles(address string, files map[string]string) error {
	return call(
		address,
		"Node.DeleteTransferredFiles",
		&DeleteTransferredFilesRequest{Files: files},
		&NotifyReply{},
	)
}

// Registers the node as an RPC service and starts accepting
// connections in the background.
func startRPCServer(n *Node) error {
	server := rpc.NewServer()

	err := server.RegisterName("Node", n)
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", n.SelfRef.Address)
	if err != nil {
		return err
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			go server.ServeConn(conn)
		}
	}()

	return nil
}
