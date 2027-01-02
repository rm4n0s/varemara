#!/bin/sh
set -eu
timeout -k 2 80 "$VAREMARA" test -run TestLoopHTTP2 -v std/net/http
timeout -k 2 80 "$VAREMARA" run testdata/run/80.3-http2 -- timing
