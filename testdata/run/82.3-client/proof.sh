#!/bin/sh
set -eu
timeout -k 2 80 "$VAREMARA" run testdata/run/82.3-client -- timing
timeout -k 2 80 "$VAREMARA" test -run TestClientAsync -v std/net/http
timeout -k 2 80 "$VAREMARA" test -run TestOutbound -v examples/http
