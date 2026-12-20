#!/bin/bash
set -e

REPORT_DIR=$1

echo "=== Running acceptance mocked tests with coverage ==="
go test -coverprofile="$REPORT_DIR/acceptance/coverage.out" ./...

echo "=== Running unit mocked tests with coverage ==="
go test -v -coverprofile="$REPORT_DIR/unit/coverage.out" -json ./... > "$REPORT_DIR/unit/results.json"
echo "Test results saved to $REPORT_DIR/unit/results.json"
