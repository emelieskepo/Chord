#!/usr/bin/env bash
#
# Sets up a tmux session with one pane per Chord node for the lab demo.
#
# Usage:
#   bash demo.sh           # build, create the session and attach
#   bash demo.sh stop      # kill the demo session
#
# Optional environment variables:
#   NODES=8        number of nodes/panes (default 8)
#   BASE_PORT=4170 port of the first node; node k uses BASE_PORT+k-1
#   IP=127.0.0.1   address the nodes bind to
#   AUTOSTART=1    start all nodes automatically instead of one by one
#
# By default each pane has its start command typed in but NOT executed,
# so you can start the nodes one by one by pressing Enter in each pane.
#
#   Start a node:   press Enter (the command is already typed)
#   Kill a node:    Ctrl-C in its pane
#   Restart a node: Up arrow + Enter
#   Switch pane:    mouse click, or Ctrl-b + arrow keys
#   Quit all:       Ctrl-b, then :kill-session  (or run `bash demo.sh stop`)

set -euo pipefail

SESSION="chord-demo"
NODES="${NODES:-8}"
BASE_PORT="${BASE_PORT:-4170}"
IP="${IP:-127.0.0.1}"
AUTOSTART="${AUTOSTART:-0}"

# Stabilization settings, from the lab's example commands.
TS=10000
TFF=300
TCP=1000
SUCCESSORS=4

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ "${1:-}" == "stop" ]]; then
	tmux kill-session -t "$SESSION" 2>/dev/null && echo "Stopped $SESSION" || echo "No session $SESSION"
	exit 0
fi

for tool in tmux go; do
	if ! command -v "$tool" >/dev/null 2>&1; then
		echo "Error: '$tool' is not installed or not in PATH." >&2
		exit 1
	fi
done

# Build the binary.
echo "Building..."
(cd "$DIR" && go build -o chord .)

# Create sample files to use with StoreFile.
mkdir -p "$DIR/demo-files"
for name in Hello Test Chord Demo; do
	file="$DIR/demo-files/$name.txt"
	[[ -f "$file" ]] || echo "This is $name.txt" >"$file"
done

# Start from a clean session.
tmux kill-session -t "$SESSION" 2>/dev/null || true
tmux new-session -d -s "$SESSION" -x 250 -y 60 -c "$DIR"

# Create one pane per node. Re-tiling after each split avoids
# "no space for new pane" errors with many panes.
for ((i = 1; i < NODES; i++)); do
	tmux split-window -t "$SESSION" -c "$DIR"
	tmux select-layout -t "$SESSION" tiled >/dev/null
done

tmux set-option -t "$SESSION" mouse on >/dev/null
tmux set-option -t "$SESSION" pane-border-status top >/dev/null

# Returns the command that starts node number $1 (1-indexed).
node_command() {
	local k=$1
	local port=$((BASE_PORT + k - 1))
	local cmd="./chord -a $IP -p $port --ts $TS --tff $TFF --tcp $TCP -r $SUCCESSORS"

	# Node 1 creates the ring, all others join node 1.
	if ((k > 1)); then
		cmd="$cmd --ja $IP --jp $BASE_PORT"
	fi
	echo "$cmd"
}

# Type the start command into each pane.
panes=($(tmux list-panes -t "$SESSION" -F '#{pane_id}'))
for ((k = 1; k <= NODES; k++)); do
	pane="${panes[$((k - 1))]}"
	tmux select-pane -t "$pane" -T "node $k (port $((BASE_PORT + k - 1)))"
	tmux send-keys -t "$pane" "clear" C-m
	tmux send-keys -t "$pane" "$(node_command "$k")"
done

# Optionally start all nodes, giving the ring a moment to settle.
if [[ "$AUTOSTART" == "1" ]]; then
	for ((k = 1; k <= NODES; k++)); do
		tmux send-keys -t "${panes[$((k - 1))]}" C-m
		sleep 1
	done
fi

tmux select-pane -t "${panes[0]}"

if [[ -n "${TMUX:-}" ]]; then
	tmux switch-client -t "$SESSION"
else
	tmux attach-session -t "$SESSION"
fi
