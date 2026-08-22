#!/usr/bin/env bash
set -e

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export PATH="$HOME/.local/go/bin:$PATH"

# Build if needed
if [ ! -f "$DIR/devopsos-server" ]; then
    echo "Building devopsos-server..."
    go build -o "$DIR/devopsos-server" "$DIR/cmd/devopsos"
fi

# Stop any running instance
pkill -f devopsos-server 2>/dev/null || true
sleep 1

echo "Starting DevOpsOS Server on http://localhost:8080..."
nohup "$DIR/devopsos-server" -port 8080 -ui-dir "$DIR/ui/dist" > /tmp/devopsos.log 2>&1 &
PID=$!
disown $PID

sleep 2
if ps -p $PID > /dev/null; then
    echo "✅ DevOpsOS is running successfully (PID: $PID)"
    echo "👉 Open http://localhost:8080 in your browser"
else
    echo "❌ DevOpsOS failed to start. Logs:"
    cat /tmp/devopsos.log
    exit 1
fi
