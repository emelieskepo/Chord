package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (n *Node) storeLocalFile(path string) error {
	// Read the local file.
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	// Extract the filename.
	filename := filepath.Base(path)

	// Hash the filename to get its key.
	key := hashString(filename)

	// Find the node responsible for this key.
	owner, err := findSuccessor(key, n.SelfRef, 32)
	if err != nil {
		return err
	}

	// Upload the file to its owner.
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

func (n *Node) lookupFile(filename string) error {
	// Hash the filename to get its key.
	key := hashString(filename)

	// Find the node responsible for this key.
	owner, err := findSuccessor(key, n.SelfRef, 32)
	if err != nil {
		return err
	}

	// Request the file from its owner.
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

	// Print the owner and file contents.
	fmt.Println("File:", filename)
	fmt.Println("Node ID:", owner.ID)
	fmt.Println("IP and port:", owner.Address)
	fmt.Println("Contents:")
	fmt.Println(reply.Content)

	return nil
}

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

		command, argument, found := strings.Cut(line, " ")
		argument = strings.TrimSpace(argument)

		if !found {
			argument = ""
		}

		switch command {
		case "StoreFile":
			if argument == "" {
				fmt.Println("Usage: StoreFile <file path>")
				continue
			}

			err := n.storeLocalFile(argument)
			if err != nil {
				fmt.Println("StoreFile error:", err)
			}

		case "Lookup":
			if argument == "" {
				fmt.Println("Usage: Lookup <filename>")
				continue
			}

			filename := filepath.Base(argument)

			err := n.lookupFile(filename)
			if err != nil {
				fmt.Println("Lookup error:", err)
			}

		case "PrintState":
			n.printState()

		default:
			fmt.Println("Unknown command:", command)
		}
	}
}

func (n *Node) printState() {
	n.mu.RLock()
	defer n.mu.RUnlock()

	// Print own node information.
	fmt.Println("\n--- Node Information ---")
	fmt.Println("Node ID:", n.SelfRef.ID)
	fmt.Println("Address:", n.SelfRef.Address)

	// Print stored files.
	fmt.Println("\n--- Stored Files ---")
	if len(n.Files) == 0 {
		fmt.Println("No files stored.")
	} else {
		for filename := range n.Files {
				fmt.Println("Filename:", filename)
		}
	}

	// Print successor list.
	fmt.Println("\n--- Successor List ---")
	for i, successor := range n.Successors {
		fmt.Printf("[%d] ID: %s, Address: %s\n",
			i+1, successor.ID, successor.Address)
	}

	// Print finger table.
	fmt.Println("\n--- Finger Table ---")

	var previous NodeRef

	for i := 1; i < len(n.FingerTable); i++ {
		finger := n.FingerTable[i]

		// Skip consecutive duplicate entries.
		if i > 1 &&
			previous.ID.Cmp(finger.ID) == 0 {
			continue
		}

		fmt.Printf("[%d] ID: %s, Address: %s\n",
			i, finger.ID, finger.Address)

		previous = finger
	}

	// Print predecessor.
	fmt.Println("\n--- Predecessor ---")
	if n.Predecessor == nil {
		fmt.Println("No predecessor.")
	} else {
		fmt.Println("ID:", n.Predecessor.ID)
		fmt.Println("Address:", n.Predecessor.Address)
	}

	fmt.Println()
}
