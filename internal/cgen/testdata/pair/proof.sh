#!/bin/sh
set -eu
timeout -k 5 90 go test -count=1 -v -run '^TestCProjectPair$' ./internal/build
