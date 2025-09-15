#!/bin/bash

set -e

go build -o focus-mcp .
echo 'Build complete: ./focus-mcp'

./focus-mcp
