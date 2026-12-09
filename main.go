package main

import "log"

func main() {
	cfg := parseFlags()

	if err := cfg.validate(); err != nil {
		log.Fatal(err)
	}

	runClient(cfg)
}

// runClient creates the node, starts serving RPCs, creates or joins a ring,
// starts the periodic maintenance tasks and finally hands over to the
// interactive command loop.
func runClient(cfg Config) {
	n := newNode(cfg)

	if err := startRPCServer(n); err != nil {
		log.Fatal(err)
	}

	if cfg.JoinAddress != "" {
		bootstrap := NodeRef{Address: cfg.joinTarget()}

		if err := n.join(bootstrap); err != nil {
			log.Fatal(err)
		}
		log.Println("Successfully joined the Chord ring")
	} else {
		log.Println("Created a new Chord ring")
	}

	log.Println("Node running at:", n.SelfRef.Address)
	log.Println("Node ID:", n.SelfRef.ID)

	n.startBackgroundTasks(cfg)
	n.commandLoop()
}
