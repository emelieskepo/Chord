package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// commandLoop reads commands from stdin until EOF.
func (n *Node) commandLoop() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		command, argument, _ := strings.Cut(line, " ")
		n.executeCommand(command, strings.TrimSpace(argument))
	}
}

// executeCommand runs one of the supported commands:
// StoreFile <path>, Lookup <filename> and PrintState.
func (n *Node) executeCommand(command, argument string) {
	switch command {
	case "StoreFile":
		if argument == "" {
			fmt.Println("Usage: StoreFile <file path>")
			return
		}

		if err := n.storeLocalFile(argument); err != nil {
			fmt.Println("StoreFile error:", err)
		}

	case "Lookup":
		if argument == "" {
			fmt.Println("Usage: Lookup <filename>")
			return
		}

		if err := n.lookupFile(filepath.Base(argument)); err != nil {
			fmt.Println("Lookup error:", err)
		}

	case "PrintState":
		n.printState()

	default:
		fmt.Println("Unknown command:", command)
	}
}

// storeLocalFile reads a file from local disk and uploads it to the node
// that owns the hash of its filename.
func (n *Node) storeLocalFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	filename := filepath.Base(path)

	owner, err := findSuccessor(hashString(filename), n.SelfRef, maxLookupSteps)
	if err != nil {
		return err
	}

	var reply NotifyReply

	err = call(
		owner.Address,
		"Node.StoreFile",
		&StoreFileRequest{
			Filename: filename,
			Content:  string(content),
		},
		&reply,
	)
	if err != nil {
		return err
	}

	fmt.Printf("File %s stored at node %s\n", filename, owner.Address)

	return nil
}

// lookupFile finds the node owning filename and prints that node's
// information together with the file contents.
func (n *Node) lookupFile(filename string) error {
	owner, err := findSuccessor(hashString(filename), n.SelfRef, maxLookupSteps)
	if err != nil {
		return err
	}

	var reply GetFileReply

	err = call(
		owner.Address,
		"Node.GetFile",
		&GetFileRequest{Filename: filename},
		&reply,
	)
	if err != nil {
		return err
	}

	if !reply.Found {
		return fmt.Errorf("file %s was not found", filename)
	}

	fmt.Println("File:", filename)
	fmt.Println("Node ID:", owner.ID)
	fmt.Println("IP and port:", owner.Address)
	fmt.Println("Contents:")
	fmt.Println(reply.Content)

	return nil
}
