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

type FindSuccessorRequest struct {
	ID *big.Int
}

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

type NotifyReply struct{}

// Reply containing a node's successor list.
type SuccessorsReply struct {
	Successors []NodeRef
}

type StoreFileRequest struct {
	Filename string
	Content  string
}

type GetFileRequest struct {
	Filename string
}

type GetFileReply struct {
	Found   bool
	Content string
}

func call(address string, method string, request interface{}, reply interface{}) error {
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		return err
	}
	client := rpc.NewClient(conn)
	defer client.Close()
	return client.Call(method, request, reply)
}

// Starts the RPC server for this Chord node.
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
