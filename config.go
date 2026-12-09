package main

import (
	"errors"
	"flag"
	"fmt"
	"math/big"
)

// Holds the command-line arguments of the Chord client.
type Config struct {
	IP                       string
	Port                     int
	JoinAddress              string
	JoinPort                 int
	StabilizeInterval        int // milliseconds
	FixFingersInterval       int // milliseconds
	CheckPredecessorInterval int // milliseconds
	SuccessorCount           int
	NodeID                   string
}

// Reads the command-line arguments into a Config.
func parseFlags() Config {
	var cfg Config

	// Required arguments
	flag.StringVar(&cfg.IP, "a", "", "IP address")
	flag.IntVar(&cfg.Port, "p", 0, "Port")

	// Optional arguments
	flag.StringVar(&cfg.JoinAddress, "ja", "", "IP address of an existing node")
	flag.IntVar(&cfg.JoinPort, "jp", 0, "Port of an existing node")
	flag.IntVar(&cfg.StabilizeInterval, "ts", 1000, "Stabilize interval in milliseconds")
	flag.IntVar(&cfg.FixFingersInterval, "tff", 1000, "Fix fingers interval in milliseconds")
	flag.IntVar(&cfg.CheckPredecessorInterval, "tcp", 1000, "Check predecessor interval in milliseconds")
	flag.IntVar(&cfg.SuccessorCount, "r", 4, "Number of successors")
	flag.StringVar(&cfg.NodeID, "i", "", "Optional node ID")

	flag.Parse()

	return cfg
}

// Checks that all arguments are present and within their allowed ranges.
func (c Config) validate() error {
	if c.IP == "" {
		return errors.New("missing required argument: -a")
	}

	if c.Port < 1 || c.Port > 65535 { // Highest valid network port number for TCP
		return errors.New("invalid or missing port: -p must be between 1 and 65535")
	}

	if (c.JoinAddress == "") != (c.JoinPort == 0) {
		return errors.New("--ja and --jp must be specified together")
	}

	if c.JoinAddress != "" && (c.JoinPort < 1 || c.JoinPort > 65535) {
    return errors.New("invalid join port: --jp must be between 1 and 65535")
	}

	if !inRange(c.StabilizeInterval, 1, 60000) {
		return errors.New("--ts must be between 1 and 60000")
	}

	if !inRange(c.FixFingersInterval, 1, 60000) {
		return errors.New("--tff must be between 1 and 60000")
	}

	if !inRange(c.CheckPredecessorInterval, 1, 60000) {
		return errors.New("--tcp must be between 1 and 60000")
	}

	if !inRange(c.SuccessorCount, 1, 32) {
		return errors.New("-r must be between 1 and 32")
	}

	if c.NodeID != "" {
    	id, ok := new(big.Int).SetString(c.NodeID, 10)
    	if !ok || id.Sign() < 0 {
       		return errors.New("-i must be a non-negative decimal nodeID")
    	}

		// Chord uses a 160-bit identifier space: 0 <= ID < 2^160
		limit := new(big.Int).Lsh(big.NewInt(1), 160)
		if id.Cmp(limit) >= 0 {
			return errors.New("-i must be smaller than 2^160")
		}
	}

	return nil
}

// Returns this node's "<IP>:<Port>" address.
func (c Config) address() string {
	return fmt.Sprintf("%s:%d", c.IP, c.Port)
}

// Returns the "<IP>:<Port>" address of the node to join.
func (c Config) joinTarget() string {
	return fmt.Sprintf("%s:%d", c.JoinAddress, c.JoinPort)
}

// Returns the node ID: the -i value if given, otherwise the SHA-1 hash
// of the node's address.
func (c Config) id() *big.Int {
	if c.NodeID != "" {
		id, _ := new(big.Int).SetString(c.NodeID, 10)
		return id
	}
	return hashString(c.address())
}

func inRange(value, low, high int) bool {
	return value >= low && value <= high
}
