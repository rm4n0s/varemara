# The tests of each rule

Written by `scripts/trace.sh` (`go run ./cmd/reqtrace report`) from `requirements.tsv`, `open.tsv`, the comments `// covers:` of the tests and what the tests did the last time they ran (SPEC §22.2). A test that failed, was skipped or did not run covers nothing. A cell names the tests that cover the rule with that backend, `open:` and the reason for a rule of `open.tsv`, and is empty where the rule does not need that backend. A column with the name of a processor is of the native backend for it, and says `as native` where the tests are those of the column Native, which is for x86-64.

| Rule | § | Need | Front end | Native | arm64 | C |
|---|---|---|---|---|---|---|
| VL-0001 | 16.6 | both |  | `std/runtime`, `testdata/run/8.1-jump`, `testdata/run/9.2-threads` | as native | `std/runtime`, `testdata/run/8.1-jump`, `testdata/run/9.2-threads` |
| VL-0002 | 17.1 | both |  | `std/runtime/pprof` | as native | `std/runtime/pprof` |
| VL-0003 | 14 | both |  | `testdata/run/17.2-registers`, `testdata/run/3.4-unsafe` | as native | `testdata/run/17.2-registers`, `testdata/run/3.4-unsafe` |
| VL-0004 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VL-0005 | 5.4 | both |  | `std/cpu` | as native | `std/cpu` |
| VL-0006 | 17.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VL-0007 | 11 | both |  | `std/mem` | as native | `std/mem` |
| VL-0008 | 15 | both |  | `std/testing`, `testdata/vtest/42.1-env.TestCompiler`, `testdata/vtest/42.11-seeds.TestSplit`, `testdata/vtest/8.2-no-leak-check.TestGetPut` | as native | `std/testing`, `testdata/vtest/42.1-env.TestCompiler`, `testdata/vtest/42.11-seeds.TestSplit`, `testdata/vtest/8.2-no-leak-check.TestGetPut` |
| VL-0009 | 15 | both |  | `std/internal/testroutes` | as native | `std/internal/testroutes` |
| VL-0010 | 15 | both |  | `std/internal/testoutcomes` | as native | `std/internal/testoutcomes` |
| VL-0011 | 15 | both |  | `std/internal/testfaults` | as native | `std/internal/testfaults` |
| VL-0012 | 25.4 | both |  | `std/testing/fuzzhost` | as native | `std/testing/fuzzhost` |
| VL-0013 | 12 | both |  | `std/thread`, `testdata/run/15.1-deep`, `testdata/run/15.1-many`, `testdata/run/36.9-stacks`, `testdata/run/55.3-thread-copy` | `std/thread`, `testdata/run/15.1-deep`, `testdata/run/36.9-stacks`, `testdata/run/55.3-thread-copy` | `std/thread`, `testdata/run/15.1-deep`, `testdata/run/15.1-many`, `testdata/run/36.9-stacks`, `testdata/run/55.3-thread-copy` |
| VL-0014 | 14 | both |  | `std/c`, `testdata/run/12.1-clib` | as native | `std/c`, `testdata/run/12.1-clib` |
| VL-0015 | 17.1 | both |  | `std/sync/atomic` | as native | `std/sync/atomic` |
| VL-0016 | 17.1 | both |  | `std/sync` | as native | `std/sync` |
| VL-0017 | 17.3 | both |  | `std/cancel`, `testdata/run/20.1-cancel` | as native | `std/cancel`, `testdata/run/20.1-cancel` |
| VL-0018 | 9.8 | both |  | `std/errors`, `testdata/run/26.7-compat` | as native | `std/errors`, `testdata/run/26.7-compat` |
| VL-0019 | 17.1 | both |  | `std/internal/dnsmessage` | as native | `std/internal/dnsmessage` |
| VL-0020 | 17.1 | both |  | `std/internal/errno` | as native | `std/internal/errno` |
| VL-0021 | 16.6 | both |  | `std/internal/netfd` | as native | `std/internal/netfd` |
| VL-0022 | 10.3 | both |  | `testdata/run/10.3-threads`, `testdata/run/10.5-read`, `testdata/run/10.6-filters`, `testdata/run/10.7-recording`, `testdata/vtest/10.7-compat.TestLoad_AGameOfTheGoPackage` | as native | `testdata/run/10.3-threads`, `testdata/run/10.5-read`, `testdata/run/10.6-filters`, `testdata/run/10.7-recording`, `testdata/vtest/10.7-compat.TestLoad_AGameOfTheGoPackage` |
| VL-0023 | 16.1 | both |  | `std/destiny/cmd/destiny` | as native | `std/destiny/cmd/destiny` |
| VL-0024 | 17.1 | both |  | `std/internal/strconv` | as native | `std/internal/strconv` |
| VL-0025 | 17.1 | both |  | `std/internal/bytealg` | as native | `std/internal/bytealg` |
| VL-0026 | 17.1 | both |  | `std/internal/stringslite` | as native | `std/internal/stringslite` |
| VL-0027 | 17.1 | both |  | `std/internal/jsonwire` | as native | `std/internal/jsonwire` |
| VL-0028 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VL-0029 | 17.4 | both |  | `std/internal/bytescan` | as native | `std/internal/bytescan` |
| VL-0030 | 17.1 | both |  | `std/internal/multimap` | as native | `std/internal/multimap` |
| VL-0031 | 17.1 | both |  | `std/unicode/utf8` | as native | `std/unicode/utf8` |
| VL-0032 | 17.1 | both |  | `std/unicode`, `testdata/run/11.27-words`, `testdata/run/11.3-unicode` | as native | `std/unicode`, `testdata/run/11.27-words`, `testdata/run/11.3-unicode` |
| VL-0033 | 17.1 | both |  | `std/unicode/utf16` | as native | `std/unicode/utf16` |
| VL-0034 | 17.1 | both |  | `std/math/bits`, `testdata/run/11.5-div-overflow`, `testdata/run/11.5-div-zero`, `testdata/run/11.5-div32-overflow`, `testdata/run/11.5-div32-zero`, `testdata/run/11.5-div64-overflow`, `testdata/run/11.5-div64-zero` | as native | `std/math/bits`, `testdata/run/11.5-div-overflow`, `testdata/run/11.5-div-zero`, `testdata/run/11.5-div32-overflow`, `testdata/run/11.5-div32-zero`, `testdata/run/11.5-div64-overflow`, `testdata/run/11.5-div64-zero` |
| VL-0035 | 17.1 | both |  | `std/math`, `testdata/run/11.6-bits` | as native | `std/math`, `testdata/run/11.6-bits` |
| VL-0036 | 17.1 | both |  | `std/math/cmplx`, `testdata/run/39.3-cmplx-bits` | as native | `std/math/cmplx`, `testdata/run/39.3-cmplx-bits` |
| VL-0037 | 17.1 | both |  | `std/math/rand`, `testdata/run/11.22-int31n`, `testdata/run/11.22-int63n`, `testdata/run/11.22-intn`, `testdata/run/11.22-nil-zipf`, `testdata/run/11.22-perm`, `testdata/run/11.22-rand`, `testdata/run/11.22-shuffle`, `testdata/run/11.22-shuffle-huge`, `testdata/run/11.22-threads` | as native | `std/math/rand`, `testdata/run/11.22-int31n`, `testdata/run/11.22-int63n`, `testdata/run/11.22-intn`, `testdata/run/11.22-nil-zipf`, `testdata/run/11.22-perm`, `testdata/run/11.22-rand`, `testdata/run/11.22-shuffle`, `testdata/run/11.22-shuffle-huge`, `testdata/run/11.22-threads` |
| VL-0038 | 17.1 | both |  | `std/math/big`, `testdata/run/19.13-big`, `testdata/run/19.13-panic-base`, `testdata/run/19.13-panic-div`, `testdata/run/19.13-panic-fill`, `testdata/run/19.13-panic-jacobi`, `testdata/run/19.13-panic-prime`, `testdata/run/19.13-panic-rat`, `testdata/run/21.13-crypto` | as native | `std/math/big`, `testdata/run/19.13-big`, `testdata/run/19.13-panic-base`, `testdata/run/19.13-panic-div`, `testdata/run/19.13-panic-fill`, `testdata/run/19.13-panic-jacobi`, `testdata/run/19.13-panic-prime`, `testdata/run/19.13-panic-rat`, `testdata/run/21.13-crypto` |
| VL-0039 | 17.1 | both |  | `std/crypto/cryptobyte`, `testdata/run/21.11-panic-bytes`, `testdata/run/21.11-panic-pending`, `testdata/run/21.11-panic-reallocate`, `testdata/run/21.11-panic-unwrite`, `testdata/run/21.11-panic-unwrite-pending` | as native | `std/crypto/cryptobyte`, `testdata/run/21.11-panic-bytes`, `testdata/run/21.11-panic-pending`, `testdata/run/21.11-panic-reallocate`, `testdata/run/21.11-panic-unwrite`, `testdata/run/21.11-panic-unwrite-pending` |
| VL-0040 | 17.1 | both |  | `std/crypto/cryptobyte/asn1` | as native | `std/crypto/cryptobyte/asn1` |
| VL-0041 | 17.1 | both |  | `std/encoding/pem`, `testdata/run/21.12-x509` | as native | `std/encoding/pem`, `testdata/run/21.12-x509` |
| VL-0042 | 17.1 | both |  | `std/encoding/asn1` | as native | `std/encoding/asn1` |
| VL-0043 | 17.1 | both |  | `std/crypto`, `testdata/run/21.1-panic-hash`, `testdata/run/21.1-panic-mldsa`, `testdata/run/21.1-panic-register`, `testdata/run/21.13-crypto`, `testdata/run/21.2-hashes` | as native | `std/crypto`, `testdata/run/21.1-panic-hash`, `testdata/run/21.1-panic-mldsa`, `testdata/run/21.1-panic-register`, `testdata/run/21.13-crypto`, `testdata/run/21.2-hashes` |
| VL-0044 | 17.1 | both |  | `std/crypto/subtle`, `testdata/run/21.1-panic-copy`, `testdata/run/21.1-panic-overlap`, `testdata/run/21.1-panic-short` | as native | `std/crypto/subtle`, `testdata/run/21.1-panic-copy`, `testdata/run/21.1-panic-overlap`, `testdata/run/21.1-panic-short` |
| VL-0045 | 17.1 | both |  | `std/crypto/sha256`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` | as native | `std/crypto/sha256`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` |
| VL-0046 | 17.1 | both |  | `std/crypto/sha512`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` | as native | `std/crypto/sha512`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` |
| VL-0047 | 17.1 | both |  | `std/crypto/sha1`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` | as native | `std/crypto/sha1`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` |
| VL-0048 | 17.1 | both |  | `std/crypto/md5`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` | as native | `std/crypto/md5`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` |
| VL-0049 | 17.1 | both |  | `std/crypto/sha3`, `testdata/run/21.13-crypto`, `testdata/run/21.2-hashes`, `testdata/run/21.2-panic-write`, `testdata/run/21.3-mac` | as native | `std/crypto/sha3`, `testdata/run/21.13-crypto`, `testdata/run/21.2-hashes`, `testdata/run/21.2-panic-write`, `testdata/run/21.3-mac` |
| VL-0050 | 17.1 | both |  | `std/crypto/hmac`, `testdata/run/21.13-crypto`, `testdata/run/21.13-panic-zero-hmac`, `testdata/run/21.3-mac` | as native | `std/crypto/hmac`, `testdata/run/21.13-crypto`, `testdata/run/21.13-panic-zero-hmac`, `testdata/run/21.3-mac` |
| VL-0051 | 17.1 | both |  | `std/crypto/hkdf`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` | as native | `std/crypto/hkdf`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` |
| VL-0052 | 17.1 | both |  | `std/crypto/pbkdf2`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` | as native | `std/crypto/pbkdf2`, `testdata/run/21.13-crypto`, `testdata/run/21.3-mac` |
| VL-0053 | 17.1 | both |  | `std/crypto/aes`, `testdata/run/21.13-crypto`, `testdata/run/21.13-panic-zero-aes`, `testdata/run/21.4-ciphers`, `testdata/run/21.4-panic-block-overlap`, `testdata/run/21.4-panic-block-short` | as native | `std/crypto/aes`, `testdata/run/21.13-crypto`, `testdata/run/21.13-panic-zero-aes`, `testdata/run/21.4-ciphers`, `testdata/run/21.4-panic-block-overlap`, `testdata/run/21.4-panic-block-short` |
| VL-0054 | 17.1 | both |  | `std/crypto/cipher`, `testdata/run/21.13-crypto`, `testdata/run/21.13-panic-zero-ctr`, `testdata/run/21.13-panic-zero-gcm`, `testdata/run/21.13-panic-zero-gcm-random`, `testdata/run/21.4-ciphers`, `testdata/run/21.4-panic-block-size`, `testdata/run/21.4-panic-cbc-iv`, `testdata/run/21.4-panic-cbc-partial`, `testdata/run/21.4-panic-gcm-nonce`, `testdata/run/21.4-panic-gcm-open-overlap`, `testdata/run/21.4-panic-gcm-seal-overlap`, `testdata/run/21.4-panic-stream-overlap`, `testdata/run/21.4-panic-stream-short` | as native | `std/crypto/cipher`, `testdata/run/21.13-crypto`, `testdata/run/21.13-panic-zero-ctr`, `testdata/run/21.13-panic-zero-gcm`, `testdata/run/21.13-panic-zero-gcm-random`, `testdata/run/21.4-ciphers`, `testdata/run/21.4-panic-block-size`, `testdata/run/21.4-panic-cbc-iv`, `testdata/run/21.4-panic-cbc-partial`, `testdata/run/21.4-panic-gcm-nonce`, `testdata/run/21.4-panic-gcm-open-overlap`, `testdata/run/21.4-panic-gcm-seal-overlap`, `testdata/run/21.4-panic-stream-overlap`, `testdata/run/21.4-panic-stream-short` |
| VL-0055 | 17.1 | both |  | `std/crypto/chacha20`, `testdata/run/21.13-panic-zero-chacha20`, `testdata/run/21.5-chacha20poly1305`, `testdata/run/21.5-panic-counter`, `testdata/run/21.5-panic-overlap`, `testdata/run/21.5-panic-rollback` | as native | `std/crypto/chacha20`, `testdata/run/21.13-panic-zero-chacha20`, `testdata/run/21.5-chacha20poly1305`, `testdata/run/21.5-panic-counter`, `testdata/run/21.5-panic-overlap`, `testdata/run/21.5-panic-rollback` |
| VL-0056 | 17.1 | both |  | `std/crypto/chacha20poly1305`, `testdata/run/21.13-crypto`, `testdata/run/21.13-panic-zero-chacha20poly1305`, `testdata/run/21.13-panic-zero-xchacha20poly1305`, `testdata/run/21.5-chacha20poly1305`, `testdata/run/21.5-panic-nonce`, `testdata/run/21.5-panic-seal-overlap` | as native | `std/crypto/chacha20poly1305`, `testdata/run/21.13-crypto`, `testdata/run/21.13-panic-zero-chacha20poly1305`, `testdata/run/21.13-panic-zero-xchacha20poly1305`, `testdata/run/21.5-chacha20poly1305`, `testdata/run/21.5-panic-nonce`, `testdata/run/21.5-panic-seal-overlap` |
| VL-0057 | 17.1 | both |  | `std/crypto/ecdh`, `testdata/run/21.12-x509`, `testdata/run/21.13-crypto`, `testdata/run/21.7-ecdh`, `testdata/run/21.7-one-curve` | as native | `std/crypto/ecdh`, `testdata/run/21.12-x509`, `testdata/run/21.13-crypto`, `testdata/run/21.7-ecdh`, `testdata/run/21.7-one-curve` |
| VL-0058 | 17.1 | both |  | `std/crypto/ed25519`, `testdata/run/21.12-x509`, `testdata/run/21.13-crypto`, `testdata/run/21.8-ed25519`, `testdata/run/21.8-panic-seed` | as native | `std/crypto/ed25519`, `testdata/run/21.12-x509`, `testdata/run/21.13-crypto`, `testdata/run/21.8-ed25519`, `testdata/run/21.8-panic-seed` |
| VL-0059 | 17.1 | both |  | `std/crypto/ecdsa`, `testdata/run/21.12-x509`, `testdata/run/21.13-crypto`, `testdata/run/21.9-ecdsa` | as native | `std/crypto/ecdsa`, `testdata/run/21.12-x509`, `testdata/run/21.13-crypto`, `testdata/run/21.9-ecdsa` |
| VL-0060 | 17.1 | both |  | `std/crypto/elliptic`, `testdata/run/21.13-crypto`, `testdata/run/21.9-ecdsa` | as native | `std/crypto/elliptic`, `testdata/run/21.13-crypto`, `testdata/run/21.9-ecdsa` |
| VL-0061 | 17.1 | both |  | `std/crypto/x509`, `testdata/run/21.12-panic-roots`, `testdata/run/21.12-x509` | as native | `std/crypto/x509`, `testdata/run/21.12-panic-roots`, `testdata/run/21.12-x509` |
| VL-0062 | 17.1 | both |  | `std/crypto/x509/pkix`, `testdata/run/21.12-x509` | as native | `std/crypto/x509/pkix`, `testdata/run/21.12-x509` |
| VL-0063 | 17.1 | both |  | `std/crypto/rand`, `testdata/run/21.6-keys`, `testdata/run/21.6-panic-int`, `testdata/run/21.6-panic-int-negative`, `testdata/run/21.6-panic-reader` | as native | `std/crypto/rand`, `testdata/run/21.6-keys`, `testdata/run/21.6-panic-int`, `testdata/run/21.6-panic-int-negative`, `testdata/run/21.6-panic-reader` |
| VL-0064 | 17.1 | both |  | `std/crypto/rsa`, `testdata/run/21.10-rsa`, `testdata/run/21.12-x509`, `testdata/run/21.13-crypto` | as native | `std/crypto/rsa`, `testdata/run/21.10-rsa`, `testdata/run/21.12-x509`, `testdata/run/21.13-crypto` |
| VL-0065 | 17.1 | both |  | `std/crypto/tls`, `testdata/run/22.1-names` | as native | `std/crypto/tls`, `testdata/run/22.1-names` |
| VL-0066 | 17.1 | both |  | `std/container/heap`, `testdata/run/11.23-heap` | as native | `std/container/heap`, `testdata/run/11.23-heap` |
| VL-0067 | 17.1 | both |  | `std/container/list`, `testdata/run/11.23-list` | as native | `std/container/list`, `testdata/run/11.23-list` |
| VL-0068 | 17.1 | both |  | `std/container/ring`, `testdata/run/11.23-ring` | as native | `std/container/ring`, `testdata/run/11.23-ring` |
| VL-0069 | 17.1 | both |  | `std/hash`, `testdata/run/11.24-hash`, `testdata/run/21.2-hashes`, `testdata/run/21.3-mac` | as native | `std/hash`, `testdata/run/11.24-hash`, `testdata/run/21.2-hashes`, `testdata/run/21.3-mac` |
| VL-0070 | 17.1 | both |  | `std/hash/crc32`, `testdata/run/11.24-hash`, `testdata/run/11.24-no-memory` | as native | `std/hash/crc32`, `testdata/run/11.24-hash`, `testdata/run/11.24-no-memory` |
| VL-0071 | 17.1 | both |  | `std/hash/crc64`, `testdata/run/11.24-hash`, `testdata/run/11.24-no-memory` | as native | `std/hash/crc64`, `testdata/run/11.24-hash`, `testdata/run/11.24-no-memory` |
| VL-0072 | 17.1 | both |  | `std/hash/adler32`, `testdata/run/11.24-hash`, `testdata/run/11.24-no-memory` | as native | `std/hash/adler32`, `testdata/run/11.24-hash`, `testdata/run/11.24-no-memory` |
| VL-0073 | 17.1 | both |  | `std/hash/fnv`, `testdata/run/11.24-hash`, `testdata/run/11.24-no-memory` | as native | `std/hash/fnv`, `testdata/run/11.24-hash`, `testdata/run/11.24-no-memory` |
| VL-0074 | 17.1 | both |  | `std/encoding/binary`, `testdata/run/11.25-binary`, `testdata/run/11.25-panic-get`, `testdata/run/11.25-panic-put`, `testdata/run/11.25-panic-unexported`, `testdata/run/38.4-binary-embedded-panic` | as native | `std/encoding/binary`, `testdata/run/11.25-binary`, `testdata/run/11.25-panic-get`, `testdata/run/11.25-panic-put`, `testdata/run/11.25-panic-unexported`, `testdata/run/38.4-binary-embedded-panic` |
| VL-0075 | 17.1 | both |  | `std/encoding/hex`, `testdata/run/11.26-decode-all`, `testdata/run/11.26-encodings`, `testdata/run/21.12-x509` | as native | `std/encoding/hex`, `testdata/run/11.26-decode-all`, `testdata/run/11.26-encodings`, `testdata/run/21.12-x509` |
| VL-0076 | 17.1 | both |  | `std/encoding/csv`, `testdata/run/19.2-csv` | as native | `std/encoding/csv`, `testdata/run/19.2-csv` |
| VL-0077 | 17.1 | both |  | `std/encoding/base64`, `testdata/run/11.26-base64-alphabet-length`, `testdata/run/11.26-base64-alphabet-newline`, `testdata/run/11.26-base64-alphabet-twice`, `testdata/run/11.26-base64-padding-in-alphabet`, `testdata/run/11.26-base64-padding-invalid`, `testdata/run/11.26-decode-all`, `testdata/run/11.26-encodings`, `testdata/run/21.12-x509` | as native | `std/encoding/base64`, `testdata/run/11.26-base64-alphabet-length`, `testdata/run/11.26-base64-alphabet-newline`, `testdata/run/11.26-base64-alphabet-twice`, `testdata/run/11.26-base64-padding-in-alphabet`, `testdata/run/11.26-base64-padding-invalid`, `testdata/run/11.26-decode-all`, `testdata/run/11.26-encodings`, `testdata/run/21.12-x509` |
| VL-0078 | 17.1 | both |  | `std/encoding/base32`, `testdata/run/11.26-base32-alphabet-length`, `testdata/run/11.26-base32-alphabet-newline`, `testdata/run/11.26-base32-alphabet-twice`, `testdata/run/11.26-base32-padding-in-alphabet`, `testdata/run/11.26-base32-padding-invalid`, `testdata/run/11.26-decode-all`, `testdata/run/11.26-encodings` | as native | `std/encoding/base32`, `testdata/run/11.26-base32-alphabet-length`, `testdata/run/11.26-base32-alphabet-newline`, `testdata/run/11.26-base32-alphabet-twice`, `testdata/run/11.26-base32-padding-in-alphabet`, `testdata/run/11.26-base32-padding-invalid`, `testdata/run/11.26-decode-all`, `testdata/run/11.26-encodings` |
| VL-0079 | 17.1 | both |  | `std/internal/byteorder` | as native | `std/internal/byteorder` |
| VL-0080 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VL-0081 | 17.1 | both |  | `std/cmp` | as native | `std/cmp` |
| VL-0082 | 17.1 | both |  | `std/slices`, `testdata/run/11.7-concat-large`, `testdata/run/11.7-delete-beyond`, `testdata/run/11.7-delete-negative`, `testdata/run/11.7-delete-order`, `testdata/run/11.7-grow-negative`, `testdata/run/11.7-insert-beyond`, `testdata/run/11.7-insert-negative`, `testdata/run/11.7-max-empty`, `testdata/run/11.7-maxfunc-empty`, `testdata/run/11.7-min-empty`, `testdata/run/11.7-minfunc-empty`, `testdata/run/11.7-repeat-negative`, `testdata/run/11.7-repeat-overflow`, `testdata/run/11.7-replace-beyond`, `testdata/run/11.7-replace-negative`, `testdata/run/11.7-replace-order`, `testdata/run/25.7-slices-types` | as native | `std/slices`, `testdata/run/11.7-concat-large`, `testdata/run/11.7-delete-beyond`, `testdata/run/11.7-delete-negative`, `testdata/run/11.7-delete-order`, `testdata/run/11.7-grow-negative`, `testdata/run/11.7-insert-beyond`, `testdata/run/11.7-insert-negative`, `testdata/run/11.7-max-empty`, `testdata/run/11.7-maxfunc-empty`, `testdata/run/11.7-min-empty`, `testdata/run/11.7-minfunc-empty`, `testdata/run/11.7-repeat-negative`, `testdata/run/11.7-repeat-overflow`, `testdata/run/11.7-replace-beyond`, `testdata/run/11.7-replace-negative`, `testdata/run/11.7-replace-order`, `testdata/run/25.7-slices-types` |
| VL-0083 | 17.1 | both |  | `std/maps`, `testdata/run/11.8-copy-nil` | as native | `std/maps`, `testdata/run/11.8-copy-nil` |
| VL-0084 | 17.1 | both |  | `std/strconv`, `testdata/run/11.27-config`, `testdata/run/11.27-table`, `testdata/run/11.9-format-base`, `testdata/run/11.9-format-bitsize`, `testdata/run/11.9-strconv`, `testdata/run/39.3-format-complex-bitsize` | as native | `std/strconv`, `testdata/run/11.27-config`, `testdata/run/11.27-table`, `testdata/run/11.9-format-base`, `testdata/run/11.9-format-bitsize`, `testdata/run/11.9-strconv`, `testdata/run/39.3-format-complex-bitsize` |
| VL-0085 | 17.1 | both |  | `std/io` | as native | `std/io` |
| VL-0086 | 17.1 | both |  | `std/bytes`, `testdata/run/11.11-buffer-grow`, `testdata/run/11.11-buffer-negative-read`, `testdata/run/11.11-buffer-too-large`, `testdata/run/11.11-buffer-truncate`, `testdata/run/11.11-bytes`, `testdata/run/11.11-repeat-negative`, `testdata/run/11.11-repeat-overflow` | as native | `std/bytes`, `testdata/run/11.11-buffer-grow`, `testdata/run/11.11-buffer-negative-read`, `testdata/run/11.11-buffer-too-large`, `testdata/run/11.11-buffer-truncate`, `testdata/run/11.11-bytes`, `testdata/run/11.11-repeat-negative`, `testdata/run/11.11-repeat-overflow` |
| VL-0087 | 17.1 | both |  | `std/strings`, `testdata/run/11.12-builder-copy`, `testdata/run/11.12-builder-grow`, `testdata/run/11.12-repeat-negative`, `testdata/run/11.12-repeat-overflow`, `testdata/run/11.12-strings`, `testdata/run/19.14-leftovers` | as native | `std/strings`, `testdata/run/11.12-builder-copy`, `testdata/run/11.12-builder-grow`, `testdata/run/11.12-repeat-negative`, `testdata/run/11.12-repeat-overflow`, `testdata/run/11.12-strings`, `testdata/run/19.14-leftovers` |
| VL-0088 | 17.1 | both |  | `std/sort`, `testdata/run/11.13-sort`, `testdata/run/11.27-words` | as native | `std/sort`, `testdata/run/11.13-sort`, `testdata/run/11.27-words` |
| VL-0089 | 17.1 | both |  | `std/bufio`, `testdata/run/11.14-buffer-after-scan`, `testdata/run/11.14-bufio`, `testdata/run/11.14-negative-read`, `testdata/run/11.14-scan-empty-tokens`, `testdata/run/11.14-split-after-scan`, `testdata/run/11.27-config`, `testdata/run/11.27-words` | as native | `std/bufio`, `testdata/run/11.14-buffer-after-scan`, `testdata/run/11.14-bufio`, `testdata/run/11.14-negative-read`, `testdata/run/11.14-scan-empty-tokens`, `testdata/run/11.14-split-after-scan`, `testdata/run/11.27-config`, `testdata/run/11.27-words` |
| VL-0090 | 17.1 | both |  | `std/os`, `testdata/run/11.15-exit`, `testdata/run/11.15-os`, `testdata/run/19.14-leftovers`, `testdata/run/41.10-root` | as native | `std/os`, `testdata/run/11.15-exit`, `testdata/run/11.15-os`, `testdata/run/19.14-leftovers`, `testdata/run/41.10-root` |
| VL-0091 | 17.1 | both |  | `std/path`, `testdata/run/11.16-path` | as native | `std/path`, `testdata/run/11.16-path` |
| VL-0092 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VL-0093 | 17.1 | both |  | `std/path/filepath`, `testdata/run/11.16-path` | as native | `std/path/filepath`, `testdata/run/11.16-path` |
| VL-0094 | 17.1 | both |  | `std/os/exec`, `testdata/run/19.11-exec` | as native | `std/os/exec`, `testdata/run/19.11-exec` |
| VL-0095 | 17.1 | both |  | `std/io/fs`, `testdata/run/19.10-fs` | as native | `std/io/fs`, `testdata/run/19.10-fs` |
| VL-0096 | 17.1 | both |  | `std/testing/fstest`, `testdata/run/19.10-fs` | as native | `std/testing/fstest`, `testdata/run/19.10-fs` |
| VL-0097 | 17.1 | both |  | `std/time`, `testdata/run/11.17-ticker-reset-zero`, `testdata/run/11.17-ticker-zero`, `testdata/run/11.17-time`, `testdata/run/11.17-zero-timer-reset`, `testdata/run/11.17-zero-timer-stop` | as native | `std/time`, `testdata/run/11.17-ticker-reset-zero`, `testdata/run/11.17-ticker-zero`, `testdata/run/11.17-time`, `testdata/run/11.17-zero-timer-reset`, `testdata/run/11.17-zero-timer-stop` |
| VL-0098 | 17.1 | both |  | `std/internal/fmtsort` | as native | `std/internal/fmtsort` |
| VL-0099 | 17.1 | both |  | `std/fmt`, `testdata/run/11.18-fmt`, `testdata/run/11.19-scan`, `testdata/run/11.27-table`, `testdata/run/53.9-fmt-constant-text` | as native | `std/fmt`, `testdata/run/11.18-fmt`, `testdata/run/11.19-scan`, `testdata/run/11.27-table`, `testdata/run/53.9-fmt-constant-text` |
| VL-0100 | 17.1 | both |  | `std/log`, `testdata/run/11.20-fatal`, `testdata/run/11.20-fatalf`, `testdata/run/11.20-fatalln`, `testdata/run/11.20-log`, `testdata/run/11.20-panic`, `testdata/run/11.20-panicf`, `testdata/run/11.20-panicln` | as native | `std/log`, `testdata/run/11.20-fatal`, `testdata/run/11.20-fatalf`, `testdata/run/11.20-fatalln`, `testdata/run/11.20-log`, `testdata/run/11.20-panic`, `testdata/run/11.20-panicf`, `testdata/run/11.20-panicln` |
| VL-0101 | 17.1 | both |  | `std/flag`, `testdata/run/11.21-after-set`, `testdata/run/11.21-exit-defined`, `testdata/run/11.21-exit-h`, `testdata/run/11.21-exit-help`, `testdata/run/11.21-exit-undefined`, `testdata/run/11.21-flag`, `testdata/run/11.21-invalid-dash`, `testdata/run/11.21-invalid-equals`, `testdata/run/11.21-panic-parse`, `testdata/run/11.21-redefined`, `testdata/run/11.21-redefined-named`, `testdata/run/11.27-config` | as native | `std/flag`, `testdata/run/11.21-after-set`, `testdata/run/11.21-exit-defined`, `testdata/run/11.21-exit-h`, `testdata/run/11.21-exit-help`, `testdata/run/11.21-exit-undefined`, `testdata/run/11.21-flag`, `testdata/run/11.21-invalid-dash`, `testdata/run/11.21-invalid-equals`, `testdata/run/11.21-panic-parse`, `testdata/run/11.21-redefined`, `testdata/run/11.21-redefined-named`, `testdata/run/11.27-config` |
| VL-0102 | 17.1 | both |  | `std/text/tabwriter`, `testdata/run/19.12-tabwriter` | as native | `std/text/tabwriter`, `testdata/run/19.12-tabwriter` |
| VL-0103 | 17.1 | both |  | `std/regexp`, `testdata/run/19.4-panic-must-compile`, `testdata/run/19.4-regexp` | as native | `std/regexp`, `testdata/run/19.4-panic-must-compile`, `testdata/run/19.4-regexp` |
| VL-0104 | 17.1 | both |  | `std/net`, `testdata/run/20.5-echo`, `testdata/run/20.6-sockets`, `testdata/run/20.7-names` | as native | `std/net`, `testdata/run/20.5-echo`, `testdata/run/20.6-sockets`, `testdata/run/20.7-names` |
| VL-0105 | 17.1 | both |  | `std/net/netip`, `testdata/run/20.3-netip`, `testdata/run/20.3-panic-as4-ipv6`, `testdata/run/20.3-panic-as4-zero`, `testdata/run/20.3-panic-must-parse` | as native | `std/net/netip`, `testdata/run/20.3-netip`, `testdata/run/20.3-panic-as4-ipv6`, `testdata/run/20.3-panic-as4-zero`, `testdata/run/20.3-panic-must-parse` |
| VL-0106 | 17.1 | both |  | `std/net/url`, `testdata/run/20.8-panic-unmarshal`, `testdata/run/20.8-url` | as native | `std/net/url`, `testdata/run/20.8-panic-unmarshal`, `testdata/run/20.8-url` |
| VL-0107 | 17.1 | both |  | `std/net/textproto`, `testdata/run/20.9-panic-pipeline`, `testdata/run/20.9-textproto` | as native | `std/net/textproto`, `testdata/run/20.9-panic-pipeline`, `testdata/run/20.9-textproto` |
| VL-0108 | 17.1 | both |  | `std/net/http`, `testdata/run/22.6-messages` | as native | `std/net/http`, `testdata/run/22.6-messages` |
| VL-0109 | 17.1 | both |  | `std/net/http/httptest` | as native | `std/net/http/httptest` |
| VL-0110 | 17.1 | both |  | `std/net/http/httputil` | as native | `std/net/http/httputil` |
| VL-0111 | 17.1 | both |  | `std/net/http/httptrace` | as native | `std/net/http/httptrace` |
| VL-0112 | 17.1 | both |  | `std/net/http/internal/testcert` | as native | `std/net/http/internal/testcert` |
| VL-0113 | 17.1 | both |  | `std/net/http/internal` | as native | `std/net/http/internal` |
| VL-0114 | 17.1 | both |  | `std/net/http/internal/http2` | as native | `std/net/http/internal/http2` |
| VL-0115 | 17.1 | both |  | `std/net/http/internal/httpsfv` | as native | `std/net/http/internal/httpsfv` |
| VL-0116 | 17.1 | both |  | `std/net/http/internal/httpcommon` | as native | `std/net/http/internal/httpcommon` |
| VL-0117 | 17.1 | both |  | `std/net/http/internal/ascii` | as native | `std/net/http/internal/ascii` |
| VL-0118 | 17.1 | both |  | `std/internal/httpguts` | as native | `std/internal/httpguts` |
| VL-0119 | 17.1 | both |  | `std/internal/httpproxy` | as native | `std/internal/httpproxy` |
| VL-0120 | 17.1 | both |  | `std/internal/idna` | as native | `std/internal/idna` |
| VL-0121 | 17.1 | both |  | `std/internal/hpack` | as native | `std/internal/hpack` |
| VL-0122 | 17.1 | both |  | `std/mime`, `testdata/run/20.9-mime` | as native | `std/mime`, `testdata/run/20.9-mime` |
| VL-0123 | 17.1 | both |  | `std/mime/quotedprintable`, `testdata/run/20.9-mime` | as native | `std/mime/quotedprintable`, `testdata/run/20.9-mime` |
| VL-0124 | 17.1 | both |  | `std/mime/multipart`, `testdata/run/20.9-mime` | as native | `std/mime/multipart`, `testdata/run/20.9-mime` |
| VL-0125 | 17.1 | both |  | `std/html`, `testdata/run/23.2-html` | as native | `std/html`, `testdata/run/23.2-html` |
| VL-0126 | 17.1 | both |  | `std/regexp/syntax`, `testdata/run/19.3-regexp-syntax` | as native | `std/regexp/syntax`, `testdata/run/19.3-regexp-syntax` |
| VL-0127 | 17.1 | both |  | `std/encoding` | as native | `std/encoding` |
| VL-0128 | 17.1 | both |  | `std/encoding/json`, `testdata/run/10.4-json`, `testdata/run/19.1-marshaler`, `testdata/run/19.1-stream`, `testdata/run/38.3-free-hidden` | as native | `std/encoding/json`, `testdata/run/10.4-json`, `testdata/run/19.1-marshaler`, `testdata/run/19.1-stream`, `testdata/run/38.3-free-hidden` |
| VL-0129 | 17.1 | both |  | `std/log/slog`, `testdata/run/23.1-slog` | as native | `std/log/slog`, `testdata/run/23.1-slog` |
| VL-0130 | 17.1 | both |  | `std/testing/slogtest` | as native | `std/testing/slogtest` |
| VL-0131 | 17.1 | both |  | `std/compress/flate` | as native | `std/compress/flate` |
| VL-0132 | 17.1 | both |  | `std/compress/gzip` | as native | `std/compress/gzip` |
| VL-0133 | 17.1 | both |  | `std/compress/zlib` | as native | `std/compress/zlib` |
| VL-0134 | 17.1 | both |  | `std/compress/bzip2` | as native | `std/compress/bzip2` |
| VL-0135 | 17.1 | both |  | `std/compress/lzw` | as native | `std/compress/lzw` |
| VL-0136 | 17.1 | both |  | `std/archive/tar` | as native | `std/archive/tar` |
| VL-0137 | 17.1 | both |  | `std/archive/zip` | as native | `std/archive/zip` |
| VL-0138 | 17.1 | both |  | `std/database/sql`, `testdata/run/23.3-driver`, `testdata/run/23.3-panic-register` | as native | `std/database/sql`, `testdata/run/23.3-driver`, `testdata/run/23.3-panic-register` |
| VL-0139 | 17.1 | both |  | `std/database/sql/driver`, `testdata/run/23.3-driver`, `testdata/run/23.3-panic-value` | as native | `std/database/sql/driver`, `testdata/run/23.3-driver`, `testdata/run/23.3-panic-value` |
| VL-0140 | 17.1 | both |  | `std/reflect`, `testdata/run/40.2-reflect-types`, `testdata/run/40.3-zero-value`, `testdata/run/40.4-append-wrong-type`, `testdata/run/40.4-convert-panic`, `testdata/run/40.4-explicit-type-argument`, `testdata/run/40.4-make-slice-overflow`, `testdata/run/40.4-nil-map`, `testdata/run/40.4-set-wrong-type`, `testdata/run/40.4-slice-bounds`, `testdata/run/40.4-wrong-kind`, `testdata/run/40.4-zero-value`, `testdata/run/40.5-callslice-non-variadic`, `testdata/run/40.5-method-index`, `testdata/run/40.5-nil-func`, `testdata/run/40.5-nil-interface-method`, `testdata/run/40.5-not-a-function`, `testdata/run/40.5-too-few-arguments`, `testdata/run/40.5-too-many-arguments`, `testdata/run/40.5-unexported-field`, `testdata/run/40.5-unexported-method`, `testdata/run/40.5-wrong-type`, `testdata/run/40.5-zero-value-argument`, `testdata/run/40.R-append-unexported`, `testdata/run/40.R-appendslice-unexported`, `testdata/run/40.R-call-unexported-argument`, `testdata/run/40.R-method-func-append`, `testdata/run/40.R-method-func-call-argument`, `testdata/run/40.R-method-func-convert`, `testdata/run/40.R-method-func-interface`, `testdata/run/40.R-method-func-set`, `testdata/run/40.R-method-func-setmapindex`, `testdata/run/40.R-method-func-typeassert`, `testdata/run/40.R-method-value-set`, `testdata/run/40.R-method-value-set-type` | as native | `std/reflect`, `testdata/run/40.2-reflect-types`, `testdata/run/40.3-zero-value`, `testdata/run/40.4-append-wrong-type`, `testdata/run/40.4-convert-panic`, `testdata/run/40.4-explicit-type-argument`, `testdata/run/40.4-make-slice-overflow`, `testdata/run/40.4-nil-map`, `testdata/run/40.4-set-wrong-type`, `testdata/run/40.4-slice-bounds`, `testdata/run/40.4-wrong-kind`, `testdata/run/40.4-zero-value`, `testdata/run/40.5-callslice-non-variadic`, `testdata/run/40.5-method-index`, `testdata/run/40.5-nil-func`, `testdata/run/40.5-nil-interface-method`, `testdata/run/40.5-not-a-function`, `testdata/run/40.5-too-few-arguments`, `testdata/run/40.5-too-many-arguments`, `testdata/run/40.5-unexported-field`, `testdata/run/40.5-unexported-method`, `testdata/run/40.5-wrong-type`, `testdata/run/40.5-zero-value-argument`, `testdata/run/40.R-append-unexported`, `testdata/run/40.R-appendslice-unexported`, `testdata/run/40.R-call-unexported-argument`, `testdata/run/40.R-method-func-append`, `testdata/run/40.R-method-func-call-argument`, `testdata/run/40.R-method-func-convert`, `testdata/run/40.R-method-func-interface`, `testdata/run/40.R-method-func-set`, `testdata/run/40.R-method-func-setmapindex`, `testdata/run/40.R-method-func-typeassert`, `testdata/run/40.R-method-value-set`, `testdata/run/40.R-method-value-set-type` |
| VL-0141 | 17.1 | both |  | `std/testing/quick`, `testdata/run/40.6-quick-check`, `testdata/run/40.6-quick-generator` | as native | `std/testing/quick`, `testdata/run/40.6-quick-check`, `testdata/run/40.6-quick-generator` |
| VL-0142 | 17.1 | both |  | `std/text/template` | as native | `std/text/template` |
| VL-0143 | 17.1 | both |  | `std/text/template/parse` | as native | `std/text/template/parse` |
| VL-0144 | 17.1 | both |  | `std/html/template` | as native | `std/html/template` |
| VL-0145 | 17.1 | both |  | `std/encoding/xml` | as native | `std/encoding/xml` |
| VL-0146 | 17.1 | both |  | `std/image`, `testdata/run/41.4-newnycbcra-overflow`, `testdata/run/41.4-newxxx-negative-size`, `testdata/run/41.4-newxxx-overflow`, `testdata/run/41.4-newycbcr-negative-size` | as native | `std/image`, `testdata/run/41.4-newnycbcra-overflow`, `testdata/run/41.4-newxxx-negative-size`, `testdata/run/41.4-newxxx-overflow`, `testdata/run/41.4-newycbcr-negative-size` |
| VL-0147 | 17.1 | both |  | `std/image/color` | as native | `std/image/color` |
| VL-0148 | 17.1 | both |  | `std/image/color/palette` | as native | `std/image/color/palette` |
| VL-0149 | 17.1 | both |  | `std/image/draw` | as native | `std/image/draw` |
| VL-0150 | 17.1 | both |  | `std/image/gif` | as native | `std/image/gif` |
| VL-0151 | 17.1 | both |  | `std/image/internal/imageutil` | as native | `std/image/internal/imageutil` |
| VL-0152 | 17.1 | both |  | `std/image/jpeg` | as native | `std/image/jpeg` |
| VL-0153 | 17.1 | both |  | `std/image/png` | as native | `std/image/png` |
| VL-0154 | 17.1 | both |  | `std/os/signal`, `testdata/run/36.9-stacks` | as native | `std/os/signal`, `testdata/run/36.9-stacks` |
| VL-0155 | 17.1 | both |  | `std/net/http/cookiejar` | as native | `std/net/http/cookiejar` |
| VL-0156 | 25 | both |  | `std/vare/token` | as native | `std/vare/token` |
| VL-0157 | 25 | both |  | `std/vare/scanner` | as native | `std/vare/scanner` |
| VL-0158 | 25 | both |  | `std/vare/ast` | as native | `std/vare/ast` |
| VL-0159 | 25 | both |  | `std/vare/parser`, `testdata/run/42.2-oom` | as native | `std/vare/parser`, `testdata/run/42.2-oom` |
| VL-0160 | 25 | both |  | `std/vare/printer`, `testdata/run/42.3-oom` | as native | `std/vare/printer`, `testdata/run/42.3-oom` |
| VL-0161 | 25 | both |  | `std/vare/load` | as native | `std/vare/load` |
| VL-0162 | 25 | both |  | `std/vare/routes` | as native | `std/vare/routes` |
| VL-0163 | 25.3 | both |  | `std/vare/doc` | as native | `std/vare/doc` |
| VL-0164 | 25 | both |  | `std/vare/types` | as native | `std/vare/types` |
| VL-0165 | 25.7 | both |  | `std/vare/mod` | as native | `std/vare/mod` |
| VR-0001 | 4.1 | front | `internal/source.TestReadFile` |  |  |  |
| VR-0002 | 4.1 | front | `internal/build.TestParsePackage` |  |  |  |
| VR-0003 | 4.1 | front | `testdata/errors/2.1-package` |  |  |  |
| VR-0004 | 4.1 | front | `testdata/errors/2.1-package` |  |  |  |
| VR-0005 | 4.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0006 | 4.1 | front | `std/vare/load.TestFindModuleInvalidPath` |  |  |  |
| VR-0007 | 4.1 | front | `testdata/errors/3.3-cycle`, `testdata/errors/3.3-imports` |  |  |  |
| VR-0008 | 4.1 | front | `internal/mod.TestParseModFile` |  |  |  |
| VR-0009 | 4.1 | front | `internal/mod.TestParseModFileErrors` |  |  |  |
| VR-0010 | 4.1 | front | `internal/build.TestDepsReplace` |  |  |  |
| VR-0011 | 4.1 | front | `internal/mod.TestModFileFormat` |  |  |  |
| VR-0012 | 4.1 | front | `internal/mod.TestParseModFileErrors` |  |  |  |
| VR-0013 | 4.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0014 | 4.1 | front | `internal/mod.TestIsVersion` |  |  |  |
| VR-0015 | 4.1 | front | `internal/mod.TestCompareVersions`, `std/vare/mod.TestCompareVersions` |  |  |  |
| VR-0016 | 4.1 | front | `testdata/errors/3.3-imports` |  |  |  |
| VR-0017 | 4.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0018 | 4.1 | front | `internal/build.TestAssemblyMistakes` |  |  |  |
| VR-0019 | 4.1 | front | `internal/build.TestLoadStd`, `internal/build.TestTargetFiles` |  |  |  |
| VR-0020 | 4.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0021 | 4.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0022 | 4.1 | front | `internal/build.TestFreestandingTwice`, `internal/build.TestTargetFiles` |  |  |  |
| VR-0023 | 4.1 | front | `internal/build.TestAssemblyMistakes`, `internal/build.TestOtherProcessor`, `internal/build.TestTargetFiles` |  |  |  |
| VR-0024 | 4.1 | front | `testdata/errors/3.3-internal` |  |  |  |
| VR-0025 | 4.1 | front | `testdata/errors/3.3-internal` |  |  |  |
| VR-0026 | 4.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0027 | 4.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0028 | 4.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0029 | 4.2 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0030 | 4.2 | front | `testdata/errors/27.6-no-threads.vare` |  |  |  |
| VR-0031 | 4.3 | front | `testdata/errors/2.5-notyet-calls.vare`, `testdata/errors/2.5-notyet-statements.vare` |  |  |  |
| VR-0032 | 4.3 | front | `internal/token.TestLookupIdentifiers`, `std/vare/token.TestLookupIdentifiers` |  |  |  |
| VR-0033 | 4.4 | front | `internal/types.TestUniverse` |  |  |  |
| VR-0034 | 4.4 | front | `internal/types.TestIota` |  |  |  |
| VR-0035 | 4.4 | front | `testdata/errors/2.4-builtins.vare`, `testdata/errors/3.4-builtins.vare` |  |  |  |
| VR-0036 | 4.4 | front | `testdata/errors/37.1-go-builtins.vare`, `testdata/errors/37.1-minmax.vare` |  |  |  |
| VR-0037 | 4.4 | both |  | `testdata/run/37.1-minmax`, `testdata/run/39.R-complex-spread` | as native | `testdata/run/37.1-minmax`, `testdata/run/39.R-complex-spread` |
| VR-0038 | 4.4 | front | `testdata/errors/2.1-decls.vare`, `testdata/errors/2.2-constants.vare`, `testdata/errors/39.1-complex-operators.vare` |  |  |  |
| VR-0039 | 4.4 | both |  | `testdata/run/37.1-constants`, `testdata/run/37.1-minmax` | as native | `testdata/run/37.1-constants`, `testdata/run/37.1-minmax` |
| VR-0040 | 4.4 | both |  | `testdata/run/37.1-constants`, `testdata/run/37.1-minmax` | as native | `testdata/run/37.1-constants`, `testdata/run/37.1-minmax` |
| VR-0041 | 4.4 | front | `testdata/errors/37.1-clear.vare`, `testdata/errors/37.1-go-builtins.vare` |  |  |  |
| VR-0042 | 4.4 | both |  | `testdata/run/14.3-memory`, `testdata/run/37.1-clear` | as native | `testdata/run/14.3-memory`, `testdata/run/37.1-clear` |
| VR-0043 | 4.4 | both |  | `testdata/run/37.1-clear` | as native | `testdata/run/37.1-clear` |
| VR-0044 | 4.4 | both |  | `testdata/run/37.1-clear` | as native | `testdata/run/37.1-clear` |
| VR-0045 | 4.4 | both |  | `testdata/run/37.1-clear` | as native | `testdata/run/37.1-clear` |
| VR-0046 | 4.4 | both |  | `testdata/run/11.9-println-floats`, `testdata/run/3.4-print-kinds`, `testdata/run/6.4-println` | as native | `testdata/run/11.9-println-floats`, `testdata/run/3.4-print-kinds`, `testdata/run/6.4-println` |
| VR-0047 | 4.4 | both |  | `testdata/run/11.9-println-floats`, `testdata/run/3.4-hello`, `testdata/run/3.4-print-kinds`, `testdata/run/6.4-println` | as native | `testdata/run/11.9-println-floats`, `testdata/run/3.4-hello`, `testdata/run/3.4-print-kinds`, `testdata/run/6.4-println` |
| VR-0048 | 4.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0049 | 4.4 | both |  | `testdata/run/39.2-complex-print` | as native | `testdata/run/39.2-complex-print` |
| VR-0050 | 4.4 | both |  | `testdata/run/11.9-println-floats`, `testdata/run/3.4-print-kinds` | as native | `testdata/run/11.9-println-floats`, `testdata/run/3.4-print-kinds` |
| VR-0051 | 4.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0052 | 4.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0053 | 4.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0054 | 4.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0055 | 4.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0056 | 4.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0057 | 4.5 | both |  | open: waits for M46 (WebAssembly) | as native | open: waits for M46 (WebAssembly) |
| VR-0058 | 4.5 | both |  | `testdata/run/12.1-link` | as native | `testdata/run/12.1-link` |
| VR-0059 | 4.5 | front | `testdata/errors/12.1-include.vare`, `testdata/errors/12.1-noinclude.vare` |  |  |  |
| VR-0060 | 4.5 | front | `internal/build.TestFreestandingMistakes` |  |  |  |
| VR-0061 | 4.5 | both |  | `std/reflect.TestPackedFields` | as native | `std/reflect.TestPackedFields` |
| VR-0062 | 4.5 | both |  | `std/vare/types.TestNoStepDirective` | as native | `std/vare/types.TestNoStepDirective` |
| VR-0063 | 4.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0064 | 4.5 | both |  | `testdata/run/8.1-caller` | as native | `testdata/run/8.1-caller` |
| VR-0065 | 4.5 | front | `testdata/errors/31.2-startup-directive.vare`, `testdata/errors/31.4-directive`, `testdata/errors/31.5-directive.vare` |  |  |  |
| VR-0066 | 4.5 | front | open: waits for steps 31.5 to 31.7 (the stack and the file for timing tools) |  |  |  |
| VR-0067 | 4.5 | both |  | open: waits for step 31.4 (the panic handler) | as native | open: waits for step 31.4 (the panic handler) |
| VR-0068 | 4.5 | both |  | open: waits for step 31.4 (the panic handler) | as native | open: waits for step 31.4 (the panic handler) |
| VR-0069 | 4.5 | both |  | `testdata/run/11.20-fatal`, `testdata/run/11.20-fatalf`, `testdata/run/11.20-fatalln`, `testdata/run/11.20-log`, `testdata/run/11.20-panic`, `testdata/run/11.20-panicf`, `testdata/run/11.20-panicln`, `testdata/run/8.1-caller` | as native | `testdata/run/11.20-fatal`, `testdata/run/11.20-fatalf`, `testdata/run/11.20-fatalln`, `testdata/run/11.20-log`, `testdata/run/11.20-panic`, `testdata/run/11.20-panicf`, `testdata/run/11.20-panicln`, `testdata/run/8.1-caller` |
| VR-0070 | 4.5 | both |  | `testdata/run/8.1-caller` | as native | `testdata/run/8.1-caller` |
| VR-0071 | 4.5 | both |  | `testdata/run/8.1-caller` | as native | `testdata/run/8.1-caller` |
| VR-0072 | 4.5 | both |  | `testdata/run/8.1-caller` | as native | `testdata/run/8.1-caller` |
| VR-0073 | 4.5 | both |  | `testdata/run/8.1-caller` | as native | `testdata/run/8.1-caller` |
| VR-0074 | 4.5 | both |  | `testdata/run/22.8-caller-func` | as native | `testdata/run/22.8-caller-func` |
| VR-0075 | 4.5 | both |  | `testdata/run/23.1-slog` | as native | `testdata/run/23.1-slog` |
| VR-0076 | 5 | both |  | `std/math/bits.TestUintSize` | as native | `std/math/bits.TestUintSize` |
| VR-0077 | 5 | both |  | `testdata/run/3.5-wrap` | as native | `testdata/run/3.5-wrap` |
| VR-0078 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0079 | 5 | both |  | `testdata/run/4.6-strings` | as native | `testdata/run/4.6-strings` |
| VR-0080 | 5 | front | `testdata/errors/2.2-operators.vare` |  |  |  |
| VR-0081 | 5 | both |  | `testdata/run/4.6-strings` | as native | `testdata/run/4.6-strings` |
| VR-0082 | 5 | front | `testdata/errors/2.5-more.vare`, `testdata/errors/4.6-strings.vare` |  |  |  |
| VR-0083 | 5 | both |  | `testdata/run/4.6-panic-index`, `testdata/run/4.6-panic-index-negative` | as native | `testdata/run/4.6-panic-index`, `testdata/run/4.6-panic-index-negative` |
| VR-0084 | 5 | both |  | `testdata/run/4.6-strings` | as native | `testdata/run/4.6-strings` |
| VR-0085 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0086 | 5 | both |  | `testdata/run/29.5-panic-constant-string`, `testdata/run/3.5-bounds`, `testdata/run/4.6-panic-slice-high`, `testdata/run/4.6-panic-slice-low`, `testdata/run/4.6-panic-slice-start` | as native | `testdata/run/29.5-panic-constant-string`, `testdata/run/3.5-bounds`, `testdata/run/4.6-panic-slice-high`, `testdata/run/4.6-panic-slice-low`, `testdata/run/4.6-panic-slice-start` |
| VR-0087 | 5 | front | `testdata/errors/2.4-arrays.vare`, `testdata/errors/4.6-strings.vare` |  |  |  |
| VR-0088 | 5 | both |  | `testdata/run/25.2-compare`, `testdata/run/4.6-strings` | as native | `testdata/run/25.2-compare`, `testdata/run/4.6-strings` |
| VR-0089 | 5 | both |  | `testdata/run/4.6-strings` | as native | `testdata/run/4.6-strings` |
| VR-0090 | 5 | both |  | `testdata/run/4.6-range` | as native | `testdata/run/4.6-range` |
| VR-0091 | 5 | both |  | `testdata/run/4.6-range` | as native | `testdata/run/4.6-range` |
| VR-0092 | 5 | front | `std/vare/types.TestBasicTypes` |  |  |  |
| VR-0093 | 5 | front | `testdata/errors/2.2-conversions.vare`, `testdata/errors/4.6-strings.vare` |  |  |  |
| VR-0094 | 5 | front | `testdata/errors/2.2-conversions.vare`, `testdata/errors/4.6-strings.vare` |  |  |  |
| VR-0095 | 5 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0096 | 5 | both |  | `testdata/run/5.7-structs` | as native | `testdata/run/5.7-structs` |
| VR-0097 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0098 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0099 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0100 | 5 | both |  | `testdata/run/5.3-dynamic` | as native | `testdata/run/5.3-dynamic` |
| VR-0101 | 5 | both |  | `testdata/run/5.3-dynamic` | as native | `testdata/run/5.3-dynamic` |
| VR-0102 | 5 | front | `testdata/errors/5.3-dynamic.vare` |  |  |  |
| VR-0103 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0104 | 5 | both |  | `testdata/run/5.3-dynamic`, `testdata/run/5.3-panic-append-nil-allocator` | as native | `testdata/run/5.3-dynamic`, `testdata/run/5.3-panic-append-nil-allocator` |
| VR-0105 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0106 | 5 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0107 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0108 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0109 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0110 | 5 | front | `testdata/errors/5.3-dynamic.vare` |  |  |  |
| VR-0111 | 5 | both |  | `testdata/run/5.3-dynamic` | as native | `testdata/run/5.3-dynamic` |
| VR-0112 | 5 | both |  | `testdata/run/5.3-dynamic` | as native | `testdata/run/5.3-dynamic` |
| VR-0113 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0114 | 5 | both |  | `testdata/run/5.3-panic-append` | as native | `testdata/run/5.3-panic-append` |
| VR-0115 | 5 | both |  | `testdata/run/3.5-bounds`, `testdata/run/3.5-index-slice`, `testdata/run/5.3-panic-index`, `testdata/run/5.3-panic-index-empty` | as native | `testdata/run/3.5-bounds`, `testdata/run/3.5-index-slice`, `testdata/run/5.3-panic-index`, `testdata/run/5.3-panic-index-empty` |
| VR-0116 | 5 | both |  | `testdata/run/14.3-memory`, `testdata/run/5.3-dynamic` | as native | `testdata/run/14.3-memory`, `testdata/run/5.3-dynamic` |
| VR-0117 | 5 | both |  | `testdata/run/5.3-panic-slice` | as native | `testdata/run/5.3-panic-slice` |
| VR-0118 | 5 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0119 | 5 | both |  | `testdata/run/5.3-panic-length` | as native | `testdata/run/5.3-panic-length` |
| VR-0120 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0121 | 5 | front | `testdata/errors/5.3-dynamic.vare` |  |  |  |
| VR-0122 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0123 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0124 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0125 | 5 | front | `testdata/errors/2.2-comparisons.vare`, `testdata/errors/5.3-dynamic.vare` |  |  |  |
| VR-0126 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0127 | 5 | both |  | `testdata/vtest/64.3-lifetimes.TestViewOfTheReceiver` | as native | `testdata/vtest/64.3-lifetimes.TestViewOfTheReceiver` |
| VR-0128 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0129 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0130 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0131 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0132 | 5 | both |  | `testdata/run/5.4-maps` | as native | `testdata/run/5.4-maps` |
| VR-0133 | 5 | both |  | `testdata/run/5.4-maps` | as native | `testdata/run/5.4-maps` |
| VR-0134 | 5 | front | `testdata/errors/5.4-maps.vare` |  |  |  |
| VR-0135 | 5 | both |  | `testdata/run/5.4-keys` | as native | `testdata/run/5.4-keys` |
| VR-0136 | 5 | both |  | `testdata/run/5.4-panic-unhashable`, `testdata/run/5.4-panic-unhashable-read` | as native | `testdata/run/5.4-panic-unhashable`, `testdata/run/5.4-panic-unhashable-read` |
| VR-0137 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0138 | 5 | both |  | `testdata/run/5.4-maps`, `testdata/run/5.4-panic-nil-allocator` | as native | `testdata/run/5.4-maps`, `testdata/run/5.4-panic-nil-allocator` |
| VR-0139 | 5 | both |  | `testdata/run/5.4-panic-nil-map` | as native | `testdata/run/5.4-panic-nil-map` |
| VR-0140 | 5 | both |  | `testdata/run/11.8-copy-nil`, `testdata/run/5.4-panic-nil-map`, `testdata/run/53.2-panic-add`, `testdata/run/53.2-panic-inc`, `testdata/run/53.2-panic-literal`, `testdata/run/53.2-panic-param`, `testdata/run/53.2-panic-receiver`, `testdata/run/53.2-range-panic` | as native | `testdata/run/11.8-copy-nil`, `testdata/run/5.4-panic-nil-map`, `testdata/run/53.2-panic-add`, `testdata/run/53.2-panic-inc`, `testdata/run/53.2-panic-literal`, `testdata/run/53.2-panic-param`, `testdata/run/53.2-panic-receiver`, `testdata/run/53.2-range-panic` |
| VR-0141 | 5 | both |  | `testdata/run/53.2-nil-map-param`, `testdata/run/53.2-panic-literal` | as native | `testdata/run/53.2-nil-map-param`, `testdata/run/53.2-panic-literal` |
| VR-0142 | 5 | both |  | `testdata/run/53.2-nil-map-param` | as native | `testdata/run/53.2-nil-map-param` |
| VR-0143 | 5 | both |  | `testdata/run/53.2-nil-map-param` | as native | `testdata/run/53.2-nil-map-param` |
| VR-0144 | 5 | both |  | `testdata/run/53.2-nil-map-param`, `testdata/run/53.2-panic-add`, `testdata/run/53.2-panic-inc`, `testdata/run/53.2-range-assign`, `testdata/run/53.2-range-panic` | as native | `testdata/run/53.2-nil-map-param`, `testdata/run/53.2-panic-add`, `testdata/run/53.2-panic-inc`, `testdata/run/53.2-range-assign`, `testdata/run/53.2-range-panic` |
| VR-0145 | 5 | front | `testdata/errors/2.2-comparisons.vare`, `testdata/errors/5.4-maps.vare` |  |  |  |
| VR-0146 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0147 | 5 | both |  | `testdata/run/5.4-panic-no-memory` | as native | `testdata/run/5.4-panic-no-memory` |
| VR-0148 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0149 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0150 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0151 | 5 | front | `testdata/errors/5.4-maps.vare` |  |  |  |
| VR-0152 | 5 | front | `testdata/errors/5.4-maps.vare` |  |  |  |
| VR-0153 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0154 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0155 | 5 | both |  | `testdata/run/5.4-order` | as native | `testdata/run/5.4-order` |
| VR-0156 | 5 | both |  | `testdata/run/5.4-order` | as native | `testdata/run/5.4-order` |
| VR-0157 | 5 | both |  | `testdata/run/21.13-map-seed` | as native | `testdata/run/21.13-map-seed` |
| VR-0158 | 5 | both |  | `testdata/run/5.4-keys` | as native | `testdata/run/5.4-keys` |
| VR-0159 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0160 | 5 | both |  | `testdata/run/5.4-order` | as native | `testdata/run/5.4-order` |
| VR-0161 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0162 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0163 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0164 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0165 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0166 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0167 | 5 | front | `testdata/errors/5.4-maps.vare` |  |  |  |
| VR-0168 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0169 | 5 | both |  | `testdata/run/20.2-layout`, `testdata/run/5.7-layout`, `testdata/run/5.7-structs` | as native | `testdata/run/20.2-layout`, `testdata/run/5.7-layout`, `testdata/run/5.7-structs` |
| VR-0170 | 5 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0171 | 5 | front | `testdata/errors/38.1-embedded.vare` |  |  |  |
| VR-0172 | 5 | front | `testdata/errors/38.1-embedded.vare` |  |  |  |
| VR-0173 | 5 | front | `testdata/errors/38.1-embedded.vare` |  |  |  |
| VR-0174 | 5 | front | `testdata/errors/38.1-embedded.vare` |  |  |  |
| VR-0175 | 5 | front | `std/vare/types.TestValidType` |  |  |  |
| VR-0176 | 5 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0177 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0178 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0179 | 5 | front | `testdata/errors/27.6-types.vare`, `testdata/errors/38.1-embedded.vare`, `testdata/errors/38.2-promoted.vare` |  |  |  |
| VR-0180 | 5 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0181 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0182 | 5 | front | `testdata/errors/38.1-embedded-pkg`, `testdata/errors/38.2-promoted-pkg` |  |  |  |
| VR-0183 | 5 | both |  | `testdata/run/21.3-pointer-constraint`, `testdata/run/38.2-promoted`, `testdata/run/4.1-methods`, `testdata/run/4.1-packages` | as native | `testdata/run/21.3-pointer-constraint`, `testdata/run/38.2-promoted`, `testdata/run/4.1-methods`, `testdata/run/4.1-packages` |
| VR-0184 | 5 | both |  | `testdata/run/38.2-promoted`, `testdata/run/4.1-methods` | as native | `testdata/run/38.2-promoted`, `testdata/run/4.1-methods` |
| VR-0185 | 5 | both |  | `testdata/run/38.2-expr-same-name`, `testdata/run/38.2-expr-two-packages` | as native | `testdata/run/38.2-expr-same-name`, `testdata/run/38.2-expr-two-packages` |
| VR-0186 | 5 | both |  | `testdata/run/38.2-expr-same-name` | as native | `testdata/run/38.2-expr-same-name` |
| VR-0187 | 5 | both |  | `testdata/run/38.2-promoted` | as native | `testdata/run/38.2-promoted` |
| VR-0188 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0189 | 5 | front | `testdata/errors/38.1-embedded.vare` |  |  |  |
| VR-0190 | 5 | both |  | `testdata/run/38.1-embedded` | as native | `testdata/run/38.1-embedded` |
| VR-0191 | 5 | both |  | `testdata/run/38.1-embedded` | as native | `testdata/run/38.1-embedded` |
| VR-0192 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0193 | 5 | front | `testdata/errors/5.7-structs.vare` |  |  |  |
| VR-0194 | 5 | front | `internal/types.TestEmbeddedFieldNames` |  |  |  |
| VR-0195 | 5 | front | `internal/types.TestEmbeddedFieldNames` |  |  |  |
| VR-0196 | 5 | both |  | `testdata/run/17.2-registers`, `testdata/run/3.4-unsafe`, `testdata/run/5.7-layout` | as native | `testdata/run/17.2-registers`, `testdata/run/3.4-unsafe`, `testdata/run/5.7-layout` |
| VR-0197 | 5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0198 | 5 | both |  | `testdata/run/5.7-layout`, `testdata/run/5.7-packed`, `testdata/run/5.7-packed-walk` | as native | `testdata/run/5.7-layout`, `testdata/run/5.7-packed`, `testdata/run/5.7-packed-walk` |
| VR-0199 | 5 | both |  | `testdata/run/40.R-packed-addr`, `testdata/run/5.7-packed`, `testdata/run/5.7-packed-walk` | as native | `testdata/run/40.R-packed-addr`, `testdata/run/5.7-packed`, `testdata/run/5.7-packed-walk` |
| VR-0200 | 5 | front | `testdata/errors/5.7-structs.vare` |  |  |  |
| VR-0201 | 5 | front | `testdata/errors/5.7-structs.vare` |  |  |  |
| VR-0202 | 5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0203 | 5 | front | `testdata/errors/5.7-structs.vare` |  |  |  |
| VR-0204 | 5 | front | `testdata/errors/2.1-types.vare`, `testdata/errors/2.4-structs.vare` |  |  |  |
| VR-0205 | 5 | front | `testdata/errors/2.2-assign.vare` |  |  |  |
| VR-0206 | 5 | front | `testdata/errors/2.2-conversions.vare` |  |  |  |
| VR-0207 | 5 | both |  | `testdata/run/11.23-literal-address` | as native | `testdata/run/11.23-literal-address` |
| VR-0208 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0209 | 5 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0210 | 5 | front | `testdata/errors/2.4-pointers.vare`, `testdata/errors/3.4-unsafe.vare` |  |  |  |
| VR-0211 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0212 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0213 | 5 | both |  | `testdata/run/4.2-packages` | as native | `testdata/run/4.2-packages` |
| VR-0214 | 5 | front | `std/vare/types.TestInterfaceMethods` |  |  |  |
| VR-0215 | 5 | both |  | `testdata/run/3.5-zero` | as native | `testdata/run/3.5-zero` |
| VR-0216 | 5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0217 | 5 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0218 | 5.1 | both |  | `testdata/run/4.2-interfaces` | as native | `testdata/run/4.2-interfaces` |
| VR-0219 | 5.1 | both |  | `testdata/run/4.2-interfaces` | as native | `testdata/run/4.2-interfaces` |
| VR-0220 | 5.1 | both |  | `testdata/run/4.2-hidden-copy`, `testdata/run/4.2-interfaces` | as native | `testdata/run/4.2-hidden-copy`, `testdata/run/4.2-interfaces` |
| VR-0221 | 5.1 | both |  | `testdata/run/4.2-hidden-copy` | as native | `testdata/run/4.2-hidden-copy` |
| VR-0222 | 5.1 | both |  | `testdata/run/4.2-hidden-copy` | as native | `testdata/run/4.2-hidden-copy` |
| VR-0223 | 5.1 | both |  | `testdata/run/4.2-hidden-copy` | as native | `testdata/run/4.2-hidden-copy` |
| VR-0224 | 5.1 | front | `testdata/errors/4.2-interfaces.vare` |  |  |  |
| VR-0225 | 5.1 | both |  | `testdata/run/4.2-hidden-copy` | as native | `testdata/run/4.2-hidden-copy` |
| VR-0226 | 5.1 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0227 | 5.1 | both |  | `testdata/run/38.2-panic-nil-embedded`, `testdata/run/38.2-panic-nil-embedded-itab`, `testdata/run/4.2-nil-call`, `testdata/run/4.5-panic-nil-method-value` | as native | `testdata/run/38.2-panic-nil-embedded`, `testdata/run/38.2-panic-nil-embedded-itab`, `testdata/run/4.2-nil-call`, `testdata/run/4.5-panic-nil-method-value` |
| VR-0228 | 5.1 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0229 | 5.1 | front | `testdata/errors/4.2-packages` |  |  |  |
| VR-0230 | 5.1 | front | `testdata/errors/4.2-interfaces.vare` |  |  |  |
| VR-0231 | 5.1 | both |  | `testdata/run/38.2-panic-nil-embedded`, `testdata/run/38.2-promoted` | as native | `testdata/run/38.2-panic-nil-embedded`, `testdata/run/38.2-promoted` |
| VR-0232 | 5.1 | both |  | `testdata/run/4.3-assertions` | as native | `testdata/run/4.3-assertions` |
| VR-0233 | 5.1 | front | `testdata/errors/4.2-interfaces.vare`, `testdata/errors/4.3-assertions.vare` |  |  |  |
| VR-0234 | 5.1 | both |  | `testdata/run/4.3-assertions` | as native | `testdata/run/4.3-assertions` |
| VR-0235 | 5.1 | both |  | `testdata/run/4.2-interfaces`, `testdata/run/4.3-assertions` | as native | `testdata/run/4.2-interfaces`, `testdata/run/4.3-assertions` |
| VR-0236 | 5.1 | both |  | `testdata/run/4.2-interfaces` | as native | `testdata/run/4.2-interfaces` |
| VR-0237 | 5.1 | both |  | `testdata/run/4.3-panic-assert-interface` | as native | `testdata/run/4.3-panic-assert-interface` |
| VR-0238 | 5.1 | both |  | `testdata/run/4.3-panic-assert-interface-nil`, `testdata/run/4.3-panic-assert-nil` | as native | `testdata/run/4.3-panic-assert-interface-nil`, `testdata/run/4.3-panic-assert-nil` |
| VR-0239 | 5.1 | both |  | `testdata/run/4.3-panic-assert`, `testdata/run/4.3-panic-assert-array`, `testdata/run/4.3-panic-assert-interface`, `testdata/run/4.3-panic-assert-nil`, `testdata/run/40.R-unexported-interface-name`, `testdata/run/6.4-panic-assert` | as native | `testdata/run/4.3-panic-assert`, `testdata/run/4.3-panic-assert-array`, `testdata/run/4.3-panic-assert-interface`, `testdata/run/4.3-panic-assert-nil`, `testdata/run/40.R-unexported-interface-name`, `testdata/run/6.4-panic-assert` |
| VR-0240 | 5.1 | front | `testdata/errors/4.3-assertions.vare` |  |  |  |
| VR-0241 | 5.1 | both |  | `testdata/run/4.3-type-switch` | as native | `testdata/run/4.3-type-switch` |
| VR-0242 | 5.1 | front | `testdata/errors/4.3-assertions.vare` |  |  |  |
| VR-0243 | 5.1 | front | `testdata/errors/2.3-statements.vare`, `testdata/errors/4.3-assertions.vare` |  |  |  |
| VR-0244 | 5.1 | both |  | `testdata/run/4.3-compare` | as native | `testdata/run/4.3-compare` |
| VR-0245 | 5.1 | both |  | `testdata/run/4.3-compare` | as native | `testdata/run/4.3-compare` |
| VR-0246 | 5.1 | both |  | `testdata/run/4.3-panic-compare-slice`, `testdata/run/4.3-panic-compare-struct` | as native | `testdata/run/4.3-panic-compare-slice`, `testdata/run/4.3-panic-compare-struct` |
| VR-0247 | 5.1 | both |  | `testdata/run/4.3-type-switch` | as native | `testdata/run/4.3-type-switch` |
| VR-0248 | 5.1 | front | `testdata/errors/10.4-shape.vare` |  |  |  |
| VR-0249 | 5.2 | front | `testdata/errors/4.5-functions.vare` |  |  |  |
| VR-0250 | 5.2 | both |  | `testdata/run/4.5-closures` | as native | `testdata/run/4.5-closures` |
| VR-0251 | 5.2 | both |  | `testdata/run/4.5-closures` | as native | `testdata/run/4.5-closures` |
| VR-0252 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0253 | 5.2 | front | `testdata/errors/4.5-functions.vare` |  |  |  |
| VR-0254 | 5.2 | both |  | `testdata/run/5.6-clone`, `testdata/run/55.3-thread-copy` | as native | `testdata/run/5.6-clone`, `testdata/run/55.3-thread-copy` |
| VR-0255 | 5.2 | both |  | `testdata/run/5.6-clone` | as native | `testdata/run/5.6-clone` |
| VR-0256 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0257 | 5.2 | both |  | `testdata/run/5.6-clone` | as native | `testdata/run/5.6-clone` |
| VR-0258 | 5.2 | both |  | `testdata/run/5.6-clone` | as native | `testdata/run/5.6-clone` |
| VR-0259 | 5.2 | both |  | `testdata/run/5.6-clone` | as native | `testdata/run/5.6-clone` |
| VR-0260 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0261 | 5.2 | both |  | `testdata/run/4.5-packages`, `testdata/run/5.6-panic-clone-nil-allocator` | as native | `testdata/run/4.5-packages`, `testdata/run/5.6-panic-clone-nil-allocator` |
| VR-0262 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0263 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0264 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0265 | 5.2 | both |  | `testdata/run/5.6-panic-clone`, `testdata/run/5.6-panic-clone-nil-allocator` | as native | `testdata/run/5.6-panic-clone`, `testdata/run/5.6-panic-clone-nil-allocator` |
| VR-0266 | 5.2 | both |  | `testdata/run/5.2-no-memory` | as native | `testdata/run/5.2-no-memory` |
| VR-0267 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0268 | 5.2 | both |  | `testdata/run/4.5-closures` | as native | `testdata/run/4.5-closures` |
| VR-0269 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0270 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0271 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0272 | 5.2 | front | `testdata/errors/27.6-types.vare`, `testdata/errors/4.5-functions.vare` |  |  |  |
| VR-0273 | 5.2 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0274 | 5.2 | both |  | `testdata/run/14.6-interface-value`, `testdata/run/4.5-function-values`, `testdata/run/4.5-packages`, `testdata/run/4.5-panic-nil-method-value` | as native | `testdata/run/14.6-interface-value`, `testdata/run/4.5-function-values`, `testdata/run/4.5-packages`, `testdata/run/4.5-panic-nil-method-value` |
| VR-0275 | 5.2 | both |  | `testdata/run/4.1-methods` | as native | `testdata/run/4.1-methods` |
| VR-0276 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0277 | 5.2 | both |  | `testdata/run/4.5-function-values` | as native | `testdata/run/4.5-function-values` |
| VR-0278 | 5.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0279 | 5.2 | both |  | `testdata/run/4.5-panic-nil-func` | as native | `testdata/run/4.5-panic-nil-func` |
| VR-0280 | 5.2 | front | `testdata/errors/2.2-comparisons.vare`, `testdata/errors/4.5-functions.vare` |  |  |  |
| VR-0281 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0282 | 5.3 | front | `testdata/errors/27.6-generics-method.vare` |  |  |  |
| VR-0283 | 5.3 | front | `std/vare/types.TestInterfaceMethods` |  |  |  |
| VR-0284 | 5.3 | front | `testdata/errors/6.2-generics.vare` |  |  |  |
| VR-0285 | 5.3 | front | `testdata/errors/6.2-generics.vare` |  |  |  |
| VR-0286 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0287 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0288 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.2-generics.vare` |  |  |  |
| VR-0289 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0290 | 5.3 | front | `internal/types.TestMinMaxTypes` |  |  |  |
| VR-0291 | 5.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0292 | 5.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0293 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.2-generics.vare` |  |  |  |
| VR-0294 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0295 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0296 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0297 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0298 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0299 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0300 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/40.4-explicit-type-argument.vare` |  |  |  |
| VR-0301 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/40.4-explicit-type-argument.vare` |  |  |  |
| VR-0302 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0303 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0304 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0305 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0306 | 5.3 | front | `testdata/errors/21.3-constraint.vare`, `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0307 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0308 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.2-generics.vare` |  |  |  |
| VR-0309 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.2-generics.vare` |  |  |  |
| VR-0310 | 5.3 | both |  | `testdata/run/6.1-generics`, `testdata/run/6.2-constraints`, `testdata/run/6.2-infer`, `testdata/run/6.3-types`, `testdata/run/6.4-generics`, `testdata/run/6.4-twenty` | as native | `testdata/run/6.1-generics`, `testdata/run/6.2-constraints`, `testdata/run/6.2-infer`, `testdata/run/6.3-types`, `testdata/run/6.4-generics`, `testdata/run/6.4-twenty` |
| VR-0311 | 5.3 | front | `testdata/errors/21.3-constraint.vare`, `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0312 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.1-generics.vare` |  |  |  |
| VR-0313 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.1-generics.vare` |  |  |  |
| VR-0314 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0315 | 5.3 | front | `testdata/errors/6.1-generics.vare` |  |  |  |
| VR-0316 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0317 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.1-generics.vare` |  |  |  |
| VR-0318 | 5.3 | front | `std/vare/types.TestHasNilComparable`, `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0319 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0320 | 5.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0321 | 5.3 | front | `testdata/errors/27.6-generic-pkg` |  |  |  |
| VR-0322 | 5.3 | both |  | `testdata/run/6.1-packages`, `testdata/run/6.2-packages`, `testdata/run/6.3-packages`, `testdata/run/6.4-shared` | as native | `testdata/run/6.1-packages`, `testdata/run/6.2-packages`, `testdata/run/6.3-packages`, `testdata/run/6.4-shared` |
| VR-0323 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0324 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0325 | 5.3 | front | `testdata/errors/53.3-cant.vare` |  |  |  |
| VR-0326 | 5.3 | front | `testdata/errors/27.6-generics-cant.vare` |  |  |  |
| VR-0327 | 5.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0328 | 5.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0329 | 5.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0330 | 5.3 | front | `testdata/errors/27.6-generics-cant.vare` |  |  |  |
| VR-0331 | 5.3 | front | `testdata/errors/53.3-cant.vare` |  |  |  |
| VR-0332 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0333 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.3-generics.vare` |  |  |  |
| VR-0334 | 5.3 | front | `testdata/errors/27.6-generic-pkg` |  |  |  |
| VR-0335 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0336 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.3-generics.vare` |  |  |  |
| VR-0337 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0338 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.3-generics.vare` |  |  |  |
| VR-0339 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0340 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0341 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0342 | 5.3 | front | `testdata/errors/27.6-generic-pkg`, `testdata/errors/6.3-packages` |  |  |  |
| VR-0343 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.3-generics.vare` |  |  |  |
| VR-0344 | 5.3 | front | `testdata/errors/27.6-generics-method.vare`, `testdata/errors/6.3-generics.vare` |  |  |  |
| VR-0345 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0346 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0347 | 5.3 | front | `testdata/errors/9.6-method-instances.vare` |  |  |  |
| VR-0348 | 5.3 | front | `testdata/errors/27.6-generics.vare`, `testdata/errors/6.3-packages` |  |  |  |
| VR-0349 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0350 | 5.3 | front | `testdata/errors/27.6-generics.vare` |  |  |  |
| VR-0351 | 5.3 | both |  | `testdata/run/6.1-generics` | as native | `testdata/run/6.1-generics` |
| VR-0352 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0353 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0354 | 5.4 | front | `internal/types.TestVectorTypes`, `std/vare/types.TestVectorTypes` |  |  |  |
| VR-0355 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0356 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0357 | 5.4 | both |  | `testdata/run/24.2-values` | as native | `testdata/run/24.2-values` |
| VR-0358 | 5.4 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0359 | 5.4 | front | `testdata/errors/24.1-vectors.vare` |  |  |  |
| VR-0360 | 5.4 | both |  | `testdata/run/24.2-panic-assign`, `testdata/run/24.2-panic-index`, `testdata/run/24.3-methods`, `testdata/run/36.7-literals` | as native | `testdata/run/24.2-panic-assign`, `testdata/run/24.2-panic-index`, `testdata/run/24.3-methods`, `testdata/run/36.7-literals` |
| VR-0361 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0362 | 5.4 | front | `testdata/errors/24.1-vectors.vare` |  |  |  |
| VR-0363 | 5.4 | front | `testdata/errors/24.1-vectors.vare` |  |  |  |
| VR-0364 | 5.4 | front | `testdata/errors/17.1-export.vare` |  |  |  |
| VR-0365 | 5.4 | front | `testdata/errors/24.1-vectors.vare` |  |  |  |
| VR-0366 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0367 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0368 | 5.4 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0369 | 5.4 | front | `testdata/errors/24.1-vectors.vare` |  |  |  |
| VR-0370 | 5.4 | both |  | `testdata/run/24.3-masks` | as native | `testdata/run/24.3-masks` |
| VR-0371 | 5.4 | both |  | `testdata/run/24.3-masks`, `testdata/run/24.4-widen-select` | as native | `testdata/run/24.3-masks`, `testdata/run/24.4-widen-select` |
| VR-0372 | 5.4 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0373 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0374 | 5.4 | both |  | `testdata/run/24.3-methods` | as native | `testdata/run/24.3-methods` |
| VR-0375 | 5.4 | both |  | `testdata/run/24.2-memory`, `testdata/run/24.2-panic-load`, `testdata/run/24.2-panic-store` | as native | `testdata/run/24.2-memory`, `testdata/run/24.2-panic-load`, `testdata/run/24.2-panic-store` |
| VR-0376 | 5.4 | both |  | `testdata/run/24.2-memory` | as native | `testdata/run/24.2-memory` |
| VR-0377 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0378 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0379 | 5.4 | both |  | `testdata/run/24.4-rearrange` | as native | `testdata/run/24.4-rearrange` |
| VR-0380 | 5.4 | both |  | `testdata/run/24.4-rearrange` | as native | `testdata/run/24.4-rearrange` |
| VR-0381 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0382 | 5.4 | both |  | `testdata/run/24.4-rearrange` | as native | `testdata/run/24.4-rearrange` |
| VR-0383 | 5.4 | both |  | `testdata/run/24.4-convert`, `testdata/run/24.4-widen-select`, `testdata/run/36.7-round-once` | as native | `testdata/run/24.4-convert`, `testdata/run/24.4-widen-select`, `testdata/run/36.7-round-once` |
| VR-0384 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0385 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0386 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0387 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0388 | 5.4 | both |  | `testdata/run/24.5-sum` | as native | `testdata/run/24.5-sum` |
| VR-0389 | 5.4 | front | `testdata/errors/24.5-cpu.vare` |  |  |  |
| VR-0390 | 5.4 | front | `testdata/errors/24.5-cpu.vare` |  |  |  |
| VR-0391 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0392 | 5.4 | front | `testdata/errors/24.5-cpu.vare` |  |  |  |
| VR-0393 | 5.4 | front | `cmd/varemara.TestCPUFeaturesOfTheFlag`, `testdata/errors/24.5-cpu.vare` |  |  |  |
| VR-0394 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0395 | 5.4 | both |  | `internal/native.TestCPUFeaturesARM64`, `testdata/run/24.5-sum` | `testdata/run/24.5-sum` | `testdata/run/24.5-sum` |
| VR-0396 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0397 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0398 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0399 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0400 | 5.4 | both |  | `testdata/run/24.5-assumed`, `testdata/run/36.8-other-assumed` | `testdata/run/36.7-assumed`, `testdata/run/36.8-other-assumed` | `testdata/run/24.5-assumed`, `testdata/run/36.8-other-assumed` |
| VR-0401 | 5.4 | both |  | `internal/native.TestCPUFeaturesARM64`, `testdata/run/24.5-assumed` | `testdata/run/36.7-assumed` | `testdata/run/24.5-assumed` |
| VR-0402 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0403 | 5.4 | front | `cmd/varemara.TestCPUFeaturesOfTheFlag` |  |  |  |
| VR-0404 | 5.4 | both |  | `testdata/run/24.5-other-assumed`, `testdata/run/24.5-other-processor`, `testdata/run/36.8-other-assumed` | `testdata/run/24.5-other-processor`, `testdata/run/36.8-other-assumed` | `testdata/run/24.5-other-assumed`, `testdata/run/24.5-other-processor`, `testdata/run/36.8-other-assumed` |
| VR-0405 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0406 | 5.4 | both |  | `testdata/run/24.2-operators`, `testdata/run/24.3-methods` | as native | `testdata/run/24.2-operators`, `testdata/run/24.3-methods` |
| VR-0407 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0408 | 5.4 | both |  | `testdata/run/25.2-enabled` | as native | `testdata/run/25.2-enabled` |
| VR-0409 | 5.4 | both |  | `testdata/run/25.2-enabled` | as native | `testdata/run/25.2-enabled` |
| VR-0410 | 5.4 | both |  | `testdata/run/24.5-crypto`, `testdata/run/36.7-crypto` | as native | `testdata/run/24.5-crypto`, `testdata/run/36.7-crypto` |
| VR-0411 | 5.4 | both |  | `testdata/run/24.5-crypto`, `testdata/run/24.5-other-processor`, `testdata/run/36.7-crypto` | as native | `testdata/run/24.5-crypto`, `testdata/run/24.5-other-processor`, `testdata/run/36.7-crypto` |
| VR-0412 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0413 | 5.4 | both |  | `testdata/run/24.5-crypto` | as native | `testdata/run/24.5-crypto` |
| VR-0414 | 5.4 | front | `testdata/errors/24.5-cpu.vare` |  |  |  |
| VR-0415 | 5.4 | both |  | `testdata/run/24.5-crypto` | as native | `testdata/run/24.5-crypto` |
| VR-0416 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0417 | 5.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0418 | 6 | front | `testdata/errors/2.1-funcs.vare`, `testdata/errors/2.3-calls.vare`, `testdata/errors/4.1-methods.vare`, `testdata/errors/4.1-packages` |  |  |  |
| VR-0419 | 6 | front | `testdata/errors/2.1-funcs.vare`, `testdata/errors/2.3-calls.vare` |  |  |  |
| VR-0420 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0421 | 6 | both |  | `testdata/run/4.4-variadic` | as native | `testdata/run/4.4-variadic` |
| VR-0422 | 6 | both |  | `testdata/run/4.4-variadic` | as native | `testdata/run/4.4-variadic` |
| VR-0423 | 6 | both |  | `testdata/run/4.4-variadic` | as native | `testdata/run/4.4-variadic` |
| VR-0424 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0425 | 6 | front | `testdata/errors/4.4-calls.vare` |  |  |  |
| VR-0426 | 6 | front | `std/vare/types.TestNoDefaults` |  |  |  |
| VR-0427 | 6 | front | `testdata/errors/4.4-calls.vare` |  |  |  |
| VR-0428 | 6 | both |  | `testdata/run/4.4-defaults` | as native | `testdata/run/4.4-defaults` |
| VR-0429 | 6 | front | `testdata/errors/4.4-calls.vare` |  |  |  |
| VR-0430 | 6 | front | `testdata/errors/4.4-calls.vare` |  |  |  |
| VR-0431 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0432 | 6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0433 | 6 | both |  | `testdata/run/4.4-defaults` | as native | `testdata/run/4.4-defaults` |
| VR-0434 | 6 | both |  | `testdata/run/4.4-defaults` | as native | `testdata/run/4.4-defaults` |
| VR-0435 | 6 | front | `std/vare/types.TestNoDefaults` |  |  |  |
| VR-0436 | 6 | both |  | `testdata/run/4.4-packages` | as native | `testdata/run/4.4-packages` |
| VR-0437 | 6 | front | `internal/types.TestDefaultValues` |  |  |  |
| VR-0438 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0439 | 6 | front | `testdata/errors/4.4-calls.vare` |  |  |  |
| VR-0440 | 6 | front | `std/vare/types.TestDefaultCycles` |  |  |  |
| VR-0441 | 6 | both |  | `testdata/run/4.4-packages` | as native | `testdata/run/4.4-packages` |
| VR-0442 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0443 | 6 | front | `testdata/errors/27.6-functions.vare`, `testdata/errors/7.3-fail.vare` |  |  |  |
| VR-0444 | 6 | front | `std/vare/types.TestFuncTags` |  |  |  |
| VR-0445 | 6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0446 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0447 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0448 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0449 | 6 | front | `testdata/errors/27.6-functions.vare`, `testdata/errors/7.3-fail.vare` |  |  |  |
| VR-0450 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0451 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0452 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0453 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0454 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0455 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0456 | 6 | front | `testdata/errors/7.3-fail.vare` |  |  |  |
| VR-0457 | 6 | front | `internal/types.TestInterfaceTags` |  |  |  |
| VR-0458 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0459 | 6 | front | `testdata/errors/53.3-cant.vare` |  |  |  |
| VR-0460 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0461 | 6 | front | `testdata/errors/53.3-cant.vare` |  |  |  |
| VR-0462 | 6 | both |  | `testdata/run/53.3-generic`, `testdata/run/53.3-nofail-method` | as native | `testdata/run/53.3-generic`, `testdata/run/53.3-nofail-method` |
| VR-0463 | 6 | front | `testdata/errors/53.3-cant.vare` |  |  |  |
| VR-0464 | 6 | both |  | `testdata/run/3.4-extern` | as native | `testdata/run/3.4-extern` |
| VR-0465 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0466 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0467 | 6 | both |  | `testdata/run/37.2-init-one-step`, `testdata/vtest/37.2-init.TestInit` | as native | `testdata/run/37.2-init-one-step`, `testdata/vtest/37.2-init.TestInit` |
| VR-0468 | 6 | front | `testdata/errors/37.2-init-one-step` |  |  |  |
| VR-0469 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0470 | 6 | front | `testdata/errors/27.6-functions.vare` |  |  |  |
| VR-0471 | 6 | front | `testdata/errors/37.2-init.vare` |  |  |  |
| VR-0472 | 6 | front | `testdata/errors/2.3-assign.vare` |  |  |  |
| VR-0473 | 6 | front | `testdata/errors/37.2-init.vare` |  |  |  |
| VR-0474 | 6 | both |  | `testdata/run/37.2-init`, `testdata/run/37.2-init-order` | as native | `testdata/run/37.2-init`, `testdata/run/37.2-init-order` |
| VR-0475 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0476 | 6 | both |  | `testdata/run/37.2-init`, `testdata/vtest/37.2-init.TestInit` | as native | `testdata/run/37.2-init`, `testdata/vtest/37.2-init.TestInit` |
| VR-0477 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0478 | 6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0479 | 6 | both |  | `testdata/run/37.2-init-panic`, `testdata/run/37.2-init-panic-direct` | as native | `testdata/run/37.2-init-panic`, `testdata/run/37.2-init-panic-direct` |
| VR-0480 | 7 | both |  | `testdata/run/28.2-ways-out`, `testdata/run/5.2-defer`, `testdata/run/5.2-panic-deferred` | as native | `testdata/run/28.2-ways-out`, `testdata/run/5.2-defer`, `testdata/run/5.2-panic-deferred` |
| VR-0481 | 7 | both |  | `testdata/run/28.2-ways-out` | as native | `testdata/run/28.2-ways-out` |
| VR-0482 | 7 | both |  | `testdata/run/5.2-defer` | as native | `testdata/run/5.2-defer` |
| VR-0483 | 7 | both |  | `testdata/run/5.2-defer` | as native | `testdata/run/5.2-defer` |
| VR-0484 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0485 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0486 | 7 | front | `testdata/errors/3.4-builtins.vare`, `testdata/errors/5.2-defer.vare` |  |  |  |
| VR-0487 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0488 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0489 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0490 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0491 | 7 | both |  | `testdata/run/28.2-ways-out`, `testdata/run/5.2-defer` | as native | `testdata/run/28.2-ways-out`, `testdata/run/5.2-defer` |
| VR-0492 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0493 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0494 | 7 | both |  | `testdata/run/3.4-panic`, `testdata/run/37.2-init-panic-direct`, `testdata/run/5.2-panic-skips-defer` | as native | `testdata/run/3.4-panic`, `testdata/run/37.2-init-panic-direct`, `testdata/run/5.2-panic-skips-defer` |
| VR-0495 | 7 | front | `testdata/errors/2.3-statements.vare` |  |  |  |
| VR-0496 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0497 | 7 | both |  | `testdata/run/4.6-range` | as native | `testdata/run/4.6-range` |
| VR-0498 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0499 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0500 | 7 | front | `testdata/errors/2.3-statements.vare` |  |  |  |
| VR-0501 | 7 | both |  | `testdata/run/11.11-buffer-grow`, `testdata/run/11.11-buffer-negative-read`, `testdata/run/11.11-buffer-too-large`, `testdata/run/11.11-buffer-truncate`, `testdata/run/11.11-repeat-negative`, `testdata/run/11.11-repeat-overflow`, `testdata/run/11.12-builder-copy`, `testdata/run/11.12-builder-grow`, `testdata/run/11.12-repeat-negative`, `testdata/run/11.12-repeat-overflow`, `testdata/run/11.14-buffer-after-scan`, `testdata/run/11.14-negative-read`, `testdata/run/11.14-scan-empty-tokens`, `testdata/run/11.14-split-after-scan`, `testdata/run/11.17-ticker-reset-zero`, `testdata/run/11.17-ticker-zero`, `testdata/run/11.17-zero-timer-reset`, `testdata/run/11.17-zero-timer-stop`, `testdata/run/11.21-after-set`, `testdata/run/11.21-panic-parse`, `testdata/run/11.21-redefined`, `testdata/run/11.21-redefined-named`, `testdata/run/11.22-int31n`, `testdata/run/11.22-int63n`, `testdata/run/11.22-intn`, `testdata/run/11.22-nil-zipf`, `testdata/run/11.22-perm`, `testdata/run/11.22-shuffle`, `testdata/run/11.25-panic-get`, `testdata/run/11.25-panic-put`, `testdata/run/11.25-panic-unexported`, `testdata/run/11.26-base32-alphabet-length`, `testdata/run/11.26-base32-alphabet-newline`, `testdata/run/11.26-base32-alphabet-twice`, `testdata/run/11.26-base32-padding-in-alphabet`, `testdata/run/11.26-base32-padding-invalid`, `testdata/run/11.26-base64-alphabet-length`, `testdata/run/11.26-base64-alphabet-newline`, `testdata/run/11.26-base64-alphabet-twice`, `testdata/run/11.26-base64-padding-in-alphabet`, `testdata/run/11.26-base64-padding-invalid`, `testdata/run/11.5-div-overflow`, `testdata/run/11.5-div-zero`, `testdata/run/11.5-div32-overflow`, `testdata/run/11.5-div32-zero`, `testdata/run/11.5-div64-overflow`, `testdata/run/11.5-div64-zero`, `testdata/run/11.7-concat-large`, `testdata/run/11.7-delete-beyond`, `testdata/run/11.7-delete-negative`, `testdata/run/11.7-delete-order`, `testdata/run/11.7-grow-negative`, `testdata/run/11.7-insert-beyond`, `testdata/run/11.7-insert-negative`, `testdata/run/11.7-max-empty`, `testdata/run/11.7-maxfunc-empty`, `testdata/run/11.7-min-empty`, `testdata/run/11.7-minfunc-empty`, `testdata/run/11.7-repeat-negative`, `testdata/run/11.7-repeat-overflow`, `testdata/run/11.7-replace-beyond`, `testdata/run/11.7-replace-negative`, `testdata/run/11.7-replace-order`, `testdata/run/11.8-copy-nil`, `testdata/run/11.9-format-base`, `testdata/run/11.9-format-bitsize`, `testdata/run/17.2-panic`, `testdata/run/19.13-panic-base`, `testdata/run/19.13-panic-div`, `testdata/run/19.13-panic-fill`, `testdata/run/19.13-panic-jacobi`, `testdata/run/19.13-panic-prime`, `testdata/run/19.13-panic-rat`, `testdata/run/19.4-panic-must-compile`, `testdata/run/20.3-panic-as4-ipv6`, `testdata/run/20.3-panic-as4-zero`, `testdata/run/20.3-panic-must-parse`, `testdata/run/20.8-panic-unmarshal`, `testdata/run/20.9-panic-pipeline`, `testdata/run/21.1-panic-copy`, `testdata/run/21.1-panic-hash`, `testdata/run/21.1-panic-mldsa`, `testdata/run/21.1-panic-overlap`, `testdata/run/21.1-panic-register`, `testdata/run/21.1-panic-short`, `testdata/run/21.11-panic-bytes`, `testdata/run/21.11-panic-pending`, `testdata/run/21.11-panic-reallocate`, `testdata/run/21.11-panic-unwrite`, `testdata/run/21.11-panic-unwrite-pending`, `testdata/run/21.12-panic-roots`, `testdata/run/21.13-panic-zero-aes`, `testdata/run/21.13-panic-zero-chacha20`, `testdata/run/21.13-panic-zero-chacha20poly1305`, `testdata/run/21.13-panic-zero-ctr`, `testdata/run/21.13-panic-zero-gcm`, `testdata/run/21.13-panic-zero-gcm-random`, `testdata/run/21.13-panic-zero-hmac`, `testdata/run/21.13-panic-zero-xchacha20poly1305`, `testdata/run/21.2-panic-write`, `testdata/run/21.4-panic-block-overlap`, `testdata/run/21.4-panic-block-short`, `testdata/run/21.4-panic-block-size`, `testdata/run/21.4-panic-cbc-iv`, `testdata/run/21.4-panic-cbc-partial`, `testdata/run/21.4-panic-gcm-nonce`, `testdata/run/21.4-panic-gcm-open-overlap`, `testdata/run/21.4-panic-gcm-seal-overlap`, `testdata/run/21.4-panic-stream-overlap`, `testdata/run/21.4-panic-stream-short`, `testdata/run/21.5-panic-counter`, `testdata/run/21.5-panic-nonce`, `testdata/run/21.5-panic-overlap`, `testdata/run/21.5-panic-rollback`, `testdata/run/21.5-panic-seal-overlap`, `testdata/run/21.6-panic-int`, `testdata/run/21.6-panic-int-negative`, `testdata/run/21.6-panic-reader`, `testdata/run/21.8-panic-seed`, `testdata/run/23.3-panic-register`, `testdata/run/23.3-panic-value`, `testdata/run/24.2-panic-assign`, `testdata/run/24.2-panic-index`, `testdata/run/24.2-panic-load`, `testdata/run/24.2-panic-shift`, `testdata/run/24.2-panic-store`, `testdata/run/26.7-nil-json`, `testdata/run/29.5-panic-constant-string`, `testdata/run/3.4-divide`, `testdata/run/3.4-index`, `testdata/run/3.4-panic`, `testdata/run/3.5-divide-zero-constant`, `testdata/run/3.5-divide-zero-unsigned`, `testdata/run/3.5-index-array`, `testdata/run/3.5-index-increment`, `testdata/run/3.5-index-negative`, `testdata/run/3.5-index-nested`, `testdata/run/3.5-index-slice`, `testdata/run/3.5-index-store`, `testdata/run/3.5-index-uint64`, `testdata/run/3.5-index-uint8`, `testdata/run/3.5-remainder-zero`, `testdata/run/3.5-shift-negative`, `testdata/run/3.5-shift-negative-right`, `testdata/run/3.5-slice-array`, `testdata/run/3.5-slice-high`, `testdata/run/3.5-slice-low`, `testdata/run/3.5-slice-max`, `testdata/run/3.5-slice-negative`, `testdata/run/37.2-init-panic`, `testdata/run/37.2-init-panic-direct`, `testdata/run/38.2-panic-nil-embedded`, `testdata/run/38.2-panic-nil-embedded-itab`, `testdata/run/38.4-binary-embedded-panic`, `testdata/run/39.3-format-complex-bitsize`, `testdata/run/4.2-nil-call`, `testdata/run/4.3-packages`, `testdata/run/4.3-panic-assert`, `testdata/run/4.3-panic-assert-array`, `testdata/run/4.3-panic-assert-interface`, `testdata/run/4.3-panic-assert-interface-nil`, `testdata/run/4.3-panic-assert-nil`, `testdata/run/4.3-panic-compare-slice`, `testdata/run/4.3-panic-compare-struct`, `testdata/run/4.5-panic-nil-func`, `testdata/run/4.5-panic-nil-method-value`, `testdata/run/4.6-panic-index`, `testdata/run/4.6-panic-index-negative`, `testdata/run/4.6-panic-slice-high`, `testdata/run/4.6-panic-slice-low`, `testdata/run/4.6-panic-slice-start`, `testdata/run/40.3-index-range`, `testdata/run/40.3-iterator-order`, `testdata/run/40.3-unexported`, `testdata/run/40.3-wrong-kind`, `testdata/run/40.3-zero-value`, `testdata/run/40.4-append-wrong-type`, `testdata/run/40.4-convert-panic`, `testdata/run/40.4-make-slice-overflow`, `testdata/run/40.4-nil-map`, `testdata/run/40.4-pointer-to-pointer`, `testdata/run/40.4-set-unaddressable`, `testdata/run/40.4-set-unexported`, `testdata/run/40.4-set-wrong-type`, `testdata/run/40.4-slice-bounds`, `testdata/run/40.4-wrong-kind`, `testdata/run/40.4-zero-value`, `testdata/run/40.5-callslice-non-variadic`, `testdata/run/40.5-method-index`, `testdata/run/40.5-nil-func`, `testdata/run/40.5-nil-interface-method`, `testdata/run/40.5-not-a-function`, `testdata/run/40.5-too-few-arguments`, `testdata/run/40.5-too-many-arguments`, `testdata/run/40.5-unexported-field`, `testdata/run/40.5-unexported-method`, `testdata/run/40.5-wrong-type`, `testdata/run/40.5-zero-value-argument`, `testdata/run/40.R-append-unexported`, `testdata/run/40.R-appendslice-unexported`, `testdata/run/40.R-call-unexported-argument`, `testdata/run/40.R-method-func-append`, `testdata/run/40.R-method-func-call-argument`, `testdata/run/40.R-method-func-convert`, `testdata/run/40.R-method-func-interface`, `testdata/run/40.R-method-func-set`, `testdata/run/40.R-method-func-setmapindex`, `testdata/run/40.R-method-func-typeassert`, `testdata/run/40.R-method-type-new`, `testdata/run/40.R-method-type-pointer`, `testdata/run/40.R-method-value-set`, `testdata/run/40.R-method-value-set-type`, `testdata/run/40.R-packed-addr`, `testdata/run/40.R-packed-set-interface`, `testdata/run/40.R-packed-slice`, `testdata/run/40.R-packed-typeassert-interface`, `testdata/run/40.R-packed-unsafeaddr`, `testdata/run/40.R-set-unexported`, `testdata/run/40.R-unexported-interface-name`, `testdata/run/41.11-panic-go-closed`, `testdata/run/41.11-panic-go-nil`, `testdata/run/41.11-panic-no-threads`, `testdata/run/41.11-panic-task`, `testdata/run/41.4-newnycbcra-overflow`, `testdata/run/41.4-newxxx-negative-size`, `testdata/run/41.4-newxxx-overflow`, `testdata/run/41.4-newycbcr-negative-size`, `testdata/run/5.2-panic-deferred`, `testdata/run/5.2-panic-free-nil-allocator`, `testdata/run/5.2-panic-make`, `testdata/run/5.2-panic-make-capacity`, `testdata/run/5.2-panic-make-huge`, `testdata/run/5.2-panic-make-length`, `testdata/run/5.2-panic-new`, `testdata/run/5.2-panic-nil-allocator`, `testdata/run/5.2-panic-skips-defer`, `testdata/run/5.3-panic-append`, `testdata/run/5.3-panic-append-nil-allocator`, `testdata/run/5.3-panic-index`, `testdata/run/5.3-panic-index-empty`, `testdata/run/5.3-panic-length`, `testdata/run/5.3-panic-slice`, `testdata/run/5.4-panic-nil-allocator`, `testdata/run/5.4-panic-nil-map`, `testdata/run/5.4-panic-no-memory`, `testdata/run/5.4-panic-unhashable`, `testdata/run/5.4-panic-unhashable-read`, `testdata/run/5.6-panic-clone`, `testdata/run/5.6-panic-clone-nil-allocator`, `testdata/run/53.2-panic-add`, `testdata/run/53.2-panic-inc`, `testdata/run/53.2-panic-literal`, `testdata/run/53.2-panic-param`, `testdata/run/53.2-panic-receiver`, `testdata/run/53.2-range-panic`, `testdata/run/6.4-panic-assert`, `testdata/run/7.1-panic-callback`, `testdata/run/7.1-panic-deep`, `testdata/run/7.1-panic-deferred`, `testdata/run/7.1-panic-init`, `testdata/run/7.1-panic-route`, `testdata/run/7.1-panic-ways-out`, `testdata/run/7.2-panic-after-try`, `testdata/run/7.4-panic-nil-clone`, `testdata/run/7.4-panic-nil-message`, `testdata/run/7.4-panic-nil-metadata`, `testdata/run/7.4-panic-nil-route`, `testdata/run/9.1-panic-nil-place`, `testdata/run/9.1-panic-resume`, `testdata/run/9.2-panic-thread`, `testdata/run/9.3-panic-join`, `testdata/run/9.4-panic-unlock`, `testdata/run/9.4-panic-waitgroup`, `testdata/run/9.5-panic-close-twice`, `testdata/run/9.5-panic-send-closed` | as native | `testdata/run/11.11-buffer-grow`, `testdata/run/11.11-buffer-negative-read`, `testdata/run/11.11-buffer-too-large`, `testdata/run/11.11-buffer-truncate`, `testdata/run/11.11-repeat-negative`, `testdata/run/11.11-repeat-overflow`, `testdata/run/11.12-builder-copy`, `testdata/run/11.12-builder-grow`, `testdata/run/11.12-repeat-negative`, `testdata/run/11.12-repeat-overflow`, `testdata/run/11.14-buffer-after-scan`, `testdata/run/11.14-negative-read`, `testdata/run/11.14-scan-empty-tokens`, `testdata/run/11.14-split-after-scan`, `testdata/run/11.17-ticker-reset-zero`, `testdata/run/11.17-ticker-zero`, `testdata/run/11.17-zero-timer-reset`, `testdata/run/11.17-zero-timer-stop`, `testdata/run/11.21-after-set`, `testdata/run/11.21-panic-parse`, `testdata/run/11.21-redefined`, `testdata/run/11.21-redefined-named`, `testdata/run/11.22-int31n`, `testdata/run/11.22-int63n`, `testdata/run/11.22-intn`, `testdata/run/11.22-nil-zipf`, `testdata/run/11.22-perm`, `testdata/run/11.22-shuffle`, `testdata/run/11.25-panic-get`, `testdata/run/11.25-panic-put`, `testdata/run/11.25-panic-unexported`, `testdata/run/11.26-base32-alphabet-length`, `testdata/run/11.26-base32-alphabet-newline`, `testdata/run/11.26-base32-alphabet-twice`, `testdata/run/11.26-base32-padding-in-alphabet`, `testdata/run/11.26-base32-padding-invalid`, `testdata/run/11.26-base64-alphabet-length`, `testdata/run/11.26-base64-alphabet-newline`, `testdata/run/11.26-base64-alphabet-twice`, `testdata/run/11.26-base64-padding-in-alphabet`, `testdata/run/11.26-base64-padding-invalid`, `testdata/run/11.5-div-overflow`, `testdata/run/11.5-div-zero`, `testdata/run/11.5-div32-overflow`, `testdata/run/11.5-div32-zero`, `testdata/run/11.5-div64-overflow`, `testdata/run/11.5-div64-zero`, `testdata/run/11.7-concat-large`, `testdata/run/11.7-delete-beyond`, `testdata/run/11.7-delete-negative`, `testdata/run/11.7-delete-order`, `testdata/run/11.7-grow-negative`, `testdata/run/11.7-insert-beyond`, `testdata/run/11.7-insert-negative`, `testdata/run/11.7-max-empty`, `testdata/run/11.7-maxfunc-empty`, `testdata/run/11.7-min-empty`, `testdata/run/11.7-minfunc-empty`, `testdata/run/11.7-repeat-negative`, `testdata/run/11.7-repeat-overflow`, `testdata/run/11.7-replace-beyond`, `testdata/run/11.7-replace-negative`, `testdata/run/11.7-replace-order`, `testdata/run/11.8-copy-nil`, `testdata/run/11.9-format-base`, `testdata/run/11.9-format-bitsize`, `testdata/run/17.2-panic`, `testdata/run/19.13-panic-base`, `testdata/run/19.13-panic-div`, `testdata/run/19.13-panic-fill`, `testdata/run/19.13-panic-jacobi`, `testdata/run/19.13-panic-prime`, `testdata/run/19.13-panic-rat`, `testdata/run/19.4-panic-must-compile`, `testdata/run/20.3-panic-as4-ipv6`, `testdata/run/20.3-panic-as4-zero`, `testdata/run/20.3-panic-must-parse`, `testdata/run/20.8-panic-unmarshal`, `testdata/run/20.9-panic-pipeline`, `testdata/run/21.1-panic-copy`, `testdata/run/21.1-panic-hash`, `testdata/run/21.1-panic-mldsa`, `testdata/run/21.1-panic-overlap`, `testdata/run/21.1-panic-register`, `testdata/run/21.1-panic-short`, `testdata/run/21.11-panic-bytes`, `testdata/run/21.11-panic-pending`, `testdata/run/21.11-panic-reallocate`, `testdata/run/21.11-panic-unwrite`, `testdata/run/21.11-panic-unwrite-pending`, `testdata/run/21.12-panic-roots`, `testdata/run/21.13-panic-zero-aes`, `testdata/run/21.13-panic-zero-chacha20`, `testdata/run/21.13-panic-zero-chacha20poly1305`, `testdata/run/21.13-panic-zero-ctr`, `testdata/run/21.13-panic-zero-gcm`, `testdata/run/21.13-panic-zero-gcm-random`, `testdata/run/21.13-panic-zero-hmac`, `testdata/run/21.13-panic-zero-xchacha20poly1305`, `testdata/run/21.2-panic-write`, `testdata/run/21.4-panic-block-overlap`, `testdata/run/21.4-panic-block-short`, `testdata/run/21.4-panic-block-size`, `testdata/run/21.4-panic-cbc-iv`, `testdata/run/21.4-panic-cbc-partial`, `testdata/run/21.4-panic-gcm-nonce`, `testdata/run/21.4-panic-gcm-open-overlap`, `testdata/run/21.4-panic-gcm-seal-overlap`, `testdata/run/21.4-panic-stream-overlap`, `testdata/run/21.4-panic-stream-short`, `testdata/run/21.5-panic-counter`, `testdata/run/21.5-panic-nonce`, `testdata/run/21.5-panic-overlap`, `testdata/run/21.5-panic-rollback`, `testdata/run/21.5-panic-seal-overlap`, `testdata/run/21.6-panic-int`, `testdata/run/21.6-panic-int-negative`, `testdata/run/21.6-panic-reader`, `testdata/run/21.8-panic-seed`, `testdata/run/23.3-panic-register`, `testdata/run/23.3-panic-value`, `testdata/run/24.2-panic-assign`, `testdata/run/24.2-panic-index`, `testdata/run/24.2-panic-load`, `testdata/run/24.2-panic-shift`, `testdata/run/24.2-panic-store`, `testdata/run/26.7-nil-json`, `testdata/run/29.5-panic-constant-string`, `testdata/run/3.4-divide`, `testdata/run/3.4-index`, `testdata/run/3.4-panic`, `testdata/run/3.5-divide-zero-constant`, `testdata/run/3.5-divide-zero-unsigned`, `testdata/run/3.5-index-array`, `testdata/run/3.5-index-increment`, `testdata/run/3.5-index-negative`, `testdata/run/3.5-index-nested`, `testdata/run/3.5-index-slice`, `testdata/run/3.5-index-store`, `testdata/run/3.5-index-uint64`, `testdata/run/3.5-index-uint8`, `testdata/run/3.5-remainder-zero`, `testdata/run/3.5-shift-negative`, `testdata/run/3.5-shift-negative-right`, `testdata/run/3.5-slice-array`, `testdata/run/3.5-slice-high`, `testdata/run/3.5-slice-low`, `testdata/run/3.5-slice-max`, `testdata/run/3.5-slice-negative`, `testdata/run/37.2-init-panic`, `testdata/run/37.2-init-panic-direct`, `testdata/run/38.2-panic-nil-embedded`, `testdata/run/38.2-panic-nil-embedded-itab`, `testdata/run/38.4-binary-embedded-panic`, `testdata/run/39.3-format-complex-bitsize`, `testdata/run/4.2-nil-call`, `testdata/run/4.3-packages`, `testdata/run/4.3-panic-assert`, `testdata/run/4.3-panic-assert-array`, `testdata/run/4.3-panic-assert-interface`, `testdata/run/4.3-panic-assert-interface-nil`, `testdata/run/4.3-panic-assert-nil`, `testdata/run/4.3-panic-compare-slice`, `testdata/run/4.3-panic-compare-struct`, `testdata/run/4.5-panic-nil-func`, `testdata/run/4.5-panic-nil-method-value`, `testdata/run/4.6-panic-index`, `testdata/run/4.6-panic-index-negative`, `testdata/run/4.6-panic-slice-high`, `testdata/run/4.6-panic-slice-low`, `testdata/run/4.6-panic-slice-start`, `testdata/run/40.3-index-range`, `testdata/run/40.3-iterator-order`, `testdata/run/40.3-unexported`, `testdata/run/40.3-wrong-kind`, `testdata/run/40.3-zero-value`, `testdata/run/40.4-append-wrong-type`, `testdata/run/40.4-convert-panic`, `testdata/run/40.4-make-slice-overflow`, `testdata/run/40.4-nil-map`, `testdata/run/40.4-pointer-to-pointer`, `testdata/run/40.4-set-unaddressable`, `testdata/run/40.4-set-unexported`, `testdata/run/40.4-set-wrong-type`, `testdata/run/40.4-slice-bounds`, `testdata/run/40.4-wrong-kind`, `testdata/run/40.4-zero-value`, `testdata/run/40.5-callslice-non-variadic`, `testdata/run/40.5-method-index`, `testdata/run/40.5-nil-func`, `testdata/run/40.5-nil-interface-method`, `testdata/run/40.5-not-a-function`, `testdata/run/40.5-too-few-arguments`, `testdata/run/40.5-too-many-arguments`, `testdata/run/40.5-unexported-field`, `testdata/run/40.5-unexported-method`, `testdata/run/40.5-wrong-type`, `testdata/run/40.5-zero-value-argument`, `testdata/run/40.R-append-unexported`, `testdata/run/40.R-appendslice-unexported`, `testdata/run/40.R-call-unexported-argument`, `testdata/run/40.R-method-func-append`, `testdata/run/40.R-method-func-call-argument`, `testdata/run/40.R-method-func-convert`, `testdata/run/40.R-method-func-interface`, `testdata/run/40.R-method-func-set`, `testdata/run/40.R-method-func-setmapindex`, `testdata/run/40.R-method-func-typeassert`, `testdata/run/40.R-method-type-new`, `testdata/run/40.R-method-type-pointer`, `testdata/run/40.R-method-value-set`, `testdata/run/40.R-method-value-set-type`, `testdata/run/40.R-packed-addr`, `testdata/run/40.R-packed-set-interface`, `testdata/run/40.R-packed-slice`, `testdata/run/40.R-packed-typeassert-interface`, `testdata/run/40.R-packed-unsafeaddr`, `testdata/run/40.R-set-unexported`, `testdata/run/40.R-unexported-interface-name`, `testdata/run/41.11-panic-go-closed`, `testdata/run/41.11-panic-go-nil`, `testdata/run/41.11-panic-no-threads`, `testdata/run/41.11-panic-task`, `testdata/run/41.4-newnycbcra-overflow`, `testdata/run/41.4-newxxx-negative-size`, `testdata/run/41.4-newxxx-overflow`, `testdata/run/41.4-newycbcr-negative-size`, `testdata/run/5.2-panic-deferred`, `testdata/run/5.2-panic-free-nil-allocator`, `testdata/run/5.2-panic-make`, `testdata/run/5.2-panic-make-capacity`, `testdata/run/5.2-panic-make-huge`, `testdata/run/5.2-panic-make-length`, `testdata/run/5.2-panic-new`, `testdata/run/5.2-panic-nil-allocator`, `testdata/run/5.2-panic-skips-defer`, `testdata/run/5.3-panic-append`, `testdata/run/5.3-panic-append-nil-allocator`, `testdata/run/5.3-panic-index`, `testdata/run/5.3-panic-index-empty`, `testdata/run/5.3-panic-length`, `testdata/run/5.3-panic-slice`, `testdata/run/5.4-panic-nil-allocator`, `testdata/run/5.4-panic-nil-map`, `testdata/run/5.4-panic-no-memory`, `testdata/run/5.4-panic-unhashable`, `testdata/run/5.4-panic-unhashable-read`, `testdata/run/5.6-panic-clone`, `testdata/run/5.6-panic-clone-nil-allocator`, `testdata/run/53.2-panic-add`, `testdata/run/53.2-panic-inc`, `testdata/run/53.2-panic-literal`, `testdata/run/53.2-panic-param`, `testdata/run/53.2-panic-receiver`, `testdata/run/53.2-range-panic`, `testdata/run/6.4-panic-assert`, `testdata/run/7.1-panic-callback`, `testdata/run/7.1-panic-deep`, `testdata/run/7.1-panic-deferred`, `testdata/run/7.1-panic-init`, `testdata/run/7.1-panic-route`, `testdata/run/7.1-panic-ways-out`, `testdata/run/7.2-panic-after-try`, `testdata/run/7.4-panic-nil-clone`, `testdata/run/7.4-panic-nil-message`, `testdata/run/7.4-panic-nil-metadata`, `testdata/run/7.4-panic-nil-route`, `testdata/run/9.1-panic-nil-place`, `testdata/run/9.1-panic-resume`, `testdata/run/9.2-panic-thread`, `testdata/run/9.3-panic-join`, `testdata/run/9.4-panic-unlock`, `testdata/run/9.4-panic-waitgroup`, `testdata/run/9.5-panic-close-twice`, `testdata/run/9.5-panic-send-closed` |
| VR-0502 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0503 | 7 | both |  | `testdata/run/4.3-panic-assert-array` | as native | `testdata/run/4.3-panic-assert-array` |
| VR-0504 | 7 | both |  | `testdata/run/37.2-init-panic` | as native | `testdata/run/37.2-init-panic` |
| VR-0505 | 7 | both |  | `testdata/run/7.1-panic-deep` | as native | `testdata/run/7.1-panic-deep` |
| VR-0506 | 7 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0507 | 7.1 | both |  | `testdata/run/29.5-far`, `testdata/run/29.5-rules` | as native | `testdata/run/29.5-far`, `testdata/run/29.5-rules` |
| VR-0508 | 7.1 | both |  | `testdata/run/3.5-order` | as native | `testdata/run/3.5-order` |
| VR-0509 | 7.1 | both |  | `testdata/run/53.2-range-assign` | as native | `testdata/run/53.2-range-assign` |
| VR-0510 | 7.1 | both |  | `testdata/run/24.2-constant-wrap`, `testdata/run/28.3-limits`, `testdata/run/29.5-rules`, `testdata/run/29.6-warnings`, `testdata/run/3.5-convert-ints`, `testdata/run/3.5-divide`, `testdata/run/3.5-wrap` | as native | `testdata/run/24.2-constant-wrap`, `testdata/run/28.3-limits`, `testdata/run/29.5-rules`, `testdata/run/29.6-warnings`, `testdata/run/3.5-convert-ints`, `testdata/run/3.5-divide`, `testdata/run/3.5-wrap` |
| VR-0511 | 7.1 | both |  | `testdata/run/3.4-divide`, `testdata/run/3.5-divide`, `testdata/run/3.5-divide-zero-constant`, `testdata/run/3.5-divide-zero-unsigned`, `testdata/run/3.5-remainder-zero` | as native | `testdata/run/3.4-divide`, `testdata/run/3.5-divide`, `testdata/run/3.5-divide-zero-constant`, `testdata/run/3.5-divide-zero-unsigned`, `testdata/run/3.5-remainder-zero` |
| VR-0512 | 7.1 | both |  | `testdata/run/28.3-limits`, `testdata/run/29.5-rules`, `testdata/run/3.5-shifts` | as native | `testdata/run/28.3-limits`, `testdata/run/29.5-rules`, `testdata/run/3.5-shifts` |
| VR-0513 | 7.1 | both |  | `testdata/run/24.2-panic-shift`, `testdata/run/3.5-shift-negative`, `testdata/run/3.5-shift-negative-right` | as native | `testdata/run/24.2-panic-shift`, `testdata/run/3.5-shift-negative`, `testdata/run/3.5-shift-negative-right` |
| VR-0514 | 7.1 | both |  | `testdata/run/3.5-convert-floats` | as native | `testdata/run/3.5-convert-floats` |
| VR-0515 | 7.1 | both |  | `testdata/run/3.5-convert-floats` | as native | `testdata/run/3.5-convert-floats` |
| VR-0516 | 7.1 | both |  | `testdata/run/11.6-bits`, `testdata/run/3.5-floats` | as native | `testdata/run/11.6-bits`, `testdata/run/3.5-floats` |
| VR-0517 | 7.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0518 | 7.1 | both |  | `testdata/run/3.5-floats` | as native | `testdata/run/3.5-floats` |
| VR-0519 | 7.1 | both |  | `testdata/run/3.5-floats` | as native | `testdata/run/3.5-floats` |
| VR-0520 | 7.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0521 | 7.1 | both |  | `testdata/run/21.8-empty-first`, `testdata/run/3.5-zero` | as native | `testdata/run/21.8-empty-first`, `testdata/run/3.5-zero` |
| VR-0522 | 7.1 | both |  | `testdata/run/5.4-order` | as native | `testdata/run/5.4-order` |
| VR-0523 | 7.1 | both |  | `testdata/run/3.5-padding`, `testdata/run/5.7-structs` | as native | `testdata/run/3.5-padding`, `testdata/run/5.7-structs` |
| VR-0524 | 7.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0525 | 7.1 | both |  | `testdata/run/4.3-panic-compare-struct`, `testdata/run/5.7-structs` | as native | `testdata/run/4.3-panic-compare-struct`, `testdata/run/5.7-structs` |
| VR-0526 | 7.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0527 | 8.1 | both |  | `testdata/run/7.1-panic-route` | as native | `testdata/run/7.1-panic-route` |
| VR-0528 | 8.1 | both |  | `testdata/run/7.1-panic-route` | as native | `testdata/run/7.1-panic-route` |
| VR-0529 | 8.1 | both |  | `testdata/run/7.1-panic-route` | as native | `testdata/run/7.1-panic-route` |
| VR-0530 | 8.1 | both |  | `testdata/run/7.1-panic-route` | as native | `testdata/run/7.1-panic-route` |
| VR-0531 | 8.1 | both |  | `testdata/run/7.1-panic-route` | as native | `testdata/run/7.1-panic-route` |
| VR-0532 | 8.1 | both |  | `testdata/run/7.1-panic-route` | as native | `testdata/run/7.1-panic-route` |
| VR-0533 | 8.1 | both |  | `testdata/run/7.1-panic-init` | as native | `testdata/run/7.1-panic-init` |
| VR-0534 | 8.1 | both |  | `testdata/run/7.1-panic-callback` | as native | `testdata/run/7.1-panic-callback` |
| VR-0535 | 8.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0536 | 8.1 | both |  | `testdata/run/7.1-panic-callback`, `testdata/run/7.1-panic-route` | as native | `testdata/run/7.1-panic-callback`, `testdata/run/7.1-panic-route` |
| VR-0537 | 8.1 | both |  | `testdata/run/6.4-generics` | as native | `testdata/run/6.4-generics` |
| VR-0538 | 8.1 | both |  | `testdata/run/7.1-panic-deferred` | as native | `testdata/run/7.1-panic-deferred` |
| VR-0539 | 8.2 | both |  | `testdata/run/7.1-panic-ways-out` | as native | `testdata/run/7.1-panic-ways-out` |
| VR-0540 | 8.2 | both |  | `testdata/run/7.1-panic-deferred`, `testdata/run/7.1-panic-ways-out` | as native | `testdata/run/7.1-panic-deferred`, `testdata/run/7.1-panic-ways-out` |
| VR-0541 | 8.3 | both |  | `testdata/run/10.2-branch`, `testdata/vtest/10.2-branch.TestBranch_NamesTheNodesOfASceneGraph` | as native | `testdata/run/10.2-branch`, `testdata/vtest/10.2-branch.TestBranch_NamesTheNodesOfASceneGraph` |
| VR-0542 | 8.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0543 | 8.3 | front | `testdata/errors/10.2-branch.vare` |  |  |  |
| VR-0544 | 8.3 | front | `testdata/errors/10.2-branch.vare` |  |  |  |
| VR-0545 | 8.3 | front | `testdata/errors/10.2-branch.vare` |  |  |  |
| VR-0546 | 8.3 | front | `testdata/errors/10.2-branch.vare` |  |  |  |
| VR-0547 | 8.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0548 | 8.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0549 | 8.3 | front | `testdata/errors/10.2-branch.vare` |  |  |  |
| VR-0550 | 8.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0551 | 8.3 | both |  | `testdata/run/10.2-branch`, `testdata/vtest/10.2-branch.TestBranch_NamesTheNodesOfASceneGraph` | as native | `testdata/run/10.2-branch`, `testdata/vtest/10.2-branch.TestBranch_NamesTheNodesOfASceneGraph` |
| VR-0552 | 8.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0553 | 8.3 | front | `testdata/errors/10.2-branch.vare` |  |  |  |
| VR-0554 | 8.4 | both |  | `testdata/run/9.1-events` | as native | `testdata/run/9.1-events` |
| VR-0555 | 8.4 | both |  | `testdata/run/9.1-events` | as native | `testdata/run/9.1-events` |
| VR-0556 | 8.4 | front | `testdata/errors/9.1-places.vare` |  |  |  |
| VR-0557 | 8.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0558 | 8.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0559 | 8.4 | both |  | `testdata/run/9.1-resume` | as native | `testdata/run/9.1-resume` |
| VR-0560 | 8.4 | both |  | `testdata/run/7.4-println`, `testdata/run/9.1-events` | as native | `testdata/run/7.4-println`, `testdata/run/9.1-events` |
| VR-0561 | 8.4 | both |  | `testdata/run/9.1-resume` | as native | `testdata/run/9.1-resume` |
| VR-0562 | 8.4 | both |  | `testdata/run/9.1-events` | as native | `testdata/run/9.1-events` |
| VR-0563 | 8.4 | both |  | `testdata/run/9.1-events`, `testdata/run/9.1-panic-resume` | as native | `testdata/run/9.1-events`, `testdata/run/9.1-panic-resume` |
| VR-0564 | 8.4 | both |  | `testdata/run/9.1-events`, `testdata/run/9.1-panic-resume` | as native | `testdata/run/9.1-events`, `testdata/run/9.1-panic-resume` |
| VR-0565 | 8.4 | both |  | `testdata/run/9.1-resume` | as native | `testdata/run/9.1-resume` |
| VR-0566 | 8.4 | both |  | `testdata/run/9.1-resume` | as native | `testdata/run/9.1-resume` |
| VR-0567 | 8.4 | both |  | `testdata/run/9.1-resume` | as native | `testdata/run/9.1-resume` |
| VR-0568 | 8.4 | both |  | `testdata/run/9.1-resume` | as native | `testdata/run/9.1-resume` |
| VR-0569 | 8.4 | both |  | `testdata/run/9.1-events` | as native | `testdata/run/9.1-events` |
| VR-0570 | 8.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0571 | 8.4 | both |  | `testdata/run/9.1-events` | as native | `testdata/run/9.1-events` |
| VR-0572 | 8.4 | both |  | `testdata/run/31.9-panics`, `testdata/run/9.1-panic-nil-place` | as native | `testdata/run/31.9-panics`, `testdata/run/9.1-panic-nil-place` |
| VR-0573 | 8.5 | both |  | `testdata/run/7.4-println`, `testdata/run/7.4-route` | as native | `testdata/run/7.4-println`, `testdata/run/7.4-route` |
| VR-0574 | 8.5 | both |  | `testdata/run/7.4-route` | as native | `testdata/run/7.4-route` |
| VR-0575 | 8.5 | both |  | `testdata/run/7.4-route`, `testdata/vtest/8.4-errors-port.TestChallenge` | as native | `testdata/run/7.4-route`, `testdata/vtest/8.4-errors-port.TestChallenge` |
| VR-0576 | 8.5 | both |  | `testdata/run/7.4-route` | as native | `testdata/run/7.4-route` |
| VR-0577 | 8.5 | both |  | `testdata/run/10.2-branch`, `testdata/run/7.4-route` | as native | `testdata/run/10.2-branch`, `testdata/run/7.4-route` |
| VR-0578 | 8.5 | both |  | `testdata/run/7.4-route` | as native | `testdata/run/7.4-route` |
| VR-0579 | 8.5 | both |  | `testdata/run/7.4-route` | as native | `testdata/run/7.4-route` |
| VR-0580 | 8.5 | both |  | `testdata/run/7.4-route` | as native | `testdata/run/7.4-route` |
| VR-0581 | 8.5 | both |  | `testdata/run/7.4-route` | as native | `testdata/run/7.4-route` |
| VR-0582 | 8.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0583 | 8.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0584 | 8.5 | both |  | `testdata/run/7.4-match` | as native | `testdata/run/7.4-match` |
| VR-0585 | 8.5 | both |  | `testdata/run/7.4-match` | as native | `testdata/run/7.4-match` |
| VR-0586 | 8.5 | both |  | `testdata/run/7.4-match` | as native | `testdata/run/7.4-match` |
| VR-0587 | 8.5 | both |  | `testdata/run/7.4-match` | as native | `testdata/run/7.4-match` |
| VR-0588 | 8.5 | both |  | `testdata/run/7.4-match` | as native | `testdata/run/7.4-match` |
| VR-0589 | 8.5 | both |  | `testdata/run/7.4-match` | as native | `testdata/run/7.4-match` |
| VR-0590 | 8.5 | both |  | `testdata/run/7.4-match` | as native | `testdata/run/7.4-match` |
| VR-0591 | 8.5 | both |  | `testdata/run/7.4-match` | as native | `testdata/run/7.4-match` |
| VR-0592 | 8.5 | both |  | `testdata/run/7.4-match` | as native | `testdata/run/7.4-match` |
| VR-0593 | 8.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0594 | 8.6 | front | `testdata/errors/10.3-routes.vare` |  |  |  |
| VR-0595 | 8.6 | front | `testdata/errors/27.6-routes.vare` |  |  |  |
| VR-0596 | 8.6 | front | `testdata/errors/7.6-routes.vare` |  |  |  |
| VR-0597 | 8.6 | front | `testdata/errors/7.6-routes.vare` |  |  |  |
| VR-0598 | 8.6 | front | `testdata/errors/37.2-init-route.vare`, `testdata/errors/37.2-init-tag.vare` |  |  |  |
| VR-0599 | 8.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0600 | 8.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0601 | 8.6 | front | `testdata/errors/7.6-routes.vare` |  |  |  |
| VR-0602 | 8.6 | front | `internal/routes.TestInterfaceValue`, `std/vare/routes.TestInterfaceValue` |  |  |  |
| VR-0603 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0604 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0605 | 8.6 | front | `testdata/errors/7.6-routes.vare` |  |  |  |
| VR-0606 | 8.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0607 | 8.6 | front | `std/vare/types.TestWithReceiver`, `testdata/errors/7.6-routes.vare` |  |  |  |
| VR-0608 | 8.6 | front | `testdata/errors/27.6-routes.vare` |  |  |  |
| VR-0609 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0610 | 8.6 | both |  | `testdata/run/21.2-alias-route` | as native | `testdata/run/21.2-alias-route` |
| VR-0611 | 8.6 | front | `testdata/errors/27.6-routes.vare` |  |  |  |
| VR-0612 | 8.6 | front | `testdata/errors/38.4-forwarding-routes.vare`, `testdata/errors/7.6-routes.vare` |  |  |  |
| VR-0613 | 8.6 | front | `testdata/errors/7.7-routes.vare` |  |  |  |
| VR-0614 | 8.6 | front | `testdata/errors/38.4-forwarding-routes.vare`, `testdata/errors/7.7-routes.vare` |  |  |  |
| VR-0615 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0616 | 8.6 | front | `testdata/errors/7.7-routes.vare` |  |  |  |
| VR-0617 | 8.6 | front | `internal/routes.TestInterfaceValue`, `std/vare/routes.TestInterfaceValue` |  |  |  |
| VR-0618 | 8.6 | front | `internal/types.TestTypeInstances`, `std/vare/types.TestTypeInstances` |  |  |  |
| VR-0619 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0620 | 8.6 | front | `internal/routes.TestCalledLiteral`, `std/vare/routes.TestCalledLiteral`, `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0621 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0622 | 8.6 | front | `testdata/errors/9.1-routes.vare` |  |  |  |
| VR-0623 | 8.6 | front | `testdata/errors/9.1-routes.vare` |  |  |  |
| VR-0624 | 8.6 | front | `internal/build.TestNoStepGrows` |  |  |  |
| VR-0625 | 8.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0626 | 8.6 | front | `internal/types.TestTypeInstances`, `std/vare/types.TestTypeInstances` |  |  |  |
| VR-0627 | 8.6 | front | `testdata/errors/10.2-routes.vare` |  |  |  |
| VR-0628 | 8.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0629 | 8.6 | front | `testdata/errors/10.2-routes.vare` |  |  |  |
| VR-0630 | 8.6 | front | `testdata/errors/10.2-routes.vare` |  |  |  |
| VR-0631 | 8.6 | front | `testdata/errors/10.2-routes.vare` |  |  |  |
| VR-0632 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0633 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0634 | 8.6 | front | `testdata/errors/10.2-route-names.vare` |  |  |  |
| VR-0635 | 8.6 | front | `testdata/errors/10.2-route-names.vare` |  |  |  |
| VR-0636 | 8.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0637 | 8.6 | front | `testdata/errors/7.7-routes.vare` |  |  |  |
| VR-0638 | 8.6 | front | `testdata/errors/10.3-outcomes.vare`, `testdata/errors/37.2-init-tag.vare` |  |  |  |
| VR-0639 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0640 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0641 | 8.6 | front | `testdata/errors/27.6-route-checks.vare` |  |  |  |
| VR-0642 | 9.1 | both |  | `testdata/run/7.9-recursive` | as native | `testdata/run/7.9-recursive` |
| VR-0643 | 9.1 | both |  | `testdata/run/7.2-try` | as native | `testdata/run/7.2-try` |
| VR-0644 | 9.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0645 | 9.1 | both |  | `testdata/run/7.9-recursive` | as native | `testdata/run/7.9-recursive` |
| VR-0646 | 9.1 | both |  | `testdata/run/7.2-try` | as native | `testdata/run/7.2-try` |
| VR-0647 | 9.1 | both |  | `testdata/run/7.2-try` | as native | `testdata/run/7.2-try` |
| VR-0648 | 9.1 | both |  | `testdata/run/7.2-try` | as native | `testdata/run/7.2-try` |
| VR-0649 | 9.1 | front | `testdata/errors/26.7-read`, `testdata/errors/7.2-cant.vare` |  |  |  |
| VR-0650 | 9.1 | front | `testdata/errors/7.2-cant.vare` |  |  |  |
| VR-0651 | 9.1 | front | `testdata/errors/27.6-errors.vare` |  |  |  |
| VR-0652 | 9.1 | front | `testdata/errors/7.2-cant.vare` |  |  |  |
| VR-0653 | 9.1 | front | `testdata/errors/27.6-errors.vare` |  |  |  |
| VR-0654 | 9.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0655 | 9.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0656 | 9.1 | both |  | `testdata/run/7.2-try` | as native | `testdata/run/7.2-try` |
| VR-0657 | 9.1 | both |  | `testdata/run/7.2-try` | as native | `testdata/run/7.2-try` |
| VR-0658 | 9.1 | both |  | `testdata/run/7.2-panic-after-try`, `testdata/run/7.2-try` | as native | `testdata/run/7.2-panic-after-try`, `testdata/run/7.2-try` |
| VR-0659 | 9.1 | front | `testdata/errors/7.2-cant.vare` |  |  |  |
| VR-0660 | 9.1 | front | `testdata/errors/7.2-cant.vare` |  |  |  |
| VR-0661 | 9.1 | both |  | `testdata/run/7.2-try` | as native | `testdata/run/7.2-try` |
| VR-0662 | 9.1 | both |  | `testdata/run/7.2-packages`, `testdata/run/7.7-accepted` | as native | `testdata/run/7.2-packages`, `testdata/run/7.7-accepted` |
| VR-0663 | 9.1 | both |  | `testdata/run/7.2-packages` | as native | `testdata/run/7.2-packages` |
| VR-0664 | 9.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0665 | 9.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0666 | 9.1 | front | `testdata/errors/5.2-defer.vare` |  |  |  |
| VR-0667 | 9.2 | both |  | `testdata/run/21.11-fail-named-message`, `testdata/run/7.3-fail` | as native | `testdata/run/21.11-fail-named-message`, `testdata/run/7.3-fail` |
| VR-0668 | 9.2 | front | `testdata/errors/7.3-fail.vare` |  |  |  |
| VR-0669 | 9.2 | front | `testdata/errors/7.3-fail.vare` |  |  |  |
| VR-0670 | 9.2 | front | `testdata/errors/7.3-fail.vare` |  |  |  |
| VR-0671 | 9.2 | front | `testdata/errors/27.6-errors.vare` |  |  |  |
| VR-0672 | 9.2 | front | `testdata/errors/7.3-fail.vare` |  |  |  |
| VR-0673 | 9.2 | front | `testdata/errors/7.3-fail.vare` |  |  |  |
| VR-0674 | 9.2 | front | `testdata/errors/7.3-fail.vare` |  |  |  |
| VR-0675 | 9.2 | both |  | `testdata/run/7.3-fail` | as native | `testdata/run/7.3-fail` |
| VR-0676 | 9.2 | both |  | `testdata/run/7.4-metadata` | as native | `testdata/run/7.4-metadata` |
| VR-0677 | 9.2 | both |  | `testdata/run/7.3-fail` | as native | `testdata/run/7.3-fail` |
| VR-0678 | 9.2 | both |  | `testdata/run/7.2-panic-after-try` | as native | `testdata/run/7.2-panic-after-try` |
| VR-0679 | 9.2 | both |  | `testdata/run/7.3-packages` | as native | `testdata/run/7.3-packages` |
| VR-0680 | 9.2 | front | `testdata/errors/27.6-errors.vare` |  |  |  |
| VR-0681 | 9.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0682 | 9.2 | front | `testdata/errors/27.6-errors.vare` |  |  |  |
| VR-0683 | 9.2 | front | `testdata/errors/27.6-errors.vare` |  |  |  |
| VR-0684 | 9.2 | front | `testdata/errors/7.8-interface-tags.vare` |  |  |  |
| VR-0685 | 9.2 | both |  | `testdata/run/7.8-reader` | as native | `testdata/run/7.8-reader` |
| VR-0686 | 9.2 | both |  | `testdata/run/7.8-reader` | as native | `testdata/run/7.8-reader` |
| VR-0687 | 9.2 | front | `testdata/errors/27.6-errors.vare` |  |  |  |
| VR-0688 | 9.2 | front | `testdata/errors/7.8-interface-tags.vare` |  |  |  |
| VR-0689 | 9.2 | both |  | `testdata/run/6.3-packages`, `testdata/run/7.8-packages` | as native | `testdata/run/6.3-packages`, `testdata/run/7.8-packages` |
| VR-0690 | 9.2 | both |  | `testdata/run/7.8-packages` | as native | `testdata/run/7.8-packages` |
| VR-0691 | 9.2 | front | `testdata/errors/7.8-interface-tags.vare` |  |  |  |
| VR-0692 | 9.2 | front | `testdata/errors/7.8-interface-tags.vare` |  |  |  |
| VR-0693 | 9.2 | both |  | `testdata/run/7.8-reader` | as native | `testdata/run/7.8-reader` |
| VR-0694 | 9.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0695 | 9.3 | both |  | `testdata/run/21.11-fail-named-message` | as native | `testdata/run/21.11-fail-named-message` |
| VR-0696 | 9.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0697 | 9.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0698 | 9.3 | both |  | `testdata/run/7.4-metadata` | as native | `testdata/run/7.4-metadata` |
| VR-0699 | 9.3 | both |  | `testdata/run/7.4-metadata` | as native | `testdata/run/7.4-metadata` |
| VR-0700 | 9.3 | both |  | `testdata/run/7.4-trace` | as native | `testdata/run/7.4-trace` |
| VR-0701 | 9.3 | both |  | `testdata/run/7.4-clone` | as native | `testdata/run/7.4-clone` |
| VR-0702 | 9.3 | both |  | `std/errors.TestReduced` | as native | `std/errors.TestReduced` |
| VR-0703 | 9.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0704 | 9.3 | both |  | `testdata/run/7.3-fail`, `testdata/run/7.3-packages` | as native | `testdata/run/7.3-fail`, `testdata/run/7.3-packages` |
| VR-0705 | 9.3 | both |  | `testdata/run/7.3-fail` | as native | `testdata/run/7.3-fail` |
| VR-0706 | 9.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0707 | 9.3 | front | `testdata/errors/7.4-errors.vare` |  |  |  |
| VR-0708 | 9.3 | both |  | `testdata/run/7.4-panic-nil-clone`, `testdata/run/7.4-panic-nil-message`, `testdata/run/7.4-panic-nil-metadata`, `testdata/run/7.4-panic-nil-route` | as native | `testdata/run/7.4-panic-nil-clone`, `testdata/run/7.4-panic-nil-message`, `testdata/run/7.4-panic-nil-metadata`, `testdata/run/7.4-panic-nil-route` |
| VR-0709 | 9.3 | front | `testdata/errors/7.4-errors.vare` |  |  |  |
| VR-0710 | 9.3 | front | `testdata/errors/7.4-errors.vare` |  |  |  |
| VR-0711 | 9.3 | front | `testdata/errors/7.4-errors.vare` |  |  |  |
| VR-0712 | 9.3 | both |  | `testdata/run/7.4-trace` | as native | `testdata/run/7.4-trace` |
| VR-0713 | 9.3 | both |  | `testdata/run/7.4-trace` | as native | `testdata/run/7.4-trace` |
| VR-0714 | 9.3 | both |  | `testdata/run/7.4-trace` | as native | `testdata/run/7.4-trace` |
| VR-0715 | 9.3 | both |  | `testdata/run/7.4-trace` | as native | `testdata/run/7.4-trace` |
| VR-0716 | 9.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0717 | 9.3 | both |  | `testdata/run/7.4-clone` | as native | `testdata/run/7.4-clone` |
| VR-0718 | 9.3 | both |  | `testdata/run/7.4-clone` | as native | `testdata/run/7.4-clone` |
| VR-0719 | 9.3 | both |  | `testdata/run/7.4-clone` | as native | `testdata/run/7.4-clone` |
| VR-0720 | 9.4 | both |  | `testdata/run/7.3-memory` | as native | `testdata/run/7.3-memory` |
| VR-0721 | 9.4 | both |  | `testdata/run/7.3-memory` | as native | `testdata/run/7.3-memory` |
| VR-0722 | 9.4 | both |  | `testdata/run/7.3-memory` | as native | `testdata/run/7.3-memory` |
| VR-0723 | 9.4 | both |  | `testdata/run/7.3-memory` | as native | `testdata/run/7.3-memory` |
| VR-0724 | 9.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0725 | 9.4 | both |  | `testdata/run/7.4-clone` | as native | `testdata/run/7.4-clone` |
| VR-0726 | 9.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0727 | 9.5 | front | `testdata/errors/7.6-routes.vare` |  |  |  |
| VR-0728 | 9.5 | front | `testdata/errors/7.6-routes.vare` |  |  |  |
| VR-0729 | 9.5 | front | `testdata/errors/27.6-errors.vare` |  |  |  |
| VR-0730 | 9.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0731 | 9.5 | both |  | `testdata/run/7.6-challenge`, `testdata/run/7.6-routes`, `testdata/vtest/8.4-errors-port.TestChallenge` | as native | `testdata/run/7.6-challenge`, `testdata/run/7.6-routes`, `testdata/vtest/8.4-errors-port.TestChallenge` |
| VR-0732 | 9.5 | both |  | `testdata/run/7.6-routes` | as native | `testdata/run/7.6-routes` |
| VR-0733 | 9.5 | both |  | `testdata/run/7.6-routes` | as native | `testdata/run/7.6-routes` |
| VR-0734 | 9.5 | both |  | `testdata/run/7.6-challenge` | as native | `testdata/run/7.6-challenge` |
| VR-0735 | 9.5 | both |  | `testdata/run/7.6-challenge` | as native | `testdata/run/7.6-challenge` |
| VR-0736 | 9.5 | front | `testdata/errors/7.6-routes.vare` |  |  |  |
| VR-0737 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0738 | 9.6 | both |  | `testdata/run/53.1-package-move`, `testdata/run/7.5-life` | as native | `testdata/run/53.1-package-move`, `testdata/run/7.5-life` |
| VR-0739 | 9.6 | both |  | `testdata/run/30.10-return-looked-at`, `testdata/run/7.5-life` | as native | `testdata/run/30.10-return-looked-at`, `testdata/run/7.5-life` |
| VR-0740 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0741 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0742 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0743 | 9.6 | both |  | `std/errors.TestReduced` | as native | `std/errors.TestReduced` |
| VR-0744 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0745 | 9.6 | both |  | `testdata/run/53.1-package-move`, `testdata/run/53.2-map-error-pair`, `testdata/run/7.5-life` | as native | `testdata/run/53.1-package-move`, `testdata/run/53.2-map-error-pair`, `testdata/run/7.5-life` |
| VR-0746 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0747 | 9.6 | both |  | `testdata/run/7.5-life` | as native | `testdata/run/7.5-life` |
| VR-0748 | 9.6 | both |  | `testdata/run/23.1-lent`, `testdata/run/30.10-results-lent`, `testdata/run/7.5-life` | as native | `testdata/run/23.1-lent`, `testdata/run/30.10-results-lent`, `testdata/run/7.5-life` |
| VR-0749 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0750 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0751 | 9.6 | front | `testdata/errors/53.6-fail-lent.vare`, `testdata/errors/7.5-life.vare` |  |  |  |
| VR-0752 | 9.6 | both |  | `testdata/run/53.2-map-error-pair` | as native | `testdata/run/53.2-map-error-pair` |
| VR-0753 | 9.6 | front | `testdata/errors/23.1-lent.vare`, `testdata/errors/53.2-range-errors.vare` |  |  |  |
| VR-0754 | 9.6 | front | `testdata/errors/23.1-lent.vare`, `testdata/errors/7.5-life.vare` |  |  |  |
| VR-0755 | 9.6 | both |  | `testdata/run/23.1-lent` | as native | `testdata/run/23.1-lent` |
| VR-0756 | 9.6 | both |  | `testdata/run/23.1-lent` | as native | `testdata/run/23.1-lent` |
| VR-0757 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0758 | 9.6 | both |  | `testdata/run/7.5-life` | as native | `testdata/run/7.5-life` |
| VR-0759 | 9.6 | both |  | `testdata/run/30.10-results-lent`, `testdata/run/30.10-return-looked-at` | as native | `testdata/run/30.10-results-lent`, `testdata/run/30.10-return-looked-at` |
| VR-0760 | 9.6 | both |  | `testdata/run/7.5-life` | as native | `testdata/run/7.5-life` |
| VR-0761 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0762 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0763 | 9.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0764 | 9.6 | both |  | `testdata/run/7.5-generic` | as native | `testdata/run/7.5-generic` |
| VR-0765 | 9.6 | both |  | `testdata/run/7.5-generic` | as native | `testdata/run/7.5-generic` |
| VR-0766 | 9.6 | both |  | `testdata/run/7.5-generic` | as native | `testdata/run/7.5-generic` |
| VR-0767 | 9.6 | both |  | `testdata/run/7.5-generic` | as native | `testdata/run/7.5-generic` |
| VR-0768 | 9.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0769 | 9.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0770 | 9.8 | both |  | `testdata/run/26.7-compat`, `testdata/run/26.7-error-json` | as native | `testdata/run/26.7-compat`, `testdata/run/26.7-error-json` |
| VR-0771 | 9.8 | both |  | `testdata/run/26.7-nil-json` | as native | `testdata/run/26.7-nil-json` |
| VR-0772 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0773 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0774 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0775 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0776 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0777 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0778 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0779 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0780 | 9.8 | front | `testdata/errors/26.7-read` |  |  |  |
| VR-0781 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0782 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0783 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0784 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0785 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0786 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0787 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0788 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0789 | 9.8 | both |  | `testdata/run/26.7-error-json` | as native | `testdata/run/26.7-error-json` |
| VR-0790 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0791 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0792 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0793 | 9.8 | both |  | `testdata/vtest/8.3-tag-only.TestTagCase` | as native | `testdata/vtest/8.3-tag-only.TestTagCase` |
| VR-0794 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0795 | 9.8 | both |  | `testdata/run/26.7-error-json` | as native | `testdata/run/26.7-error-json` |
| VR-0796 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0797 | 9.8 | both |  | `testdata/vtest/26.7-ledger.TestFromOutside` | as native | `testdata/vtest/26.7-ledger.TestFromOutside` |
| VR-0798 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0799 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0800 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0801 | 9.8 | both |  | `std/errors.TestLimits`, `testdata/vtest/26.8-json.TestTreeTooLarge` | as native | `std/errors.TestLimits`, `testdata/vtest/26.8-json.TestTreeTooLarge` |
| VR-0802 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0803 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0804 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0805 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0806 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0807 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0808 | 9.8 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0809 | 10.1 | both |  | `testdata/run/10.1-outcomes`, `testdata/vtest/10.3-tree.TestATreeGrowsManyBranches` | as native | `testdata/run/10.1-outcomes`, `testdata/vtest/10.3-tree.TestATreeGrowsManyBranches` |
| VR-0810 | 10.1 | front | `testdata/errors/10.1-grow.vare` |  |  |  |
| VR-0811 | 10.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0812 | 10.1 | both |  | `testdata/run/10.1-outcomes` | as native | `testdata/run/10.1-outcomes` |
| VR-0813 | 10.1 | front | `testdata/errors/10.1-grow.vare` |  |  |  |
| VR-0814 | 10.1 | front | `testdata/errors/10.1-grow.vare` |  |  |  |
| VR-0815 | 10.1 | front | `testdata/errors/10.1-grow.vare` |  |  |  |
| VR-0816 | 10.1 | front | `testdata/errors/10.1-grow.vare` |  |  |  |
| VR-0817 | 10.1 | front | `testdata/errors/10.1-grow.vare` |  |  |  |
| VR-0818 | 10.1 | front | `testdata/errors/10.1-grow.vare` |  |  |  |
| VR-0819 | 10.1 | front | `testdata/errors/27.6-outcomes.vare` |  |  |  |
| VR-0820 | 10.1 | front | `testdata/errors/27.6-outcomes.vare` |  |  |  |
| VR-0821 | 10.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0822 | 10.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0823 | 10.2 | both |  | `testdata/run/10.1-outcomes` | as native | `testdata/run/10.1-outcomes` |
| VR-0824 | 10.2 | both |  | `testdata/run/10.1-outcomes`, `testdata/run/10.1-roots`, `testdata/vtest/10.1-grow.TestRootIsTheTest` | as native | `testdata/run/10.1-outcomes`, `testdata/run/10.1-roots`, `testdata/vtest/10.1-grow.TestRootIsTheTest` |
| VR-0825 | 10.2 | both |  | `testdata/run/10.1-roots`, `testdata/run/53.2-range-fate`, `testdata/vtest/10.1-grow.TestRootIsTheTest` | as native | `testdata/run/10.1-roots`, `testdata/run/53.2-range-fate`, `testdata/vtest/10.1-grow.TestRootIsTheTest` |
| VR-0826 | 10.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0827 | 10.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0828 | 10.2 | both |  | `testdata/vtest/26.3-thread.TestStartedAndJoined` | as native | `testdata/vtest/26.3-thread.TestStartedAndJoined` |
| VR-0829 | 10.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0830 | 10.2 | both |  | `testdata/run/10.1-roots`, `testdata/vtest/10.9-fork.TestFork_CarriesThePathThroughAQueue` | as native | `testdata/run/10.1-roots`, `testdata/vtest/10.9-fork.TestFork_CarriesThePathThroughAQueue` |
| VR-0831 | 10.2 | both |  | `testdata/run/10.1-roots` | as native | `testdata/run/10.1-roots` |
| VR-0832 | 10.2 | both |  | `testdata/run/10.1-roots`, `testdata/run/53.2-range-fate` | as native | `testdata/run/10.1-roots`, `testdata/run/53.2-range-fate` |
| VR-0833 | 10.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0834 | 10.2 | both |  | `testdata/run/10.1-roots`, `testdata/vtest/10.9-fork.TestFork_CarriesThePathThroughAQueue` | as native | `testdata/run/10.1-roots`, `testdata/vtest/10.9-fork.TestFork_CarriesThePathThroughAQueue` |
| VR-0835 | 10.2 | front | `internal/build.TestFateImport` |  |  |  |
| VR-0836 | 10.2 | front | `testdata/errors/27.6-outcomes.vare` |  |  |  |
| VR-0837 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0838 | 10.3 | front | `testdata/errors/27.6-outcomes.vare` |  |  |  |
| VR-0839 | 10.3 | front | `testdata/errors/27.6-outcomes.vare` |  |  |  |
| VR-0840 | 10.3 | both |  | `testdata/run/10.6-never` | as native | `testdata/run/10.6-never` |
| VR-0841 | 10.3 | both |  | `testdata/run/10.6-never` | as native | `testdata/run/10.6-never` |
| VR-0842 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0843 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0844 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0845 | 10.3 | both |  | `testdata/vtest/10.6-filter.TestFilters_CutATreeTheSameBeforeAndAfterLoad` | as native | `testdata/vtest/10.6-filter.TestFilters_CutATreeTheSameBeforeAndAfterLoad` |
| VR-0846 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0847 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0848 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0849 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0850 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0851 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0852 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0853 | 10.3 | both |  | `testdata/run/10.6-filters`, `testdata/vtest/10.6-ask.TestSequels_SayWhatCameOfEachLeaf` | as native | `testdata/run/10.6-filters`, `testdata/vtest/10.6-ask.TestSequels_SayWhatCameOfEachLeaf` |
| VR-0854 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0855 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0856 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0857 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0858 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0859 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0860 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0861 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0862 | 10.3 | both |  | `testdata/run/10.5-read`, `testdata/vtest/10.5-read.TestCountsBy_CountsTheValuesOfAKey` | as native | `testdata/run/10.5-read`, `testdata/vtest/10.5-read.TestCountsBy_CountsTheValuesOfAKey` |
| VR-0863 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0864 | 10.3 | both |  | `testdata/vtest/10.5-read.TestCountsBy_CountsTheValuesOfAKey` | as native | `testdata/vtest/10.5-read.TestCountsBy_CountsTheValuesOfAKey` |
| VR-0865 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0866 | 10.3 | both |  | `testdata/run/10.5-read`, `testdata/vtest/10.3-tree.TestATreeGrowsManyBranches`, `testdata/vtest/10.5-read.TestCountsBy_CountsTheValuesOfAKey` | as native | `testdata/run/10.5-read`, `testdata/vtest/10.3-tree.TestATreeGrowsManyBranches`, `testdata/vtest/10.5-read.TestCountsBy_CountsTheValuesOfAKey` |
| VR-0867 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0868 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0869 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0870 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0871 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0872 | 10.3 | both |  | `testdata/vtest/26.8-ticks.TestLongRepeat` | as native | `testdata/vtest/26.8-ticks.TestLongRepeat` |
| VR-0873 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0874 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0875 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0876 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0877 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0878 | 10.3 | both |  | `testdata/vtest/26.8-raw.TestMarkedString` | as native | `testdata/vtest/26.8-raw.TestMarkedString` |
| VR-0879 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0880 | 10.3 | both |  | `testdata/vtest/26.8-raw.TestMarkedString` | as native | `testdata/vtest/26.8-raw.TestMarkedString` |
| VR-0881 | 10.3 | both |  | `testdata/run/10.7-recording`, `testdata/run/26.8-tree-json`, `testdata/vtest/26.8-json.TestTreeThereAndBack` | as native | `testdata/run/10.7-recording`, `testdata/run/26.8-tree-json`, `testdata/vtest/26.8-json.TestTreeThereAndBack` |
| VR-0882 | 10.3 | both |  | `testdata/vtest/26.8-json.TestEmptyTree` | as native | `testdata/vtest/26.8-json.TestEmptyTree` |
| VR-0883 | 10.3 | both |  | `testdata/vtest/10.8-tape.TestTape_AValueThatJSONCannotHold` | as native | `testdata/vtest/10.8-tape.TestTape_AValueThatJSONCannotHold` |
| VR-0884 | 10.3 | both |  | `testdata/vtest/26.8-json.TestTreeTooLarge` | as native | `testdata/vtest/26.8-json.TestTreeTooLarge` |
| VR-0885 | 10.3 | both |  | `testdata/vtest/26.8-json.TestTicks` | as native | `testdata/vtest/26.8-json.TestTicks` |
| VR-0886 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0887 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0888 | 10.3 | both |  | `testdata/vtest/10.1-grow.TestRootIsTheTest` | as native | `testdata/vtest/10.1-grow.TestRootIsTheTest` |
| VR-0889 | 10.3 | both |  | `testdata/vtest/26.8-json.TestTreeThereAndBack` | as native | `testdata/vtest/26.8-json.TestTreeThereAndBack` |
| VR-0890 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0891 | 10.3 | both |  | `testdata/run/10.7-recording` | as native | `testdata/run/10.7-recording` |
| VR-0892 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0893 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0894 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0895 | 10.3 | both |  | `testdata/run/10.8-tape`, `testdata/vtest/10.7-compat.TestLoad_AGameOfTheGoPackage`, `testdata/vtest/10.8-tape.TestTape_ARecordedRoundIsPlayedAgainFromTheFile` | as native | `testdata/run/10.8-tape`, `testdata/vtest/10.7-compat.TestLoad_AGameOfTheGoPackage`, `testdata/vtest/10.8-tape.TestTape_ARecordedRoundIsPlayedAgainFromTheFile` |
| VR-0896 | 10.3 | both |  | `testdata/run/10.8-replay`, `testdata/run/10.8-tape`, `testdata/vtest/10.8-tape.TestTape_ARecordedRoundIsPlayedAgainFromTheFile` | as native | `testdata/run/10.8-replay`, `testdata/run/10.8-tape`, `testdata/vtest/10.8-tape.TestTape_ARecordedRoundIsPlayedAgainFromTheFile` |
| VR-0897 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0898 | 10.3 | both |  | `testdata/vtest/10.8-tape.TestTape_ARecordedRoundIsPlayedAgainFromTheFile`, `testdata/vtest/26.8-ticks.TestLongRepeat` | as native | `testdata/vtest/10.8-tape.TestTape_ARecordedRoundIsPlayedAgainFromTheFile`, `testdata/vtest/26.8-ticks.TestLongRepeat` |
| VR-0899 | 10.3 | both |  | `testdata/run/10.8-tape`, `testdata/vtest/10.7-dump.TestTick_NumbersTheLeaves` | as native | `testdata/run/10.8-tape`, `testdata/vtest/10.7-dump.TestTick_NumbersTheLeaves` |
| VR-0900 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0901 | 10.3 | both |  | `testdata/run/10.8-replay` | as native | `testdata/run/10.8-replay` |
| VR-0902 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0903 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0904 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0905 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0906 | 10.3 | both |  | `testdata/vtest/10.8-tape.TestTape_AValueThatDoesNotFit` | as native | `testdata/vtest/10.8-tape.TestTape_AValueThatDoesNotFit` |
| VR-0907 | 10.3 | both |  | `testdata/vtest/10.8-tape.TestTape_AValueThatJSONCannotHold` | as native | `testdata/vtest/10.8-tape.TestTape_AValueThatJSONCannotHold` |
| VR-0908 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0909 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0910 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0911 | 10.3 | both |  | `testdata/run/10.8-replay` | as native | `testdata/run/10.8-replay` |
| VR-0912 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0913 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0914 | 10.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0915 | 10.3 | both |  | `testdata/run/10.3-threads` | as native | `testdata/run/10.3-threads` |
| VR-0916 | 10.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0917 | 10.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0918 | 10.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0919 | 10.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0920 | 10.4 | both |  | `testdata/vtest/10.1-grow.TestNoTree` | as native | `testdata/vtest/10.1-grow.TestNoTree` |
| VR-0921 | 10.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0922 | 10.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0923 | 10.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0924 | 10.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0925 | 10.4 | both |  | `testdata/run/10.1-no-fate` | as native | `testdata/run/10.1-no-fate` |
| VR-0926 | 10.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0927 | 10.4 | both |  | `testdata/run/10.1-no-fate` | as native | `testdata/run/10.1-no-fate` |
| VR-0928 | 10.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0929 | 10.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0930 | 11.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0931 | 11.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0932 | 11.1 | both |  | `testdata/run/5.5-temp` | as native | `testdata/run/5.5-temp` |
| VR-0933 | 11.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0934 | 11.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0935 | 11.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0936 | 11.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0937 | 11.1 | both |  | `testdata/run/5.1-context`, `testdata/run/5.1-packages` | as native | `testdata/run/5.1-context`, `testdata/run/5.1-packages` |
| VR-0938 | 11.1 | front | `testdata/errors/5.1-context.vare` |  |  |  |
| VR-0939 | 11.1 | front | `testdata/errors/5.1-context.vare` |  |  |  |
| VR-0940 | 11.1 | front | `testdata/errors/5.1-context.vare` |  |  |  |
| VR-0941 | 11.1 | both |  | `testdata/run/5.1-context` | as native | `testdata/run/5.1-context` |
| VR-0942 | 11.1 | both |  | `testdata/run/37.2-init-memory` | as native | `testdata/run/37.2-init-memory` |
| VR-0943 | 11.1 | both |  | `testdata/vtest/8.2-no-leak-check.TestHeap` | as native | `testdata/vtest/8.2-no-leak-check.TestHeap` |
| VR-0944 | 11.1 | both |  | `std/thread.TestContext`, `testdata/vtest/9.3-thread.TestContext` | as native | `std/thread.TestContext`, `testdata/vtest/9.3-thread.TestContext` |
| VR-0945 | 11.2 | both |  | `testdata/run/5.2-alloc` | as native | `testdata/run/5.2-alloc` |
| VR-0946 | 11.2 | both |  | `testdata/run/5.2-alloc` | as native | `testdata/run/5.2-alloc` |
| VR-0947 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0948 | 11.2 | both |  | `testdata/run/31.9-panics`, `testdata/run/5.2-panic-make-capacity`, `testdata/run/5.2-panic-make-huge`, `testdata/run/5.2-panic-make-length` | as native | `testdata/run/31.9-panics`, `testdata/run/5.2-panic-make-capacity`, `testdata/run/5.2-panic-make-huge`, `testdata/run/5.2-panic-make-length` |
| VR-0949 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0950 | 11.2 | front | `testdata/errors/5.2-new-make.vare`, `testdata/errors/5.6-clone.vare` |  |  |  |
| VR-0951 | 11.2 | both |  | `testdata/run/5.1-packages` | as native | `testdata/run/5.1-packages` |
| VR-0952 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0953 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0954 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0955 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0956 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0957 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0958 | 11.2 | both |  | `testdata/run/11.12-strings` | as native | `testdata/run/11.12-strings` |
| VR-0959 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0960 | 11.2 | both |  | `std/mem.TestTrackingBadFrees` | as native | `std/mem.TestTrackingBadFrees` |
| VR-0961 | 11.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-0962 | 11.2 | front | `testdata/errors/5.2-free.vare`, `testdata/errors/53.8-free.vare` |  |  |  |
| VR-0963 | 11.2 | both |  | `testdata/run/5.2-alloc`, `testdata/run/5.2-panic-free-nil-allocator`, `testdata/run/53.8-free-string` | as native | `testdata/run/5.2-alloc`, `testdata/run/5.2-panic-free-nil-allocator`, `testdata/run/53.8-free-string` |
| VR-0964 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0965 | 11.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0966 | 11.2 | both |  | `testdata/run/31.9-panics`, `testdata/run/42.2-oom`, `testdata/run/42.3-oom`, `testdata/run/5.2-no-memory`, `testdata/run/5.2-panic-make`, `testdata/run/5.2-panic-new`, `testdata/run/5.2-panic-nil-allocator` | as native | `testdata/run/31.9-panics`, `testdata/run/42.2-oom`, `testdata/run/42.3-oom`, `testdata/run/5.2-no-memory`, `testdata/run/5.2-panic-make`, `testdata/run/5.2-panic-new`, `testdata/run/5.2-panic-nil-allocator` |
| VR-0967 | 11.2 | both |  | `testdata/run/30.8-type-size`, `testdata/run/31.10-no-memory-ok` | as native | `testdata/run/30.8-type-size`, `testdata/run/31.10-no-memory-ok` |
| VR-0968 | 11.2 | both |  | `testdata/run/31.9-panics`, `testdata/run/5.2-panic-free-nil-allocator`, `testdata/run/5.2-panic-nil-allocator`, `testdata/run/5.3-panic-append-nil-allocator`, `testdata/run/5.4-panic-nil-allocator` | as native | `testdata/run/31.9-panics`, `testdata/run/5.2-panic-free-nil-allocator`, `testdata/run/5.2-panic-nil-allocator`, `testdata/run/5.3-panic-append-nil-allocator`, `testdata/run/5.4-panic-nil-allocator` |
| VR-0969 | 11.2 | front | `testdata/errors/5.2-new-make.vare` |  |  |  |
| VR-0970 | 11.2 | front | `testdata/errors/5.2-defer.vare` |  |  |  |
| VR-0971 | 11.2 | front | `testdata/errors/5.2-defer.vare` |  |  |  |
| VR-0972 | 11.2 | front | `testdata/errors/53.7-view.vare` |  |  |  |
| VR-0973 | 11.2 | front | `testdata/errors/53.7-view.vare` |  |  |  |
| VR-0974 | 11.2 | front | `internal/types.TestReturnedAddress` |  |  |  |
| VR-0975 | 11.2 | front | `testdata/errors/27.6-types.vare` |  |  |  |
| VR-0976 | 11.2 | front | `testdata/errors/53.7-view.vare` |  |  |  |
| VR-0977 | 11.2 | front | `internal/types.TestCaptures`, `std/vare/types.TestCaptures` |  |  |  |
| VR-0978 | 11.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0979 | 11.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0980 | 11.3 | both |  | `testdata/run/11.23-literal-address` | as native | `testdata/run/11.23-literal-address` |
| VR-0981 | 11.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0982 | 11.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0983 | 11.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0984 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0985 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0986 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0987 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0988 | 11.4 | both |  | `std/runtime.TestGiveBackOthers` | as native | `std/runtime.TestGiveBackOthers` |
| VR-0989 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0990 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0991 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0992 | 11.4 | both |  | `std/runtime.TestGiveBackOthers` | as native | `std/runtime.TestGiveBackOthers` |
| VR-0993 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0994 | 11.4 | both |  | `testdata/run/5.5-arena` | as native | `testdata/run/5.5-arena` |
| VR-0995 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0996 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-0997 | 11.4 | front | `testdata/errors/27.6-outcomes.vare` |  |  |  |
| VR-0998 | 11.4 | both |  | `testdata/run/15.2-heap`, `testdata/run/5.1-heap` | as native | `testdata/run/15.2-heap`, `testdata/run/5.1-heap` |
| VR-0999 | 11.4 | both |  | `testdata/run/5.5-pages` | as native | `testdata/run/5.5-pages` |
| VR-1000 | 11.4 | both |  | `testdata/run/5.5-arena` | as native | `testdata/run/5.5-arena` |
| VR-1001 | 11.4 | both |  | `testdata/run/5.5-fixed` | as native | `testdata/run/5.5-fixed` |
| VR-1002 | 11.4 | both |  | `testdata/run/5.5-fallback` | as native | `testdata/run/5.5-fallback` |
| VR-1003 | 11.4 | both |  | `testdata/run/5.5-pool` | as native | `testdata/run/5.5-pool` |
| VR-1004 | 11.4 | both |  | `testdata/run/5.5-tracking`, `testdata/run/8.2-tracking-routes` | as native | `testdata/run/5.5-tracking`, `testdata/run/8.2-tracking-routes` |
| VR-1005 | 11.4 | both |  | `testdata/run/5.5-failing` | as native | `testdata/run/5.5-failing` |
| VR-1006 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1007 | 11.4 | both |  | `testdata/run/15.2-heap` | as native | `testdata/run/15.2-heap` |
| VR-1008 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1009 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1010 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1011 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1012 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1013 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1014 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1015 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1016 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1017 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1018 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1019 | 11.4 | both |  | `testdata/run/5.5-fallback` | as native | `testdata/run/5.5-fallback` |
| VR-1020 | 11.4 | both |  | `testdata/run/5.5-pool` | as native | `testdata/run/5.5-pool` |
| VR-1021 | 11.4 | both |  | `testdata/run/5.5-tracking`, `testdata/run/54.2-history` | as native | `testdata/run/5.5-tracking`, `testdata/run/54.2-history` |
| VR-1022 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1023 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1024 | 11.4 | both |  | `std/runtime.TestGiveBackArena` | as native | `std/runtime.TestGiveBackArena` |
| VR-1025 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1026 | 11.4 | both |  | `testdata/run/5.5-pages` | as native | `testdata/run/5.5-pages` |
| VR-1027 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1028 | 11.4 | both |  | `testdata/run/30.10-fixed-resize-nothing`, `testdata/run/5.5-fixed` | as native | `testdata/run/30.10-fixed-resize-nothing`, `testdata/run/5.5-fixed` |
| VR-1029 | 11.4 | front | `testdata/errors/5.5-mem.vare` |  |  |  |
| VR-1030 | 11.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1031 | 11.5 | both |  | `testdata/run/3.4-index`, `testdata/run/3.5-bounds`, `testdata/run/3.5-index-array`, `testdata/run/3.5-index-increment`, `testdata/run/3.5-index-negative`, `testdata/run/3.5-index-nested`, `testdata/run/3.5-index-slice`, `testdata/run/3.5-index-store`, `testdata/run/3.5-index-uint64`, `testdata/run/3.5-index-uint8`, `testdata/run/5.3-panic-index`, `testdata/run/5.3-panic-index-empty` | as native | `testdata/run/3.4-index`, `testdata/run/3.5-bounds`, `testdata/run/3.5-index-array`, `testdata/run/3.5-index-increment`, `testdata/run/3.5-index-negative`, `testdata/run/3.5-index-nested`, `testdata/run/3.5-index-slice`, `testdata/run/3.5-index-store`, `testdata/run/3.5-index-uint64`, `testdata/run/3.5-index-uint8`, `testdata/run/5.3-panic-index`, `testdata/run/5.3-panic-index-empty` |
| VR-1032 | 11.5 | both |  | `testdata/run/3.5-bounds`, `testdata/run/3.5-slice-array`, `testdata/run/3.5-slice-high`, `testdata/run/3.5-slice-low`, `testdata/run/3.5-slice-negative`, `testdata/run/5.3-panic-slice` | as native | `testdata/run/3.5-bounds`, `testdata/run/3.5-slice-array`, `testdata/run/3.5-slice-high`, `testdata/run/3.5-slice-low`, `testdata/run/3.5-slice-negative`, `testdata/run/5.3-panic-slice` |
| VR-1033 | 11.5 | both |  | `testdata/run/3.5-slice-max` | as native | `testdata/run/3.5-slice-max` |
| VR-1034 | 11.5 | both |  | `testdata/run/5.3-no-bounds-check` | as native | `testdata/run/5.3-no-bounds-check` |
| VR-1035 | 11.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1036 | 12 | front | `testdata/errors/27.6-no-threads.vare` |  |  |  |
| VR-1037 | 12.1 | both |  | `testdata/run/9.3-threads`, `testdata/vtest/9.3-thread.TestJoin` | as native | `testdata/run/9.3-threads`, `testdata/vtest/9.3-thread.TestJoin` |
| VR-1038 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1039 | 12.1 | both |  | `testdata/run/9.3-threads`, `testdata/vtest/9.3-thread.TestJoin` | as native | `testdata/run/9.3-threads`, `testdata/vtest/9.3-thread.TestJoin` |
| VR-1040 | 12.1 | both |  | `testdata/run/9.3-threads`, `testdata/run/9.6-nested` | as native | `testdata/run/9.3-threads`, `testdata/run/9.6-nested` |
| VR-1041 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1042 | 12.1 | both |  | `std/thread.TestStartFailed`, `testdata/vtest/9.3-thread.TestStartFailed` | as native | `std/thread.TestStartFailed`, `testdata/vtest/9.3-thread.TestStartFailed` |
| VR-1043 | 12.1 | both |  | `std/thread.TestStartFailed`, `testdata/vtest/9.3-thread.TestStartFailed` | as native | `std/thread.TestStartFailed`, `testdata/vtest/9.3-thread.TestStartFailed` |
| VR-1044 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1045 | 12.1 | both |  | `std/thread.TestContext`, `testdata/vtest/9.3-thread.TestContext` | as native | `std/thread.TestContext`, `testdata/vtest/9.3-thread.TestContext` |
| VR-1046 | 12.1 | both |  | `testdata/run/9.3-service`, `testdata/run/9.6-fan-out`, `testdata/run/9.6-nested`, `testdata/vtest/9.3-thread.TestJoin`, `testdata/vtest/9.6-async-port.TestAsync_Routes` | as native | `testdata/run/9.3-service`, `testdata/run/9.6-fan-out`, `testdata/run/9.6-nested`, `testdata/vtest/9.3-thread.TestJoin`, `testdata/vtest/9.6-async-port.TestAsync_Routes` |
| VR-1047 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1048 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1049 | 12.1 | both |  | `testdata/run/15.1-many`, `testdata/run/9.3-threads` | `testdata/run/9.3-threads` | `testdata/run/15.1-many`, `testdata/run/9.3-threads` |
| VR-1050 | 12.1 | both |  | `testdata/run/9.3-threads` | as native | `testdata/run/9.3-threads` |
| VR-1051 | 12.1 | both |  | `testdata/run/9.3-detach` | as native | `testdata/run/9.3-detach` |
| VR-1052 | 12.1 | both |  | `testdata/run/9.3-detach`, `testdata/run/9.6-fan-out` | as native | `testdata/run/9.3-detach`, `testdata/run/9.6-fan-out` |
| VR-1053 | 12.1 | both |  | `testdata/run/9.3-panic-join` | as native | `testdata/run/9.3-panic-join` |
| VR-1054 | 12.1 | both |  | `testdata/run/9.3-panic-join` | as native | `testdata/run/9.3-panic-join` |
| VR-1055 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1056 | 12.1 | both |  | `testdata/run/9.3-running` | as native | `testdata/run/9.3-running` |
| VR-1057 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1058 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1059 | 12.1 | both |  | `testdata/run/41.11-pool`, `testdata/vtest/41.11-pool.TestPoolCount` | as native | `testdata/run/41.11-pool`, `testdata/vtest/41.11-pool.TestPoolCount` |
| VR-1060 | 12.1 | both |  | `testdata/run/41.11-panic-no-threads` | as native | `testdata/run/41.11-panic-no-threads` |
| VR-1061 | 12.1 | both |  | `testdata/vtest/41.11-pool.TestPoolCount` | as native | `testdata/vtest/41.11-pool.TestPoolCount` |
| VR-1062 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1063 | 12.1 | both |  | `testdata/vtest/26.3-thread.TestStartFailedAndFailedFunction` | as native | `testdata/vtest/26.3-thread.TestStartFailedAndFailedFunction` |
| VR-1064 | 12.1 | both |  | `std/thread.TestStartFailed` | as native | `std/thread.TestStartFailed` |
| VR-1065 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1066 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1067 | 12.1 | both |  | `std/thread.TestPoolOrder` | as native | `std/thread.TestPoolOrder` |
| VR-1068 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1069 | 12.1 | both |  | `testdata/run/41.11-panic-go-closed`, `testdata/run/41.11-panic-go-nil` | as native | `testdata/run/41.11-panic-go-closed`, `testdata/run/41.11-panic-go-nil` |
| VR-1070 | 12.1 | both |  | `testdata/run/41.11-pool` | as native | `testdata/run/41.11-pool` |
| VR-1071 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1072 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1073 | 12.1 | both |  | `std/thread.TestPoolEmptiesTemp` | as native | `std/thread.TestPoolEmptiesTemp` |
| VR-1074 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1075 | 12.1 | both |  | `testdata/run/41.11-pool` | as native | `testdata/run/41.11-pool` |
| VR-1076 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1077 | 12.1 | both |  | `std/thread.TestPoolWaitTwice` | as native | `std/thread.TestPoolWaitTwice` |
| VR-1078 | 12.1 | both |  | `std/thread.TestPoolCloseReturnsTheError` | as native | `std/thread.TestPoolCloseReturnsTheError` |
| VR-1079 | 12.1 | both |  | `testdata/run/41.11-panic-go-closed` | as native | `testdata/run/41.11-panic-go-closed` |
| VR-1080 | 12.1 | both |  | `testdata/run/41.11-panic-task` | as native | `testdata/run/41.11-panic-task` |
| VR-1081 | 12.1 | both |  | `std/thread.TestPoolFate` | as native | `std/thread.TestPoolFate` |
| VR-1082 | 12.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1083 | 12.2 | both |  | `testdata/run/9.4-cond`, `testdata/run/9.4-counter` | as native | `testdata/run/9.4-cond`, `testdata/run/9.4-counter` |
| VR-1084 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1085 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1086 | 12.2 | both |  | `testdata/run/9.4-cond` | as native | `testdata/run/9.4-cond` |
| VR-1087 | 12.2 | both |  | `std/sync.TestOnceFunc`, `std/sync.TestOnceValue` | as native | `std/sync.TestOnceFunc`, `std/sync.TestOnceValue` |
| VR-1088 | 12.2 | both |  | `std/sync.TestWaitGroupGo` | as native | `std/sync.TestWaitGroupGo` |
| VR-1089 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1090 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1091 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1092 | 12.2 | both |  | `testdata/run/9.4-panic-unlock`, `testdata/run/9.4-panic-waitgroup` | as native | `testdata/run/9.4-panic-unlock`, `testdata/run/9.4-panic-waitgroup` |
| VR-1093 | 12.2 | both |  | `testdata/run/36.5-atomic-threads`, `testdata/run/9.4-counter` | as native | `testdata/run/36.5-atomic-threads`, `testdata/run/9.4-counter` |
| VR-1094 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1095 | 12.2 | both |  | `testdata/run/9.5-channels` | as native | `testdata/run/9.5-channels` |
| VR-1096 | 12.2 | both |  | `testdata/run/9.5-channels` | as native | `testdata/run/9.5-channels` |
| VR-1097 | 12.2 | both |  | `testdata/run/9.5-panic-close-twice`, `testdata/run/9.5-panic-send-closed` | as native | `testdata/run/9.5-panic-close-twice`, `testdata/run/9.5-panic-send-closed` |
| VR-1098 | 12.2 | both |  | `std/sync.TestSelectFreeAfterMeeting` | as native | `std/sync.TestSelectFreeAfterMeeting` |
| VR-1099 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1100 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1101 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1102 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1103 | 12.2 | both |  | `testdata/run/9.5-channels` | as native | `testdata/run/9.5-channels` |
| VR-1104 | 12.2 | both |  | `testdata/run/9.5-channels` | as native | `testdata/run/9.5-channels` |
| VR-1105 | 12.2 | both |  | `testdata/run/9.5-channels` | as native | `testdata/run/9.5-channels` |
| VR-1106 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1107 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1108 | 12.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1109 | 12.3 | both |  | `testdata/run/26.3-processes`, `testdata/run/9.4-route` | as native | `testdata/run/26.3-processes`, `testdata/run/9.4-route` |
| VR-1110 | 12.3 | front | `testdata/errors/9.2-nostep.vare` |  |  |  |
| VR-1111 | 12.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1112 | 12.3 | both |  | `testdata/run/7.10-service`, `testdata/run/9.3-service` | as native | `testdata/run/7.10-service`, `testdata/run/9.3-service` |
| VR-1113 | 12.3 | both |  | `testdata/run/7.10-service` | as native | `testdata/run/7.10-service` |
| VR-1114 | 12.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1115 | 12.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1116 | 12.3 | both |  | `testdata/run/26.3-processes`, `testdata/vtest/26.3-thread.TestStartedAndJoined` | as native | `testdata/run/26.3-processes`, `testdata/vtest/26.3-thread.TestStartedAndJoined` |
| VR-1117 | 12.3 | both |  | `testdata/run/9.4-route` | as native | `testdata/run/9.4-route` |
| VR-1118 | 12.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1119 | 12.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1120 | 12.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1121 | 12.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1122 | 12.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1123 | 12.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1124 | 13 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1125 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1126 | 13.1 | front | `internal/build.TestFreestandingMistakes` |  |  |  |
| VR-1127 | 13.1 | front | `internal/build.TestFreestandingMistakes` |  |  |  |
| VR-1128 | 13.1 | front | `internal/build.TestFreestandingMistakes` |  |  |  |
| VR-1129 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1130 | 13.1 | front | `internal/build.TestFreestandingMistakes` |  |  |  |
| VR-1131 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1132 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1133 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1134 | 13.1 | front | `internal/build.TestFreestanding` |  |  |  |
| VR-1135 | 13.1 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1136 | 13.1 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1137 | 13.1 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1138 | 13.1 | front | `internal/build.TestCDirectives` |  |  |  |
| VR-1139 | 13.1 | both |  | `testdata/run/16.3-asm` | as native | `testdata/run/16.3-asm` |
| VR-1140 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1141 | 13.1 | front | `internal/build.TestFreestandingMistakes` |  |  |  |
| VR-1142 | 13.1 | front | `internal/build.TestFreestandingThreads` |  |  |  |
| VR-1143 | 13.1 | front | `testdata/errors/31.4-no-handler-freestanding` |  |  |  |
| VR-1144 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1145 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1146 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1147 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1148 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1149 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1150 | 13.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1151 | 13.2 | both |  | `testdata/run/17.2-empty-context`, `testdata/run/17.2-panic` | as native | `testdata/run/17.2-empty-context`, `testdata/run/17.2-panic` |
| VR-1152 | 13.2 | front | `testdata/errors/17.1-export.vare` |  |  |  |
| VR-1153 | 13.2 | front | `testdata/errors/17.1-export.vare` |  |  |  |
| VR-1154 | 13.2 | front | `testdata/errors/17.1-export.vare` |  |  |  |
| VR-1155 | 13.2 | front | `testdata/errors/17.1-export.vare` |  |  |  |
| VR-1156 | 13.2 | both |  | `testdata/run/17.2-callback` | as native | `testdata/run/17.2-callback` |
| VR-1157 | 13.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1158 | 14.1 | front | `testdata/errors/3.4-extern.vare` |  |  |  |
| VR-1159 | 14.1 | both |  | `testdata/run/12.1-clib`, `testdata/run/3.4-extern` | as native | `testdata/run/12.1-clib`, `testdata/run/3.4-extern` |
| VR-1160 | 14.1 | both |  | `testdata/run/12.1-clib`, `testdata/run/3.4-extern` | as native | `testdata/run/12.1-clib`, `testdata/run/3.4-extern` |
| VR-1161 | 14.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1162 | 14.1 | front | `testdata/errors/3.4-extern.vare` |  |  |  |
| VR-1163 | 14.1 | both |  | `testdata/run/12.1-clib` | as native | `testdata/run/12.1-clib` |
| VR-1164 | 14.1 | both |  | `testdata/run/20.2-layout` | as native | `testdata/run/20.2-layout` |
| VR-1165 | 14.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1166 | 14.1 | both |  | `testdata/run/12.1-clib` | as native | `testdata/run/12.1-clib` |
| VR-1167 | 14.1 | both |  | `testdata/run/17.2-callback` | as native | `testdata/run/17.2-callback` |
| VR-1168 | 14.1 | front | `testdata/errors/12.1-include.vare` |  |  |  |
| VR-1169 | 14.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1170 | 14.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1171 | 14.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1172 | 14.2 | native |  | `internal/obj.TestLinkObject` | `internal/obj.TestLinkObjectARM64` |  |
| VR-1173 | 14.2 | front | `internal/build.TestCFiles` |  |  |  |
| VR-1174 | 14.2 | front | `internal/build.TestCFiles` |  |  |  |
| VR-1175 | 14.2 | front | `internal/build.TestCFiles` |  |  |  |
| VR-1176 | 14.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1177 | 14.2 | front | `internal/build.TestCErrors` |  |  |  |
| VR-1178 | 14.2 | front | `internal/build.TestLinkFlags` |  |  |  |
| VR-1179 | 14.3 | both |  | `testdata/run/16.3-asm` | as native | `testdata/run/16.3-asm` |
| VR-1180 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1181 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1182 | 14.3 | front | `internal/asm.TestAssembleFor`, `internal/build.TestAssemblyMistakes` |  |  |  |
| VR-1183 | 14.3 | both |  | `testdata/run/16.3-asm` | as native | `testdata/run/16.3-asm` |
| VR-1184 | 14.3 | front | `internal/asm.TestSpec` |  |  |  |
| VR-1185 | 14.3 | front | `internal/build.TestAssemblyMistakes` |  |  |  |
| VR-1186 | 14.3 | front | `internal/build.TestAssemblyMistakes` |  |  |  |
| VR-1187 | 14.3 | front | `internal/build.TestAssemblyCache`, `internal/build.TestAssemblyErrors` |  |  |  |
| VR-1188 | 14.3 | front | `internal/build.TestAssemblyMistakes` |  |  |  |
| VR-1189 | 14.3 | front | `internal/build.TestAssemblyErrors` |  |  |  |
| VR-1190 | 14.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1191 | 14.3 | front | `internal/asm.TestLines` |  |  |  |
| VR-1192 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1193 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-1194 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-1195 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1196 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1197 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1198 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-1199 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1200 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-1201 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-1202 | 14.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1203 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-1204 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1205 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1206 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1207 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1208 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1209 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1210 | 14.3 | front | `internal/asm.TestAgainstGNU` |  |  |  |
| VR-1211 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1212 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-1213 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1214 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-1215 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1216 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1217 | 14.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1218 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1219 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1220 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-1221 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1222 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1223 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1224 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1225 | 14.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1226 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1227 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-1228 | 14.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1229 | 14.3 | front | `internal/asm.TestSizes` |  |  |  |
| VR-1230 | 14.3 | front | `internal/source.TestFileColumn` |  |  |  |
| VR-1231 | 14.4 | both |  | `testdata/run/17.2-registers` | as native | `testdata/run/17.2-registers` |
| VR-1232 | 14.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1233 | 14.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1234 | 14.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1235 | 14.4 | front | `testdata/errors/3.4-unsafe.vare` |  |  |  |
| VR-1236 | 14.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1237 | 14.5 | front | `testdata/errors/12.1-include.vare` |  |  |  |
| VR-1238 | 14.5 | front | `internal/build.TestGlueFile` |  |  |  |
| VR-1239 | 14.5 | front | `testdata/errors/12.1-include-fit` |  |  |  |
| VR-1240 | 14.5 | both |  | `testdata/run/12.1-include` | as native | `testdata/run/12.1-include` |
| VR-1241 | 14.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1242 | 14.5 | front | `testdata/errors/12.1-include-fit` |  |  |  |
| VR-1243 | 14.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1244 | 14.5 | front | `testdata/errors/12.1-include-fit` |  |  |  |
| VR-1245 | 14.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1246 | 14.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1247 | 14.5 | front | `testdata/errors/12.1-include-fit` |  |  |  |
| VR-1248 | 14.5 | front | `testdata/errors/12.1-include-fit` |  |  |  |
| VR-1249 | 14.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1250 | 14.5 | front | `testdata/errors/12.1-include-fit` |  |  |  |
| VR-1251 | 14.5 | front | `testdata/errors/12.1-include.vare` |  |  |  |
| VR-1252 | 14.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1253 | 15 | front | `testdata/vtest/8.1-pass.TestAdd` |  |  |  |
| VR-1254 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1255 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1256 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1257 | 15 | front | `testdata/vtest/37.3-outer.TestPush` |  |  |  |
| VR-1258 | 15 | front | `cmd/varemara.TestTestAllOuter`, `internal/lower.TestOuterTestSymbols` |  |  |  |
| VR-1259 | 15 | front | `testdata/errors/37.3-taken` |  |  |  |
| VR-1260 | 15 | front | `testdata/errors/37.3-unexported` |  |  |  |
| VR-1261 | 15 | both |  | `testdata/vtest/37.3-outer.TestPush` | as native | `testdata/vtest/37.3-outer.TestPush` |
| VR-1262 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1263 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1264 | 15 | front | `testdata/vtest/37.3-outer.TestPush` |  |  |  |
| VR-1265 | 15 | front | `testdata/vtest/37.3-outer.TestPush` |  |  |  |
| VR-1266 | 15 | front | `testdata/vtest/37.3-outer.TestPush` |  |  |  |
| VR-1267 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1268 | 15 | both |  | `testdata/vtest/37.3-outer-run.TestCount`, `testdata/vtest/37.3-outer.TestPush` | as native | `testdata/vtest/37.3-outer-run.TestCount`, `testdata/vtest/37.3-outer.TestPush` |
| VR-1269 | 15 | front | `testdata/vtest/37.3-outer-run.TestCount`, `testdata/vtest/37.3-outer.TestPush` |  |  |  |
| VR-1270 | 15 | front | `testdata/vtest/37.3-outer-run.TestCount` |  |  |  |
| VR-1271 | 15 | both |  | `testdata/vtest/37.3-outer-ledger.TestFull` | as native | `testdata/vtest/37.3-outer-ledger.TestFull` |
| VR-1272 | 15 | front | `testdata/errors/37.3-nontest` |  |  |  |
| VR-1273 | 15 | front | `testdata/errors/37.3-third-name` |  |  |  |
| VR-1274 | 15 | front | `testdata/errors/37.3-taken` |  |  |  |
| VR-1275 | 15 | front | `testdata/vtest/8.1-pass.TestAdd` |  |  |  |
| VR-1276 | 15 | front | `testdata/vtest/8.1-verbose.TestZeroCount` |  |  |  |
| VR-1277 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1278 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1279 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1280 | 15 | front | `testdata/vtest/8.1-verbose.TestZeroCount` |  |  |  |
| VR-1281 | 15 | both |  | `testdata/vtest/19.5-directory.TestCountFile` | as native | `testdata/vtest/19.5-directory.TestCountFile` |
| VR-1282 | 15 | both |  | `testdata/vtest/8.1-fail.TestPush` | as native | `testdata/vtest/8.1-fail.TestPush` |
| VR-1283 | 15 | both |  | `testdata/vtest/37.3-outer.TestPush`, `testdata/vtest/8.1-fail.TestPush` | as native | `testdata/vtest/37.3-outer.TestPush`, `testdata/vtest/8.1-fail.TestPush` |
| VR-1284 | 15 | both |  | `testdata/vtest/8.1-verbose.TestZeroCount` | as native | `testdata/vtest/8.1-verbose.TestZeroCount` |
| VR-1285 | 15 | both |  | `testdata/vtest/8.1-fail.TestPush`, `testdata/vtest/8.1-pass.TestAdd` | as native | `testdata/vtest/8.1-fail.TestPush`, `testdata/vtest/8.1-pass.TestAdd` |
| VR-1286 | 15 | both |  | `testdata/vtest/8.1-verbose.TestZeroCount` | as native | `testdata/vtest/8.1-verbose.TestZeroCount` |
| VR-1287 | 15 | both |  | `testdata/vtest/37.5-lock-changed.TestSpend`, `testdata/vtest/37.5-lock.TestSpend`, `testdata/vtest/8.1-fail.TestPush`, `testdata/vtest/8.1-pass.TestAdd` | as native | `testdata/vtest/37.5-lock-changed.TestSpend`, `testdata/vtest/37.5-lock.TestSpend`, `testdata/vtest/8.1-fail.TestPush`, `testdata/vtest/8.1-pass.TestAdd` |
| VR-1288 | 15 | both |  | `testdata/vtest/8.1-panic.TestGivenUp` | as native | `testdata/vtest/8.1-panic.TestGivenUp` |
| VR-1289 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1290 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1291 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1292 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1293 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1294 | 15 | both |  | `testdata/vtest/8.1-fatal.TestAfter` | as native | `testdata/vtest/8.1-fatal.TestAfter` |
| VR-1295 | 15 | both |  | `testdata/vtest/8.1-fatal.TestAfter` | as native | `testdata/vtest/8.1-fatal.TestAfter` |
| VR-1296 | 15 | both |  | `testdata/vtest/8.1-fatal.TestAfter` | as native | `testdata/vtest/8.1-fatal.TestAfter` |
| VR-1297 | 15 | both |  | `testdata/vtest/8.1-subtests.TestSquare` | as native | `testdata/vtest/8.1-subtests.TestSquare` |
| VR-1298 | 15 | both |  | `testdata/vtest/8.1-subtests.TestSquare` | as native | `testdata/vtest/8.1-subtests.TestSquare` |
| VR-1299 | 15 | both |  | `testdata/vtest/8.1-fail.TestPush`, `testdata/vtest/8.1-subtests.TestSquare` | as native | `testdata/vtest/8.1-fail.TestPush`, `testdata/vtest/8.1-subtests.TestSquare` |
| VR-1300 | 15 | both |  | `testdata/vtest/8.1-subtests.TestSquare` | as native | `testdata/vtest/8.1-subtests.TestSquare` |
| VR-1301 | 15 | front | `testdata/vtest/8.1-pass.TestAdd` |  |  |  |
| VR-1302 | 15 | front | `std/vare/load.TestListPackages` |  |  |  |
| VR-1303 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1304 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1305 | 15 | front | `internal/build.TestAssemblyOfTheTree`, `internal/build.TestCacheTests` |  |  |  |
| VR-1306 | 15 | front | `internal/build.TestOuterCycle` |  |  |  |
| VR-1307 | 15 | front | `internal/build.TestOuterOfTheLibrary`, `internal/lower.TestOuterTestSymbols` |  |  |  |
| VR-1308 | 15 | both |  | `testdata/vtest/8.2-clean.TestPutGet` | as native | `testdata/vtest/8.2-clean.TestPutGet` |
| VR-1309 | 15 | both |  | `testdata/vtest/55.3-reports.TestLeakSites`, `testdata/vtest/8.2-leak.TestLeakInTest` | as native | `testdata/vtest/55.3-reports.TestLeakSites`, `testdata/vtest/8.2-leak.TestLeakInTest` |
| VR-1310 | 15 | both |  | `testdata/vtest/55.3-reports.TestLeakSites`, `testdata/vtest/8.2-leak.TestLeakInTest` | as native | `testdata/vtest/55.3-reports.TestLeakSites`, `testdata/vtest/8.2-leak.TestLeakInTest` |
| VR-1311 | 15 | both |  | `testdata/vtest/8.2-leak.TestLeakInTest` | as native | `testdata/vtest/8.2-leak.TestLeakInTest` |
| VR-1312 | 15 | both |  | `testdata/vtest/8.2-leak.TestLeakInTest` | as native | `testdata/vtest/8.2-leak.TestLeakInTest` |
| VR-1313 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1314 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1315 | 15 | both |  | `testdata/vtest/8.2-leak.TestLeakInTest` | as native | `testdata/vtest/8.2-leak.TestLeakInTest` |
| VR-1316 | 15 | both |  | `testdata/vtest/8.2-leak.TestLeakInTest` | as native | `testdata/vtest/8.2-leak.TestLeakInTest` |
| VR-1317 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1318 | 15 | both |  | `testdata/vtest/8.2-clean.TestPutGet` | as native | `testdata/vtest/8.2-clean.TestPutGet` |
| VR-1319 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1320 | 15 | front | `cmd/varemara.TestMemHistoryArgs` |  |  |  |
| VR-1321 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1322 | 15 | front | `testdata/vtest/8.2-no-leak-check.TestGetPut` |  |  |  |
| VR-1323 | 15 | both |  | `testdata/vtest/8.3-tested.TestWithdraw` | as native | `testdata/vtest/8.3-tested.TestWithdraw` |
| VR-1324 | 15 | both |  | `testdata/vtest/8.3-tag-only.TestTagCompared` | as native | `testdata/vtest/8.3-tag-only.TestTagCompared` |
| VR-1325 | 15 | both |  | `testdata/vtest/8.3-untested.TestWithdraw` | as native | `testdata/vtest/8.3-untested.TestWithdraw` |
| VR-1326 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1327 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1328 | 15 | both |  | `testdata/vtest/8.3-tested.TestWithdraw` | as native | `testdata/vtest/8.3-tested.TestWithdraw` |
| VR-1329 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1330 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1331 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1332 | 15 | front | `testdata/vtest/37.5-lock.TestSpend` |  |  |  |
| VR-1333 | 15 | front | `testdata/vtest/37.5-lock-changed.TestSpend` |  |  |  |
| VR-1334 | 15 | front | `testdata/vtest/37.5-lock.TestSpend` |  |  |  |
| VR-1335 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1336 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1337 | 15 | both |  | `testdata/vtest/8.3-untested.TestWithdraw` | as native | `testdata/vtest/8.3-untested.TestWithdraw` |
| VR-1338 | 15 | both |  | `testdata/vtest/10.9-ledger.TestHasRoute` | as native | `testdata/vtest/10.9-ledger.TestHasRoute` |
| VR-1339 | 15 | both |  | `testdata/vtest/10.9-ledger.TestHasRoute`, `testdata/vtest/8.3-tag-only.TestTagCompared` | as native | `testdata/vtest/10.9-ledger.TestHasRoute`, `testdata/vtest/8.3-tag-only.TestTagCompared` |
| VR-1340 | 15 | both |  | `testdata/vtest/10.9-ledger.TestHasRoute` | as native | `testdata/vtest/10.9-ledger.TestHasRoute` |
| VR-1341 | 15 | both |  | `testdata/vtest/25.1-bench.TestIndexByte` | as native | `testdata/vtest/25.1-bench.TestIndexByte` |
| VR-1342 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1343 | 15 | front | `cmd/varemara.TestBench`, `internal/build.TestLoadBench` |  |  |  |
| VR-1344 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1345 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1346 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1347 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1348 | 15 | both |  | `testdata/vtest/25.1-bench.TestIndexByte` | as native | `testdata/vtest/25.1-bench.TestIndexByte` |
| VR-1349 | 15 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1350 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1351 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1352 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1353 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1354 | 15 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1355 | 16.1 | front | `cmd/varemara.TestBuildCommand` |  |  |  |
| VR-1356 | 16.1 | front | `cmd/varemara.TestRunCommand` |  |  |  |
| VR-1357 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1358 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1359 | 16.1 | front | `internal/frontcompat.TestCantOfPrograms` |  |  |  |
| VR-1360 | 16.1 | front | `cmd/varemara.TestCantLockCommands` |  |  |  |
| VR-1361 | 16.1 | front | `cmd/varemara.TestGrowsErrors`, `cmd/varemara.TestGrowsRoutesLimit` |  |  |  |
| VR-1362 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1363 | 16.1 | front | `cmd/varemara.TestVersionWriteFailure` |  |  |  |
| VR-1364 | 16.1 | front | `cmd/varemara.TestVersionVerbose`, `internal/e2e.TestBuildScript` |  |  |  |
| VR-1365 | 16.1 | front | open: waits for steps 27.7 to 27.11 (coverage of the compiler's code and of programs) |  |  |  |
| VR-1366 | 16.1 | front | `cmd/varemara.TestStack`, `cmd/varemara.TestStackDiagnostics`, `internal/profile.TestStackPrint` |  |  |  |
| VR-1367 | 16.1 | front | `cmd/varemara.TestManifestCheck` |  |  |  |
| VR-1368 | 16.1 | front | `internal/build.TestToolPackage` |  |  |  |
| VR-1369 | 16.1 | front | `tools/vet.TestFlagsAndExitCodes` |  |  |  |
| VR-1370 | 16.1 | front | `tools/doc.TestExitCodes` |  |  |  |
| VR-1371 | 16.1 | front | `cmd/varemara.TestProfCommand`, `tools/prof.TestGolden` |  |  |  |
| VR-1372 | 16.1 | front | `tools/mod.TestVerify` |  |  |  |
| VR-1373 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1374 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1375 | 16.1 | front | `cmd/varemara.TestDefaultBackend`, `internal/build.TestParseTarget`, `std/vare/load.TestParseTarget` |  |  |  |
| VR-1376 | 16.1 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1377 | 16.1 | front | `cmd/varemara.TestDefaultBackend`, `internal/build.TestChooseBackend` |  |  |  |
| VR-1378 | 16.1 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1379 | 16.1 | front | `internal/e2e.TestRun` |  |  |  |
| VR-1380 | 16.1 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1381 | 16.1 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1382 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1383 | 16.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1384 | 16.1 | front | `cmd/varemara.TestCacheFlags` |  |  |  |
| VR-1385 | 16.1 | front | `cmd/varemara.TestCacheFlags`, `internal/build.TestLocalCache` |  |  |  |
| VR-1386 | 16.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1387 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1388 | 16.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1389 | 16.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1390 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1391 | 16.1 | front | `cmd/varemara.TestDefaultBackend` |  |  |  |
| VR-1392 | 16.1 | front | `cmd/varemara.TestMemSites` |  |  |  |
| VR-1393 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1394 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1395 | 16.1 | front | `cmd/varemara.TestTestLock` |  |  |  |
| VR-1396 | 16.1 | front | `internal/build.TestLoadBench` |  |  |  |
| VR-1397 | 16.1 | front | `cmd/varemara.TestBenchTime` |  |  |  |
| VR-1398 | 16.1 | front | open: waits for steps 27.7 to 27.11 (coverage of the compiler's code and of programs) |  |  |  |
| VR-1399 | 16.1 | front | `internal/build.TestChecked` |  |  |  |
| VR-1400 | 16.1 | front | `cmd/varemara.TestBuildCommandErrors`, `internal/build.TestChooseBackend` |  |  |  |
| VR-1401 | 16.1 | front | `cmd/varemara.TestProfileFlag`, `internal/profile.TestProfileAsked` |  |  |  |
| VR-1402 | 16.1 | front | `cmd/varemara.TestStackDiagnostics`, `internal/profile.TestStackLimit` |  |  |  |
| VR-1403 | 16.1 | front | `cmd/varemara.TestFlowFlag`, `internal/build.TestFlow` |  |  |  |
| VR-1404 | 16.1 | front | `cmd/varemara.TestManifest` |  |  |  |
| VR-1405 | 16.1 | front | open: waits for M34 to M52 (the targets of §23, on machines that this one is not) |  |  |  |
| VR-1406 | 16.1 | front | open: waits for M34 to M52 (the targets of §23, on machines that this one is not) |  |  |  |
| VR-1407 | 16.1 | front | `cmd/varemara.TestTagsFlag` |  |  |  |
| VR-1408 | 16.1 | front | `tools/fuzz.TestParse` |  |  |  |
| VR-1409 | 16.1 | front | `cmd/varemara.TestMemProfileWithCPUProfile` |  |  |  |
| VR-1410 | 16.1 | front | `cmd/varemara.TestBuildDebugSections` |  |  |  |
| VR-1411 | 16.1 | front | `cmd/varemara.TestDestinyErrors` |  |  |  |
| VR-1412 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1413 | 16.1 | front | `internal/build.TestCacheLibraryProgram` |  |  |  |
| VR-1414 | 16.1 | front | `internal/build.TestCacheUnwritable` |  |  |  |
| VR-1415 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1416 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1417 | 16.1 | front | `cmd/varemara.TestCant` |  |  |  |
| VR-1418 | 16.1 | front | `tools/routes.TestCurrentDirectory` |  |  |  |
| VR-1419 | 16.1 | front | `cmd/varemara.TestCantDiagnostics` |  |  |  |
| VR-1420 | 16.1 | front | `cmd/varemara.TestCant` |  |  |  |
| VR-1421 | 16.1 | front | `internal/routes.TestFind`, `std/vare/routes.TestFind` |  |  |  |
| VR-1422 | 16.1 | front | `internal/types.TestErrorCalls` |  |  |  |
| VR-1423 | 16.1 | front | `cmd/varemara.TestCant` |  |  |  |
| VR-1424 | 16.1 | front | `internal/routes.TestInterfaceValue`, `std/vare/routes.TestInterfaceValue` |  |  |  |
| VR-1425 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1426 | 16.1 | front | `cmd/varemara.TestCant`, `internal/routes.TestTree` |  |  |  |
| VR-1427 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1428 | 16.1 | front | `cmd/varemara.TestCantBackend` |  |  |  |
| VR-1429 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1430 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1431 | 16.1 | front | `cmd/varemara.TestCant` |  |  |  |
| VR-1432 | 16.1 | front | `cmd/varemara.TestCant` |  |  |  |
| VR-1433 | 16.1 | front | `cmd/varemara.TestCant`, `internal/routes.TestTree` |  |  |  |
| VR-1434 | 16.1 | front | `cmd/varemara.TestCant` |  |  |  |
| VR-1435 | 16.1 | front | `internal/routes.TestTreeOfADenseGraph`, `std/vare/routes.TestTreeOfADenseGraph` |  |  |  |
| VR-1436 | 16.1 | front | `cmd/varemara.TestCant`, `internal/routes.TestTree` |  |  |  |
| VR-1437 | 16.1 | front | `cmd/varemara.TestCantRoutesLimit` |  |  |  |
| VR-1438 | 16.1 | front | `internal/routes.TestRoutesSearchEnds`, `std/vare/routes.TestRoutesSearchEnds` |  |  |  |
| VR-1439 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1440 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1441 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1442 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1443 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1444 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1445 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1446 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1447 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1448 | 16.1 | front | `internal/routes.TestPlaces`, `std/vare/routes.TestPlaces` |  |  |  |
| VR-1449 | 16.1 | front | `internal/routes.TestPlaces` |  |  |  |
| VR-1450 | 16.1 | front | `std/vare/types.TestCallsBranch` |  |  |  |
| VR-1451 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1452 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1453 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1454 | 16.1 | front | `internal/routes.TestTreeOfADenseGraph`, `std/vare/routes.TestTreeOfADenseGraph` |  |  |  |
| VR-1455 | 16.1 | front | `internal/routes.TestTreeOfADenseGraph`, `std/vare/routes.TestTreeOfADenseGraph` |  |  |  |
| VR-1456 | 16.1 | front | `cmd/varemara.TestGrows` |  |  |  |
| VR-1457 | 16.1 | front | `cmd/varemara.TestCantRoutesLimit`, `cmd/varemara.TestGrowsRoutesLimit` |  |  |  |
| VR-1458 | 16.1 | front | `cmd/varemara.TestGrowsErrors`, `internal/routes.TestGrowsRoutesLimit` |  |  |  |
| VR-1459 | 16.1 | front | `internal/routes.TestRoutesSearchEnds`, `std/vare/routes.TestRoutesSearchEnds` |  |  |  |
| VR-1460 | 16.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1461 | 16.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1462 | 16.2 | front | `testdata/errors/27.6-routes.vare` |  |  |  |
| VR-1463 | 16.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1464 | 16.2 | front | `internal/mod.TestCacheDir`, `std/vare/mod.TestCacheDir` |  |  |  |
| VR-1465 | 16.2 | front | `cmd/varemara.TestModulesChangedRequire`, `internal/build.TestCache`, `internal/build.TestCacheModules` |  |  |  |
| VR-1466 | 16.2 | front | `cmd/varemara.TestMemSites` |  |  |  |
| VR-1467 | 16.2 | front | `internal/build.TestCacheUnwritable` |  |  |  |
| VR-1468 | 16.2 | front | `internal/build.TestCleanCacheOfTools` |  |  |  |
| VR-1469 | 16.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1470 | 16.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1471 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1472 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1473 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1474 | 16.4 | native |  | `internal/native/amd64.TestFrameLimit`, `internal/native/amd64.TestListing`, `internal/native/amd64.TestNotYet`, `internal/native/amd64.TestTypedAVX` | `internal/native/arm64.TestListing` |  |
| VR-1475 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1476 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1477 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1478 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1479 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1480 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1481 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1482 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1483 | 16.4 | native |  | `internal/native.TestUnitGolden` | `internal/native.TestCompileUnit` |  |
| VR-1484 | 16.4 | native |  | `internal/native.TestImage` | `internal/build.TestCacheOfTargets` |  |
| VR-1485 | 16.4 | native |  | `internal/native/amd64.TestNotes` | `internal/native/arm64.TestNotes` |  |
| VR-1486 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1487 | 16.4 | native |  | `testdata/run/40.R-route-through-call` | as native |  |
| VR-1488 | 16.4 | native |  | `testdata/run/40.5-call-kinds`, `testdata/run/40.5-call-many` | as native |  |
| VR-1489 | 16.4 | native |  | `testdata/run/36.9-call-keeps` | as native |  |
| VR-1490 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1491 | 16.4 | native |  | `internal/native/amd64.TestPlacesLieApart`, `testdata/run/24.7-frames`, `testdata/run/29.11-odd-frame` | `testdata/run/24.7-frames`, `testdata/run/29.11-odd-frame`, open: the rule is about the code for x86-64 |  |
| VR-1492 | 16.4 | native |  | `testdata/run/40.5-call-vectors` | as native |  |
| VR-1493 | 16.4 | native |  | `internal/native/amd64.TestListing` | open: the rule is about the code for x86-64 |  |
| VR-1494 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1495 | 16.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1496 | 16.4 | native |  | `internal/native/amd64.TestListing`, `internal/native/amd64.TestMovqForm`, `internal/native/amd64.TestVecMethodsAVX` | open: the rule is about the code for x86-64 |  |
| VR-1497 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1498 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1499 | 16.4 | native |  | `internal/obj/dwarf.TestWideFrames` | open: the rule is about the code for x86-64 |  |
| VR-1500 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1501 | 16.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1502 | 16.4 | both |  | `internal/native.TestCPUGolden` | open: the rule is about the code for x86-64 | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1503 | 16.4 | native |  | `internal/native.TestCPUGolden` | `internal/native.TestCPUFeaturesARM64` |  |
| VR-1504 | 16.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1505 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1506 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1507 | 16.5 | c |  |  |  | `testdata/vtest/37.3-outer-clash.TestSum` |
| VR-1508 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1509 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1510 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1511 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1512 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1513 | 16.5 | both |  | `testdata/run/6.4-reached` | as native | `testdata/run/6.4-reached` |
| VR-1514 | 16.5 | both |  | `testdata/run/37.2-init-order` | as native | `testdata/run/37.2-init-order` |
| VR-1515 | 16.5 | both |  | `testdata/run/6.4-reached` | as native | `testdata/run/6.4-reached` |
| VR-1516 | 16.5 | both |  | `testdata/run/6.4-shared` | as native | `testdata/run/6.4-shared` |
| VR-1517 | 16.5 | both |  | `testdata/run/14.6-interface-value`, `testdata/run/38.2-anon-routes` | as native | `testdata/run/14.6-interface-value`, `testdata/run/38.2-anon-routes` |
| VR-1518 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1519 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1520 | 16.5 | front | `internal/lower.TestReached` |  |  |  |
| VR-1521 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1522 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1523 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1524 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1525 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1526 | 16.5 | both |  | `testdata/run/10.5-tables`, `testdata/run/11.3-addresses`, `testdata/run/21.7-table-address` | as native | `testdata/run/10.5-tables`, `testdata/run/11.3-addresses`, `testdata/run/21.7-table-address` |
| VR-1527 | 16.5 | both |  | `testdata/run/11.3-addresses` | as native | `testdata/run/11.3-addresses` |
| VR-1528 | 16.5 | both |  | `testdata/run/11.3-addresses`, `testdata/run/21.7-table-address` | as native | `testdata/run/11.3-addresses`, `testdata/run/21.7-table-address` |
| VR-1529 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1530 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1531 | 16.5 | both |  | `testdata/run/10.5-tables` | as native | `testdata/run/10.5-tables` |
| VR-1532 | 16.5 | both |  | `testdata/run/11.3-unicode` | as native | `testdata/run/11.3-unicode` |
| VR-1533 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1534 | 16.5 | c |  |  |  | `testdata/run/11.17-empty-result` |
| VR-1535 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1536 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1537 | 16.5 | c |  |  |  | `internal/build.TestCCFlags`, `internal/e2e.TestStrictC` |
| VR-1538 | 16.5 | c |  |  |  | `testdata/run/11.24-crc-loop` |
| VR-1539 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1540 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1541 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1542 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1543 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1544 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1545 | 16.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1546 | 16.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1547 | 16.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1548 | 16.5 | both |  | `testdata/run/29.2-one-instruction` | as native | `internal/cgen.TestStrictSqrt32`, `testdata/run/29.2-one-instruction` |
| VR-1549 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1550 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1551 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1552 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1553 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1554 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1555 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1556 | 16.5 | c |  |  |  | `testdata/run/11.17-empty-result`, `testdata/run/21.6-empty-value`, `testdata/run/21.8-empty-first` |
| VR-1557 | 16.5 | c |  |  |  | `testdata/run/3.5-address-nil`, `testdata/run/5.1-c-warnings` |
| VR-1558 | 16.5 | c |  |  |  | `testdata/run/3.5-address-nil`, `testdata/run/5.1-c-warnings` |
| VR-1559 | 16.5 | c |  |  |  | `testdata/run/24.2-operators` |
| VR-1560 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1561 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1562 | 16.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1563 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1564 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1565 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1566 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1567 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1568 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1569 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1570 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1571 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1572 | 16.5 | c |  |  |  | `internal/cgen.TestNumbersAndCalls` |
| VR-1573 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1574 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1575 | 16.5 | both |  | `internal/native.TestARM64Atomics`, `testdata/run/36.5-atomic-threads` | `testdata/run/36.5-atomic-threads` | `testdata/run/36.5-atomic-threads` |
| VR-1576 | 16.5 | c |  |  |  | `internal/cgen.TestAtomic`, `internal/cgen.TestStrictAtomic` |
| VR-1577 | 16.5 | front | `internal/lower.TestAtomicMismatch` |  |  |  |
| VR-1578 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1579 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1580 | 16.5 | c |  |  |  | `internal/cgen.TestBuiltProgram`, `internal/cgen.TestStart`, `internal/cgen.TestVectorPassed`, `internal/cgen.TestVectorText` |
| VR-1581 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1582 | 16.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1583 | 16.5 | c |  |  |  | `internal/cgen.TestStart` |
| VR-1584 | 16.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1585 | 16.6 | front | `internal/lower.TestErrorJSON` |  |  |  |
| VR-1586 | 16.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1587 | 16.6 | front | `internal/lower.TestFloatPrinter` |  |  |  |
| VR-1588 | 16.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1589 | 16.6 | both |  | `testdata/run/8.2-tracking-routes` | as native | `testdata/run/8.2-tracking-routes` |
| VR-1590 | 16.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1591 | 16.6 | front | `internal/build.TestLedgerInC` |  |  |  |
| VR-1592 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1593 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1594 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1595 | 16.6 | both |  | `testdata/run/11.11-buffer-grow`, `testdata/run/11.11-buffer-negative-read`, `testdata/run/11.11-buffer-too-large`, `testdata/run/11.11-buffer-truncate`, `testdata/run/11.11-repeat-negative`, `testdata/run/11.11-repeat-overflow`, `testdata/run/11.12-builder-copy`, `testdata/run/11.12-builder-grow`, `testdata/run/11.12-repeat-negative`, `testdata/run/11.12-repeat-overflow`, `testdata/run/11.14-buffer-after-scan`, `testdata/run/11.14-negative-read`, `testdata/run/11.14-scan-empty-tokens`, `testdata/run/11.14-split-after-scan`, `testdata/run/11.17-ticker-reset-zero`, `testdata/run/11.17-ticker-zero`, `testdata/run/11.17-zero-timer-reset`, `testdata/run/11.17-zero-timer-stop`, `testdata/run/11.20-panic`, `testdata/run/11.20-panicf`, `testdata/run/11.20-panicln`, `testdata/run/11.21-after-set`, `testdata/run/11.21-panic-parse`, `testdata/run/11.21-redefined`, `testdata/run/11.21-redefined-named`, `testdata/run/11.22-int31n`, `testdata/run/11.22-int63n`, `testdata/run/11.22-intn`, `testdata/run/11.22-nil-zipf`, `testdata/run/11.22-perm`, `testdata/run/11.22-shuffle`, `testdata/run/11.25-panic-get`, `testdata/run/11.25-panic-put`, `testdata/run/11.25-panic-unexported`, `testdata/run/11.26-base32-alphabet-length`, `testdata/run/11.26-base32-alphabet-newline`, `testdata/run/11.26-base32-alphabet-twice`, `testdata/run/11.26-base32-padding-in-alphabet`, `testdata/run/11.26-base32-padding-invalid`, `testdata/run/11.26-base64-alphabet-length`, `testdata/run/11.26-base64-alphabet-newline`, `testdata/run/11.26-base64-alphabet-twice`, `testdata/run/11.26-base64-padding-in-alphabet`, `testdata/run/11.26-base64-padding-invalid`, `testdata/run/11.5-div-overflow`, `testdata/run/11.5-div-zero`, `testdata/run/11.5-div32-overflow`, `testdata/run/11.5-div32-zero`, `testdata/run/11.5-div64-overflow`, `testdata/run/11.5-div64-zero`, `testdata/run/11.7-concat-large`, `testdata/run/11.7-delete-beyond`, `testdata/run/11.7-delete-negative`, `testdata/run/11.7-delete-order`, `testdata/run/11.7-grow-negative`, `testdata/run/11.7-insert-beyond`, `testdata/run/11.7-insert-negative`, `testdata/run/11.7-max-empty`, `testdata/run/11.7-maxfunc-empty`, `testdata/run/11.7-min-empty`, `testdata/run/11.7-minfunc-empty`, `testdata/run/11.7-repeat-negative`, `testdata/run/11.7-repeat-overflow`, `testdata/run/11.7-replace-beyond`, `testdata/run/11.7-replace-negative`, `testdata/run/11.7-replace-order`, `testdata/run/11.8-copy-nil`, `testdata/run/11.9-format-base`, `testdata/run/11.9-format-bitsize`, `testdata/run/17.2-panic`, `testdata/run/19.13-panic-base`, `testdata/run/19.13-panic-div`, `testdata/run/19.13-panic-fill`, `testdata/run/19.13-panic-jacobi`, `testdata/run/19.13-panic-prime`, `testdata/run/19.13-panic-rat`, `testdata/run/19.4-panic-must-compile`, `testdata/run/20.3-panic-as4-ipv6`, `testdata/run/20.3-panic-as4-zero`, `testdata/run/20.3-panic-must-parse`, `testdata/run/20.8-panic-unmarshal`, `testdata/run/20.9-panic-pipeline`, `testdata/run/21.1-panic-copy`, `testdata/run/21.1-panic-hash`, `testdata/run/21.1-panic-mldsa`, `testdata/run/21.1-panic-overlap`, `testdata/run/21.1-panic-register`, `testdata/run/21.1-panic-short`, `testdata/run/21.11-panic-bytes`, `testdata/run/21.11-panic-pending`, `testdata/run/21.11-panic-reallocate`, `testdata/run/21.11-panic-unwrite`, `testdata/run/21.11-panic-unwrite-pending`, `testdata/run/21.12-panic-roots`, `testdata/run/21.13-panic-zero-aes`, `testdata/run/21.13-panic-zero-chacha20`, `testdata/run/21.13-panic-zero-chacha20poly1305`, `testdata/run/21.13-panic-zero-ctr`, `testdata/run/21.13-panic-zero-gcm`, `testdata/run/21.13-panic-zero-gcm-random`, `testdata/run/21.13-panic-zero-hmac`, `testdata/run/21.13-panic-zero-xchacha20poly1305`, `testdata/run/21.2-panic-write`, `testdata/run/21.4-panic-block-overlap`, `testdata/run/21.4-panic-block-short`, `testdata/run/21.4-panic-block-size`, `testdata/run/21.4-panic-cbc-iv`, `testdata/run/21.4-panic-cbc-partial`, `testdata/run/21.4-panic-gcm-nonce`, `testdata/run/21.4-panic-gcm-open-overlap`, `testdata/run/21.4-panic-gcm-seal-overlap`, `testdata/run/21.4-panic-stream-overlap`, `testdata/run/21.4-panic-stream-short`, `testdata/run/21.5-panic-counter`, `testdata/run/21.5-panic-nonce`, `testdata/run/21.5-panic-overlap`, `testdata/run/21.5-panic-rollback`, `testdata/run/21.5-panic-seal-overlap`, `testdata/run/21.6-panic-int`, `testdata/run/21.6-panic-int-negative`, `testdata/run/21.6-panic-reader`, `testdata/run/21.8-panic-seed`, `testdata/run/23.3-panic-register`, `testdata/run/23.3-panic-value`, `testdata/run/24.2-panic-assign`, `testdata/run/24.2-panic-index`, `testdata/run/24.2-panic-load`, `testdata/run/24.2-panic-shift`, `testdata/run/24.2-panic-store`, `testdata/run/26.7-nil-json`, `testdata/run/29.5-panic-constant-string`, `testdata/run/3.4-divide`, `testdata/run/3.4-index`, `testdata/run/3.4-panic`, `testdata/run/3.5-divide-zero-constant`, `testdata/run/3.5-divide-zero-unsigned`, `testdata/run/3.5-index-array`, `testdata/run/3.5-index-increment`, `testdata/run/3.5-index-negative`, `testdata/run/3.5-index-nested`, `testdata/run/3.5-index-slice`, `testdata/run/3.5-index-store`, `testdata/run/3.5-index-uint64`, `testdata/run/3.5-index-uint8`, `testdata/run/3.5-remainder-zero`, `testdata/run/3.5-shift-negative`, `testdata/run/3.5-shift-negative-right`, `testdata/run/3.5-slice-array`, `testdata/run/3.5-slice-high`, `testdata/run/3.5-slice-low`, `testdata/run/3.5-slice-max`, `testdata/run/3.5-slice-negative`, `testdata/run/37.2-init-panic`, `testdata/run/37.2-init-panic-direct`, `testdata/run/38.2-panic-nil-embedded`, `testdata/run/38.2-panic-nil-embedded-itab`, `testdata/run/38.4-binary-embedded-panic`, `testdata/run/39.3-format-complex-bitsize`, `testdata/run/4.2-nil-call`, `testdata/run/4.3-packages`, `testdata/run/4.3-panic-assert`, `testdata/run/4.3-panic-assert-array`, `testdata/run/4.3-panic-assert-interface`, `testdata/run/4.3-panic-assert-interface-nil`, `testdata/run/4.3-panic-assert-nil`, `testdata/run/4.3-panic-compare-slice`, `testdata/run/4.3-panic-compare-struct`, `testdata/run/4.5-panic-nil-func`, `testdata/run/4.5-panic-nil-method-value`, `testdata/run/4.6-panic-index`, `testdata/run/4.6-panic-index-negative`, `testdata/run/4.6-panic-slice-high`, `testdata/run/4.6-panic-slice-low`, `testdata/run/4.6-panic-slice-start`, `testdata/run/40.3-index-range`, `testdata/run/40.3-iterator-order`, `testdata/run/40.3-unexported`, `testdata/run/40.3-wrong-kind`, `testdata/run/40.3-zero-value`, `testdata/run/40.4-append-wrong-type`, `testdata/run/40.4-convert-panic`, `testdata/run/40.4-make-slice-overflow`, `testdata/run/40.4-nil-map`, `testdata/run/40.4-pointer-to-pointer`, `testdata/run/40.4-set-unaddressable`, `testdata/run/40.4-set-unexported`, `testdata/run/40.4-set-wrong-type`, `testdata/run/40.4-slice-bounds`, `testdata/run/40.4-wrong-kind`, `testdata/run/40.4-zero-value`, `testdata/run/40.5-callslice-non-variadic`, `testdata/run/40.5-method-index`, `testdata/run/40.5-nil-func`, `testdata/run/40.5-nil-interface-method`, `testdata/run/40.5-not-a-function`, `testdata/run/40.5-too-few-arguments`, `testdata/run/40.5-too-many-arguments`, `testdata/run/40.5-unexported-field`, `testdata/run/40.5-unexported-method`, `testdata/run/40.5-wrong-type`, `testdata/run/40.5-zero-value-argument`, `testdata/run/40.R-append-unexported`, `testdata/run/40.R-appendslice-unexported`, `testdata/run/40.R-call-unexported-argument`, `testdata/run/40.R-method-func-append`, `testdata/run/40.R-method-func-call-argument`, `testdata/run/40.R-method-func-convert`, `testdata/run/40.R-method-func-interface`, `testdata/run/40.R-method-func-set`, `testdata/run/40.R-method-func-setmapindex`, `testdata/run/40.R-method-func-typeassert`, `testdata/run/40.R-method-type-new`, `testdata/run/40.R-method-type-pointer`, `testdata/run/40.R-method-value-set`, `testdata/run/40.R-method-value-set-type`, `testdata/run/40.R-packed-addr`, `testdata/run/40.R-packed-set-interface`, `testdata/run/40.R-packed-slice`, `testdata/run/40.R-packed-typeassert-interface`, `testdata/run/40.R-packed-unsafeaddr`, `testdata/run/40.R-set-unexported`, `testdata/run/40.R-unexported-interface-name`, `testdata/run/41.11-panic-go-closed`, `testdata/run/41.11-panic-go-nil`, `testdata/run/41.11-panic-no-threads`, `testdata/run/41.11-panic-task`, `testdata/run/41.4-newnycbcra-overflow`, `testdata/run/41.4-newxxx-negative-size`, `testdata/run/41.4-newxxx-overflow`, `testdata/run/41.4-newycbcr-negative-size`, `testdata/run/5.2-panic-deferred`, `testdata/run/5.2-panic-free-nil-allocator`, `testdata/run/5.2-panic-make`, `testdata/run/5.2-panic-make-capacity`, `testdata/run/5.2-panic-make-huge`, `testdata/run/5.2-panic-make-length`, `testdata/run/5.2-panic-new`, `testdata/run/5.2-panic-nil-allocator`, `testdata/run/5.2-panic-skips-defer`, `testdata/run/5.3-panic-append`, `testdata/run/5.3-panic-append-nil-allocator`, `testdata/run/5.3-panic-index`, `testdata/run/5.3-panic-index-empty`, `testdata/run/5.3-panic-length`, `testdata/run/5.3-panic-slice`, `testdata/run/5.4-panic-nil-allocator`, `testdata/run/5.4-panic-nil-map`, `testdata/run/5.4-panic-no-memory`, `testdata/run/5.4-panic-unhashable`, `testdata/run/5.4-panic-unhashable-read`, `testdata/run/5.6-panic-clone`, `testdata/run/5.6-panic-clone-nil-allocator`, `testdata/run/53.2-panic-add`, `testdata/run/53.2-panic-inc`, `testdata/run/53.2-panic-literal`, `testdata/run/53.2-panic-param`, `testdata/run/53.2-panic-receiver`, `testdata/run/53.2-range-panic`, `testdata/run/6.4-panic-assert`, `testdata/run/7.1-panic-callback`, `testdata/run/7.1-panic-deep`, `testdata/run/7.1-panic-deferred`, `testdata/run/7.1-panic-init`, `testdata/run/7.1-panic-route`, `testdata/run/7.1-panic-ways-out`, `testdata/run/7.2-panic-after-try`, `testdata/run/7.4-panic-nil-clone`, `testdata/run/7.4-panic-nil-message`, `testdata/run/7.4-panic-nil-metadata`, `testdata/run/7.4-panic-nil-route`, `testdata/run/9.1-panic-nil-place`, `testdata/run/9.1-panic-resume`, `testdata/run/9.2-panic-thread`, `testdata/run/9.3-panic-join`, `testdata/run/9.4-panic-unlock`, `testdata/run/9.4-panic-waitgroup`, `testdata/run/9.5-panic-close-twice`, `testdata/run/9.5-panic-send-closed` | as native | `testdata/run/11.11-buffer-grow`, `testdata/run/11.11-buffer-negative-read`, `testdata/run/11.11-buffer-too-large`, `testdata/run/11.11-buffer-truncate`, `testdata/run/11.11-repeat-negative`, `testdata/run/11.11-repeat-overflow`, `testdata/run/11.12-builder-copy`, `testdata/run/11.12-builder-grow`, `testdata/run/11.12-repeat-negative`, `testdata/run/11.12-repeat-overflow`, `testdata/run/11.14-buffer-after-scan`, `testdata/run/11.14-negative-read`, `testdata/run/11.14-scan-empty-tokens`, `testdata/run/11.14-split-after-scan`, `testdata/run/11.17-ticker-reset-zero`, `testdata/run/11.17-ticker-zero`, `testdata/run/11.17-zero-timer-reset`, `testdata/run/11.17-zero-timer-stop`, `testdata/run/11.20-panic`, `testdata/run/11.20-panicf`, `testdata/run/11.20-panicln`, `testdata/run/11.21-after-set`, `testdata/run/11.21-panic-parse`, `testdata/run/11.21-redefined`, `testdata/run/11.21-redefined-named`, `testdata/run/11.22-int31n`, `testdata/run/11.22-int63n`, `testdata/run/11.22-intn`, `testdata/run/11.22-nil-zipf`, `testdata/run/11.22-perm`, `testdata/run/11.22-shuffle`, `testdata/run/11.25-panic-get`, `testdata/run/11.25-panic-put`, `testdata/run/11.25-panic-unexported`, `testdata/run/11.26-base32-alphabet-length`, `testdata/run/11.26-base32-alphabet-newline`, `testdata/run/11.26-base32-alphabet-twice`, `testdata/run/11.26-base32-padding-in-alphabet`, `testdata/run/11.26-base32-padding-invalid`, `testdata/run/11.26-base64-alphabet-length`, `testdata/run/11.26-base64-alphabet-newline`, `testdata/run/11.26-base64-alphabet-twice`, `testdata/run/11.26-base64-padding-in-alphabet`, `testdata/run/11.26-base64-padding-invalid`, `testdata/run/11.5-div-overflow`, `testdata/run/11.5-div-zero`, `testdata/run/11.5-div32-overflow`, `testdata/run/11.5-div32-zero`, `testdata/run/11.5-div64-overflow`, `testdata/run/11.5-div64-zero`, `testdata/run/11.7-concat-large`, `testdata/run/11.7-delete-beyond`, `testdata/run/11.7-delete-negative`, `testdata/run/11.7-delete-order`, `testdata/run/11.7-grow-negative`, `testdata/run/11.7-insert-beyond`, `testdata/run/11.7-insert-negative`, `testdata/run/11.7-max-empty`, `testdata/run/11.7-maxfunc-empty`, `testdata/run/11.7-min-empty`, `testdata/run/11.7-minfunc-empty`, `testdata/run/11.7-repeat-negative`, `testdata/run/11.7-repeat-overflow`, `testdata/run/11.7-replace-beyond`, `testdata/run/11.7-replace-negative`, `testdata/run/11.7-replace-order`, `testdata/run/11.8-copy-nil`, `testdata/run/11.9-format-base`, `testdata/run/11.9-format-bitsize`, `testdata/run/17.2-panic`, `testdata/run/19.13-panic-base`, `testdata/run/19.13-panic-div`, `testdata/run/19.13-panic-fill`, `testdata/run/19.13-panic-jacobi`, `testdata/run/19.13-panic-prime`, `testdata/run/19.13-panic-rat`, `testdata/run/19.4-panic-must-compile`, `testdata/run/20.3-panic-as4-ipv6`, `testdata/run/20.3-panic-as4-zero`, `testdata/run/20.3-panic-must-parse`, `testdata/run/20.8-panic-unmarshal`, `testdata/run/20.9-panic-pipeline`, `testdata/run/21.1-panic-copy`, `testdata/run/21.1-panic-hash`, `testdata/run/21.1-panic-mldsa`, `testdata/run/21.1-panic-overlap`, `testdata/run/21.1-panic-register`, `testdata/run/21.1-panic-short`, `testdata/run/21.11-panic-bytes`, `testdata/run/21.11-panic-pending`, `testdata/run/21.11-panic-reallocate`, `testdata/run/21.11-panic-unwrite`, `testdata/run/21.11-panic-unwrite-pending`, `testdata/run/21.12-panic-roots`, `testdata/run/21.13-panic-zero-aes`, `testdata/run/21.13-panic-zero-chacha20`, `testdata/run/21.13-panic-zero-chacha20poly1305`, `testdata/run/21.13-panic-zero-ctr`, `testdata/run/21.13-panic-zero-gcm`, `testdata/run/21.13-panic-zero-gcm-random`, `testdata/run/21.13-panic-zero-hmac`, `testdata/run/21.13-panic-zero-xchacha20poly1305`, `testdata/run/21.2-panic-write`, `testdata/run/21.4-panic-block-overlap`, `testdata/run/21.4-panic-block-short`, `testdata/run/21.4-panic-block-size`, `testdata/run/21.4-panic-cbc-iv`, `testdata/run/21.4-panic-cbc-partial`, `testdata/run/21.4-panic-gcm-nonce`, `testdata/run/21.4-panic-gcm-open-overlap`, `testdata/run/21.4-panic-gcm-seal-overlap`, `testdata/run/21.4-panic-stream-overlap`, `testdata/run/21.4-panic-stream-short`, `testdata/run/21.5-panic-counter`, `testdata/run/21.5-panic-nonce`, `testdata/run/21.5-panic-overlap`, `testdata/run/21.5-panic-rollback`, `testdata/run/21.5-panic-seal-overlap`, `testdata/run/21.6-panic-int`, `testdata/run/21.6-panic-int-negative`, `testdata/run/21.6-panic-reader`, `testdata/run/21.8-panic-seed`, `testdata/run/23.3-panic-register`, `testdata/run/23.3-panic-value`, `testdata/run/24.2-panic-assign`, `testdata/run/24.2-panic-index`, `testdata/run/24.2-panic-load`, `testdata/run/24.2-panic-shift`, `testdata/run/24.2-panic-store`, `testdata/run/26.7-nil-json`, `testdata/run/29.5-panic-constant-string`, `testdata/run/3.4-divide`, `testdata/run/3.4-index`, `testdata/run/3.4-panic`, `testdata/run/3.5-divide-zero-constant`, `testdata/run/3.5-divide-zero-unsigned`, `testdata/run/3.5-index-array`, `testdata/run/3.5-index-increment`, `testdata/run/3.5-index-negative`, `testdata/run/3.5-index-nested`, `testdata/run/3.5-index-slice`, `testdata/run/3.5-index-store`, `testdata/run/3.5-index-uint64`, `testdata/run/3.5-index-uint8`, `testdata/run/3.5-remainder-zero`, `testdata/run/3.5-shift-negative`, `testdata/run/3.5-shift-negative-right`, `testdata/run/3.5-slice-array`, `testdata/run/3.5-slice-high`, `testdata/run/3.5-slice-low`, `testdata/run/3.5-slice-max`, `testdata/run/3.5-slice-negative`, `testdata/run/37.2-init-panic`, `testdata/run/37.2-init-panic-direct`, `testdata/run/38.2-panic-nil-embedded`, `testdata/run/38.2-panic-nil-embedded-itab`, `testdata/run/38.4-binary-embedded-panic`, `testdata/run/39.3-format-complex-bitsize`, `testdata/run/4.2-nil-call`, `testdata/run/4.3-packages`, `testdata/run/4.3-panic-assert`, `testdata/run/4.3-panic-assert-array`, `testdata/run/4.3-panic-assert-interface`, `testdata/run/4.3-panic-assert-interface-nil`, `testdata/run/4.3-panic-assert-nil`, `testdata/run/4.3-panic-compare-slice`, `testdata/run/4.3-panic-compare-struct`, `testdata/run/4.5-panic-nil-func`, `testdata/run/4.5-panic-nil-method-value`, `testdata/run/4.6-panic-index`, `testdata/run/4.6-panic-index-negative`, `testdata/run/4.6-panic-slice-high`, `testdata/run/4.6-panic-slice-low`, `testdata/run/4.6-panic-slice-start`, `testdata/run/40.3-index-range`, `testdata/run/40.3-iterator-order`, `testdata/run/40.3-unexported`, `testdata/run/40.3-wrong-kind`, `testdata/run/40.3-zero-value`, `testdata/run/40.4-append-wrong-type`, `testdata/run/40.4-convert-panic`, `testdata/run/40.4-make-slice-overflow`, `testdata/run/40.4-nil-map`, `testdata/run/40.4-pointer-to-pointer`, `testdata/run/40.4-set-unaddressable`, `testdata/run/40.4-set-unexported`, `testdata/run/40.4-set-wrong-type`, `testdata/run/40.4-slice-bounds`, `testdata/run/40.4-wrong-kind`, `testdata/run/40.4-zero-value`, `testdata/run/40.5-callslice-non-variadic`, `testdata/run/40.5-method-index`, `testdata/run/40.5-nil-func`, `testdata/run/40.5-nil-interface-method`, `testdata/run/40.5-not-a-function`, `testdata/run/40.5-too-few-arguments`, `testdata/run/40.5-too-many-arguments`, `testdata/run/40.5-unexported-field`, `testdata/run/40.5-unexported-method`, `testdata/run/40.5-wrong-type`, `testdata/run/40.5-zero-value-argument`, `testdata/run/40.R-append-unexported`, `testdata/run/40.R-appendslice-unexported`, `testdata/run/40.R-call-unexported-argument`, `testdata/run/40.R-method-func-append`, `testdata/run/40.R-method-func-call-argument`, `testdata/run/40.R-method-func-convert`, `testdata/run/40.R-method-func-interface`, `testdata/run/40.R-method-func-set`, `testdata/run/40.R-method-func-setmapindex`, `testdata/run/40.R-method-func-typeassert`, `testdata/run/40.R-method-type-new`, `testdata/run/40.R-method-type-pointer`, `testdata/run/40.R-method-value-set`, `testdata/run/40.R-method-value-set-type`, `testdata/run/40.R-packed-addr`, `testdata/run/40.R-packed-set-interface`, `testdata/run/40.R-packed-slice`, `testdata/run/40.R-packed-typeassert-interface`, `testdata/run/40.R-packed-unsafeaddr`, `testdata/run/40.R-set-unexported`, `testdata/run/40.R-unexported-interface-name`, `testdata/run/41.11-panic-go-closed`, `testdata/run/41.11-panic-go-nil`, `testdata/run/41.11-panic-no-threads`, `testdata/run/41.11-panic-task`, `testdata/run/41.4-newnycbcra-overflow`, `testdata/run/41.4-newxxx-negative-size`, `testdata/run/41.4-newxxx-overflow`, `testdata/run/41.4-newycbcr-negative-size`, `testdata/run/5.2-panic-deferred`, `testdata/run/5.2-panic-free-nil-allocator`, `testdata/run/5.2-panic-make`, `testdata/run/5.2-panic-make-capacity`, `testdata/run/5.2-panic-make-huge`, `testdata/run/5.2-panic-make-length`, `testdata/run/5.2-panic-new`, `testdata/run/5.2-panic-nil-allocator`, `testdata/run/5.2-panic-skips-defer`, `testdata/run/5.3-panic-append`, `testdata/run/5.3-panic-append-nil-allocator`, `testdata/run/5.3-panic-index`, `testdata/run/5.3-panic-index-empty`, `testdata/run/5.3-panic-length`, `testdata/run/5.3-panic-slice`, `testdata/run/5.4-panic-nil-allocator`, `testdata/run/5.4-panic-nil-map`, `testdata/run/5.4-panic-no-memory`, `testdata/run/5.4-panic-unhashable`, `testdata/run/5.4-panic-unhashable-read`, `testdata/run/5.6-panic-clone`, `testdata/run/5.6-panic-clone-nil-allocator`, `testdata/run/53.2-panic-add`, `testdata/run/53.2-panic-inc`, `testdata/run/53.2-panic-literal`, `testdata/run/53.2-panic-param`, `testdata/run/53.2-panic-receiver`, `testdata/run/53.2-range-panic`, `testdata/run/6.4-panic-assert`, `testdata/run/7.1-panic-callback`, `testdata/run/7.1-panic-deep`, `testdata/run/7.1-panic-deferred`, `testdata/run/7.1-panic-init`, `testdata/run/7.1-panic-route`, `testdata/run/7.1-panic-ways-out`, `testdata/run/7.2-panic-after-try`, `testdata/run/7.4-panic-nil-clone`, `testdata/run/7.4-panic-nil-message`, `testdata/run/7.4-panic-nil-metadata`, `testdata/run/7.4-panic-nil-route`, `testdata/run/9.1-panic-nil-place`, `testdata/run/9.1-panic-resume`, `testdata/run/9.2-panic-thread`, `testdata/run/9.3-panic-join`, `testdata/run/9.4-panic-unlock`, `testdata/run/9.4-panic-waitgroup`, `testdata/run/9.5-panic-close-twice`, `testdata/run/9.5-panic-send-closed` |
| VR-1596 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1597 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1598 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1599 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1600 | 16.6 | both |  | `testdata/run/9.2-threads` | as native | `testdata/run/9.2-threads` |
| VR-1601 | 16.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1602 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1603 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1604 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1605 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1606 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1607 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1608 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1609 | 16.6 | both |  | `testdata/run/9.2-panic-thread` | as native | `testdata/run/9.2-panic-thread` |
| VR-1610 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1611 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1612 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1613 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1614 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1615 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1616 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1617 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1618 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1619 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1620 | 16.6 | both |  | `std/os.TestLayerAtCwd` | as native | `std/os.TestLayerAtCwd` |
| VR-1621 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1622 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1623 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1624 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1625 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1626 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1627 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1628 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1629 | 16.6 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1630 | 16.6 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1631 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1632 | 16.6 | both |  | `std/os.TestGetppid` | as native | `std/os.TestGetppid` |
| VR-1633 | 16.6 | both |  | `testdata/run/19.11-exec` | as native | `testdata/run/19.11-exec` |
| VR-1634 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1635 | 16.6 | both |  | `std/os.TestExecutable` | as native | `std/os.TestExecutable` |
| VR-1636 | 16.6 | both |  | `testdata/run/19.14-leftovers` | as native | `testdata/run/19.14-leftovers` |
| VR-1637 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1638 | 16.6 | both |  | `testdata/run/20.6-sockets` | as native | `testdata/run/20.6-sockets` |
| VR-1639 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1640 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1641 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1642 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1643 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1644 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1645 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1646 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1647 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1648 | 16.6 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1649 | 16.6 | both |  | `std/runtime.TestThreadTime` | as native | `std/runtime.TestThreadTime` |
| VR-1650 | 16.6 | both |  | `testdata/run/21.6-keys` | as native | `testdata/run/21.6-keys` |
| VR-1651 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1652 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1653 | 16.6 | native |  | `internal/asm.TestRuntimeARM64`, `testdata/run/36.9-stacks` | `testdata/run/36.9-stacks` |  |
| VR-1654 | 16.6 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1655 | 16.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1656 | 16.6 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1657 | 16.6 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1658 | 16.6 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1659 | 16.6 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1660 | 16.6 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1661 | 16.7 | front | `internal/build.TestAssemblyFiles` |  |  |  |
| VR-1662 | 16.7 | front | `tools.TestEmbeddedFiles` |  |  |  |
| VR-1663 | 16.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1664 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1665 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1666 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1667 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1668 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1669 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1670 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1671 | 17.1 | both |  | `testdata/run/11.9-strconv` | as native | `testdata/run/11.9-strconv` |
| VR-1672 | 17.1 | both |  | `testdata/run/53.3-nofail-method` | as native | `testdata/run/53.3-nofail-method` |
| VR-1673 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1674 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1675 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1676 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1677 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1678 | 17.1 | both |  | `testdata/run/11.18-fmt` | as native | `testdata/run/11.18-fmt` |
| VR-1679 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1680 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1681 | 17.1 | front | `cmd/portcheck.TestPortcheck` |  |  |  |
| VR-1682 | 17.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1683 | 17.1 | front | `cmd/portcheck.TestOutcomesOfTheLibrary` |  |  |  |
| VR-1684 | 17.1 | both |  | `testdata/run/10.4-json` | as native | `testdata/run/10.4-json` |
| VR-1685 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1686 | 17.1 | both |  | `testdata/run/10.4-json`, `testdata/run/19.1-stream` | as native | `testdata/run/10.4-json`, `testdata/run/19.1-stream` |
| VR-1687 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1688 | 17.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1689 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1690 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1691 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1692 | 17.3 | both |  | `std/cancel.TestLayersTimeout`, `std/cancel.TestParentFinishesChild` | as native | `std/cancel.TestLayersTimeout`, `std/cancel.TestParentFinishesChild` |
| VR-1693 | 17.3 | both |  | `std/cancel.TestParentFinishesChild` | as native | `std/cancel.TestParentFinishesChild` |
| VR-1694 | 17.3 | both |  | `testdata/run/20.1-cancel` | as native | `testdata/run/20.1-cancel` |
| VR-1695 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1696 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1697 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1698 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1699 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1700 | 17.3 | both |  | `testdata/run/20.1-cancel` | as native | `testdata/run/20.1-cancel` |
| VR-1701 | 17.3 | both |  | `std/cancel.TestThread` | as native | `std/cancel.TestThread` |
| VR-1702 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1703 | 17.3 | both |  | `testdata/run/20.1-cancel` | as native | `testdata/run/20.1-cancel` |
| VR-1704 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1705 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1706 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1707 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1708 | 17.3 | front | `internal/build.TestCancelImport` |  |  |  |
| VR-1709 | 17.3 | front | `internal/build.TestCancelImport` |  |  |  |
| VR-1710 | 17.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1711 | 17.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1712 | 17.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1713 | 17.4 | both |  | `testdata/run/25.10-nosimd-routes` | as native | `testdata/run/25.10-nosimd-routes` |
| VR-1714 | 17.4 | both |  | `testdata/run/25.10-nosimd-routes` | as native | `testdata/run/25.10-nosimd-routes` |
| VR-1715 | 17.4 | both |  | `testdata/vtest/25.2-simdtest.TestSame` | as native | `testdata/vtest/25.2-simdtest.TestSame` |
| VR-1716 | 17.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1717 | 17.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1718 | 17.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1719 | 17.5 | both |  | `testdata/run/26.2-stdout`, `testdata/run/26.4-net` | as native | `testdata/run/26.2-stdout`, `testdata/run/26.4-net` |
| VR-1720 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1721 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1722 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1723 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1724 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1725 | 17.5 | both |  | `testdata/run/26.3-afterfunc-fate` | as native | `testdata/run/26.3-afterfunc-fate` |
| VR-1726 | 17.5 | both |  | `testdata/run/26.2-stdout` | as native | `testdata/run/26.2-stdout` |
| VR-1727 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1728 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1729 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1730 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1731 | 17.5 | both |  | `std/os.TestFailedCallsGrowNothing` | as native | `std/os.TestFailedCallsGrowNothing` |
| VR-1732 | 17.5 | both |  | `testdata/run/26.3-processes`, `testdata/run/26.4-net` | as native | `testdata/run/26.3-processes`, `testdata/run/26.4-net` |
| VR-1733 | 17.5 | both |  | `std/os.TestOpenedReadShut` | as native | `std/os.TestOpenedReadShut` |
| VR-1734 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1735 | 17.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1736 | 17.5 | both |  | `testdata/run/26.2-stdout`, `testdata/run/26.4-net` | as native | `testdata/run/26.2-stdout`, `testdata/run/26.4-net` |
| VR-1737 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1738 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1739 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1740 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1741 | 17.5 | both |  | `testdata/vtest/10.1-grow.TestNoTree` | as native | `testdata/vtest/10.1-grow.TestNoTree` |
| VR-1742 | 17.5 | both |  | `testdata/run/10.1-no-fate` | as native | `testdata/run/10.1-no-fate` |
| VR-1743 | 17.5 | both |  | `testdata/run/26.3-afterfunc-fate` | as native | `testdata/run/26.3-afterfunc-fate` |
| VR-1744 | 17.5 | both |  | `std/net/http.TestServerFreeEndsThreads` | as native | `std/net/http.TestServerFreeEndsThreads` |
| VR-1745 | 17.5 | both |  | `std/net/http.TestServeFunctions` | as native | `std/net/http.TestServeFunctions` |
| VR-1746 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1747 | 17.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1748 | 17.5 | both |  | `testdata/run/26.1-dump`, `testdata/vtest/10.7-dump.TestTick_NumbersTheLeaves` | as native | `testdata/run/26.1-dump`, `testdata/vtest/10.7-dump.TestTick_NumbersTheLeaves` |
| VR-1749 | 17.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1750 | 17.5 | front | `cmd/portcheck.TestOutcomes`, `cmd/portcheck.TestOutcomesOfTheLibrary` |  |  |  |
| VR-1751 | 17.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1752 | 17.5 | front | `cmd/portcheck.TestNeverGrow` |  |  |  |
| VR-1753 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1754 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1755 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1756 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1757 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1758 | 21 | both |  | `testdata/run/19.10-map-methods` | as native | `testdata/run/19.10-map-methods` |
| VR-1759 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1760 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1761 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1762 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1763 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1764 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1765 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1766 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1767 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1768 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1769 | 21 | both |  | `std/reflect.TestMapOrderAndKeys` | as native | `std/reflect.TestMapOrderAndKeys` |
| VR-1770 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1771 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1772 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1773 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1774 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1775 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1776 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1777 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1778 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1779 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1780 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1781 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1782 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1783 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1784 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1785 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1786 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1787 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1788 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1789 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1790 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1791 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1792 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1793 | 21 | both |  | `testdata/run/38.3-embedded-json` | as native | `testdata/run/38.3-embedded-json` |
| VR-1794 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1795 | 21 | both |  | `std/encoding/json.TestEmbeddedPointerDecoded` | as native | `std/encoding/json.TestEmbeddedPointerDecoded` |
| VR-1796 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1797 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1798 | 21 | both |  | `testdata/run/38.3-free-hidden` | as native | `testdata/run/38.3-free-hidden` |
| VR-1799 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1800 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1801 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1802 | 21 | both |  | `testdata/run/19.1-marshaler` | as native | `testdata/run/19.1-marshaler` |
| VR-1803 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1804 | 21 | both |  | `testdata/run/11.18-fmt`, `testdata/run/11.19-scan` | as native | `testdata/run/11.18-fmt`, `testdata/run/11.19-scan` |
| VR-1805 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1806 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1807 | 21 | both |  | `std/runtime.TestUnexportedMethods` | as native | `std/runtime.TestUnexportedMethods` |
| VR-1808 | 21 | both |  | `testdata/run/19.10-map-methods` | as native | `testdata/run/19.10-map-methods` |
| VR-1809 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1810 | 21 | both |  | `testdata/run/40.R-method-type-new`, `testdata/run/40.R-method-type-pointer` | as native | `testdata/run/40.R-method-type-new`, `testdata/run/40.R-method-type-pointer` |
| VR-1811 | 21 | both |  | `testdata/run/40.R-pointer-itab` | as native | `testdata/run/40.R-pointer-itab` |
| VR-1812 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1813 | 21 | both |  | `std/runtime.TestAny` | as native | `std/runtime.TestAny` |
| VR-1814 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1815 | 21 | both |  | `testdata/run/4.3-packages` | as native | `testdata/run/4.3-packages` |
| VR-1816 | 21 | both |  | `testdata/run/19.1-marshaler` | as native | `testdata/run/19.1-marshaler` |
| VR-1817 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1818 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1819 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1820 | 21 | both |  | `std/runtime.TestSliceType` | as native | `std/runtime.TestSliceType` |
| VR-1821 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1822 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1823 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1824 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1825 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1826 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1827 | 21 | both |  | `std/runtime.TestMethodTypes` | as native | `std/runtime.TestMethodTypes` |
| VR-1828 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1829 | 21 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1830 | 21 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-1831 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1832 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1833 | 21 | both |  | `testdata/run/40.R-method-type-new`, `testdata/run/40.R-method-type-pointer` | as native | `testdata/run/40.R-method-type-new`, `testdata/run/40.R-method-type-pointer` |
| VR-1834 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1835 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1836 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1837 | 21 | both |  | `testdata/run/6.4-panic-assert` | as native | `testdata/run/6.4-panic-assert` |
| VR-1838 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1839 | 21 | both |  | `testdata/run/4.3-packages` | as native | `testdata/run/4.3-packages` |
| VR-1840 | 21 | both |  | `testdata/run/40.2-reflect-kinds` | as native | `testdata/run/40.2-reflect-kinds` |
| VR-1841 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1842 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1843 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1844 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1845 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1846 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1847 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1848 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1849 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1850 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1851 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1852 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1853 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1854 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1855 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1856 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1857 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1858 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1859 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1860 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1861 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1862 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1863 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1864 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1865 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1866 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1867 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1868 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1869 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1870 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1871 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1872 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1873 | 21 | both |  | `testdata/run/38.2-promoted` | as native | `testdata/run/38.2-promoted` |
| VR-1874 | 21 | both |  | `testdata/run/38.2-panic-nil-embedded-itab` | as native | `testdata/run/38.2-panic-nil-embedded-itab` |
| VR-1875 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1876 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1877 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1878 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1879 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1880 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1881 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1882 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1883 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1884 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1885 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1886 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1887 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1888 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1889 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1890 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1891 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1892 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1893 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1894 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1895 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1896 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1897 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1898 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1899 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1900 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1901 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1902 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1903 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1904 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1905 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1906 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1907 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1908 | 21 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-1909 | 22.1 | front | `docs.TestFindClaims`, `docs.TestIsClaim` |  |  |  |
| VR-1910 | 22.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1911 | 22.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1912 | 22.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1913 | 22.1 | front | `internal/e2e.TestScriptsWithoutTheirTools` |  |  |  |
| VR-1914 | 22.1 | front | `internal/e2e.TestScriptsWithoutTheirTools` |  |  |  |
| VR-1915 | 22.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1916 | 22.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1917 | 22.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1918 | 22.1 | front | `cmd/reqtrace.TestTheList` |  |  |  |
| VR-1919 | 22.1 | front | open: waits for steps 27.7 to 27.11 (coverage of the compiler's code and of programs) |  |  |  |
| VR-1920 | 22.1 | front | `internal/cgen.TestShapes`, `internal/cgen.TestShapesAreAll`, `internal/lower.TestLoweredDocument`, `internal/native/amd64.TestShapes`, `internal/native/amd64.TestShapesAreAll` |  |  |  |
| VR-1921 | 22.1 | front | open: waits for M30 (translation validation) |  |  |  |
| VR-1922 | 22.1 | front | `internal/rewrite.TestEveryRuleHasItsProof` |  |  |  |
| VR-1923 | 22.1 | front | `internal/e2e.TestStrictC`, `internal/testutil.TestRulesFile` |  |  |  |
| VR-1924 | 22.1 | front | open: waits for step 31.9 (MC/DC of the runtime) |  |  |  |
| VR-1925 | 22.1 | front | `internal/build.TestFlowDocument` |  |  |  |
| VR-1926 | 22.1 | front | `docs.TestKnownIssues` |  |  |  |
| VR-1927 | 22.2 | front | `cmd/reqtrace.TestEveryItemHasAMark` |  |  |  |
| VR-1928 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1929 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1930 | 22.2 | front | `cmd/reqtrace.TestNoMarkOutsideTheRules` |  |  |  |
| VR-1931 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1932 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1933 | 22.2 | front | `cmd/reqtrace.TestTheList` |  |  |  |
| VR-1934 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1935 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1936 | 22.2 | front | `cmd/reqtrace.TestProgramsNameTheirRules`, `cmd/reqtrace.TestReportReadsTheTree` |  |  |  |
| VR-1937 | 22.2 | front | `cmd/reqtrace.TestProgramsNameTheirRules` |  |  |  |
| VR-1938 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1939 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1940 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1941 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1942 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1943 | 22.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-1944 | 22.3 | front | `internal/e2e.TestCoverageScript`, `internal/testutil.TestCompilerBuildArgs`, `internal/testutil.TestCoverWrapper` |  |  |  |
| VR-1945 | 22.3 | front | `internal/e2e.TestCoverageScript`, `internal/e2e.TestCoverageStdScript` |  |  |  |
| VR-1946 | 22.3 | front | `internal/e2e.TestCoverageScript`, `internal/e2e.TestCoverageStdScript` |  |  |  |
| VR-1947 | 22.3 | both |  | `testdata/run/27.8-cover`, `testdata/run/27.8-cover-threads`, `testdata/vtest/27.8-cover.TestArea` | as native | `testdata/run/27.8-cover`, `testdata/run/27.8-cover-threads`, `testdata/vtest/27.8-cover.TestArea` |
| VR-1948 | 22.3 | both |  | `testdata/run/27.9-decisions`, `testdata/vtest/27.9-decisions.TestGrade` | as native | `testdata/run/27.9-decisions`, `testdata/vtest/27.9-decisions.TestGrade` |
| VR-1949 | 22.3 | both |  | `testdata/run/27.8-cover`, `testdata/run/27.8-cover-exit`, `testdata/run/27.8-cover-panic`, `testdata/vtest/27.8-cover.TestArea` | as native | `testdata/run/27.8-cover`, `testdata/run/27.8-cover-exit`, `testdata/run/27.8-cover-panic`, `testdata/vtest/27.8-cover.TestArea` |
| VR-1950 | 22.3 | front | `cmd/varemara.TestCover`, `cmd/varemara.TestCoverDecisions`, `cmd/varemara.TestCoverErrors` |  |  |  |
| VR-1951 | 22.3 | both |  | `testdata/run/27.8-cover` | as native | `testdata/run/27.8-cover` |
| VR-1952 | 22.3 | both |  | `testdata/run/27.9-decisions` | as native | `testdata/run/27.9-decisions` |
| VR-1953 | 22.3 | both |  | `testdata/run/27.9-decisions` | as native | `testdata/run/27.9-decisions` |
| VR-1954 | 22.3 | both |  | `testdata/run/27.9-decisions` | as native | `testdata/run/27.9-decisions` |
| VR-1955 | 22.3 | both |  | `testdata/run/27.10-mcdc` | as native | `testdata/run/27.10-mcdc` |
| VR-1956 | 22.3 | both |  | `testdata/run/27.10-mcdc`, `testdata/run/27.10-mcdc-threads` | as native | `testdata/run/27.10-mcdc`, `testdata/run/27.10-mcdc-threads` |
| VR-1957 | 22.3 | both |  | `testdata/run/27.10-mcdc` | as native | `testdata/run/27.10-mcdc` |
| VR-1958 | 22.3 | front | `testdata/errors/31.3-rules` |  |  |  |
| VR-1959 | 22.3 | both |  | `testdata/run/27.8-cover` | as native | `testdata/run/27.8-cover` |
| VR-1960 | 22.3 | front | `cmd/varemara.TestCoverFormatDocumented` |  |  |  |
| VR-1961 | 22.3 | both |  | `testdata/run/27.11-cover-bytes` | as native | `testdata/run/27.11-cover-bytes` |
| VR-1962 | 22.3 | front | `cmd/varemara.TestCoverRaw`, `internal/e2e.TestKernelCover` |  |  |  |
| VR-1963 | 22.4 | front | `internal/cgen.TestShapes`, `internal/cgen.TestShapesAreAll`, `internal/cgen.TestShapesOfConstants`, `internal/native/amd64.TestShapes`, `internal/native/amd64.TestShapesAreAll`, `internal/native/amd64.TestShapesOfConstants` |  |  |  |
| VR-1964 | 22.4 | front | `check/c.TestShapes`, `check/native.TestShapes` |  |  |  |
| VR-1965 | 22.4 | front | `cmd/varemara.TestBuildCommandErrors`, `internal/build.TestCheckedOptions` |  |  |  |
| VR-1966 | 22.4 | front | `internal/lower.TestFileFails` |  |  |  |
| VR-1967 | 22.4 | c |  |  |  | `internal/cgen.TestShapes`, `internal/e2e.TestCheckedC` |
| VR-1968 | 22.4 | front | open: no test names it yet |  |  |  |
| VR-1969 | 22.4 | both |  | `testdata/run/29.2-one-instruction` | as native | `testdata/run/29.2-one-instruction` |
| VR-1970 | 22.4 | front | `internal/build.TestChecked`, `internal/build.TestCheckedOptions` |  |  |  |
| VR-1971 | 22.4 | front | `cmd/varemara.TestBuildCommandErrors`, `internal/build.TestCheckedOptions`, `internal/e2e.TestCheckedFile` |  |  |  |
| VR-1972 | 22.4 | front | `check.TestEveryProgram` |  |  |  |
| VR-1973 | 22.4 | front | `internal/build.TestChecked`, `internal/e2e.TestCheckedFile`, `internal/lower.TestLoweredDocument` |  |  |  |
| VR-1974 | 22.4 | front | `internal/e2e.TestCheckedFile` |  |  |  |
| VR-1975 | 22.4 | front | `cmd/varemara.TestCheckedBuild`, `internal/build.TestValidator` |  |  |  |
| VR-1976 | 22.4 | front | `internal/build.TestOrigin` |  |  |  |
| VR-1977 | 22.4 | front | `cmd/varemara.TestCheckedBuild` |  |  |  |
| VR-1978 | 22.4 | front | `cmd/varemara.TestManifestValidator`, `internal/build.TestManifestChecked` |  |  |  |
| VR-1979 | 22.5 | front | `cmd/varemara.TestCheckedBuild` |  |  |  |
| VR-1980 | 22.5 | front | `check.TestEveryC`, `check.TestEveryProgram` |  |  |  |
| VR-1981 | 22.5 | front | `check.TestImports` |  |  |  |
| VR-1982 | 22.5 | front | `check.TestWrongImport` |  |  |  |
| VR-1983 | 22.5 | front | `check.TestEveryC`, `check.TestEveryProgram`, `check/c.TestNoType`, `check/elf.TestPlaceOfSection` |  |  |  |
| VR-1984 | 22.5 | front | `check/c.TestShapes`, `check/lowered.TestDocument`, `check/lowered.TestInsideOfAValue`, `check/lowered.TestLines`, `check/lowered.TestMoreBehindEveryLine`, `check/lowered.TestSites`, `check/native.TestLayouts`, `check/native.TestShapes` |  |  |  |
| VR-1985 | 22.5 | native |  | `check.TestEveryProgram` | open: the rule is about the validator, which reads the code of the checked mode for x86-64 (SPEC §22.5) |  |
| VR-1986 | 22.5 | native |  | `check.TestEveryProgram` | open: the rule is about the validator, which reads the code of the checked mode for x86-64 (SPEC §22.5) |  |
| VR-1987 | 22.5 | native |  | `check.TestEveryProgram` | open: the rule is about the validator, which reads the code of the checked mode for x86-64 (SPEC §22.5) |  |
| VR-1988 | 22.5 | native |  | `check/x86.TestSteps`, `testdata/run/30.10-float-itself` | `testdata/run/30.10-float-itself`, open: the rule is about the validator, which reads the code of the checked mode for x86-64 (SPEC §22.5) |  |
| VR-1989 | 22.5 | native |  | `check.TestEveryProgram` | open: the rule is about the validator, which reads the code of the checked mode for x86-64 (SPEC §22.5) |  |
| VR-1990 | 22.5 | native |  | `check.TestEveryProgram` | open: the rule is about the validator, which reads the code of the checked mode for x86-64 (SPEC §22.5) |  |
| VR-1991 | 22.5 | native |  | `check.TestEveryProgram` | open: the rule is about the validator, which reads the code of the checked mode for x86-64 (SPEC §22.5) |  |
| VR-1992 | 22.5 | c |  |  |  | `check.TestEveryC`, `check/c.TestHead` |
| VR-1993 | 22.5 | c |  |  |  | `check.TestEveryC` |
| VR-1994 | 22.5 | c |  |  |  | `check.TestEveryC` |
| VR-1995 | 22.5 | front | `cmd/varemara.TestCheckedBuild`, `internal/build.TestOrigin` |  |  |  |
| VR-1996 | 22.5 | front | `check/native.TestFaults`, `check/native.TestSameWhenRun` |  |  |  |
| VR-1997 | 22.5 | front | `check.TestNumbers` |  |  |  |
| VR-1998 | 22.6 | front | `internal/asm.TestAllForms`, `internal/native/amd64.TestAllGNU`, `internal/native/amd64.TestAllLLVM`, `internal/native/amd64.TestAllReadBack` |  |  |  |
| VR-1999 | 22.6 | front | `internal/native/amd64.TestAllGolden`, `internal/native/amd64.TestFormText` |  |  |  |
| VR-2000 | 22.6 | front | `internal/rewrite.TestEveryRuleHasItsProof`, `internal/rewrite.TestEveryValue`, `internal/rewrite.TestSolver` |  |  |  |
| VR-2001 | 22.6 | front | `internal/rewrite.TestEveryRuleHasItsProof` |  |  |  |
| VR-2002 | 22.6 | front | `internal/build.TestRules`, `internal/cgen.TestShapesOfConstants`, `internal/native/amd64.TestShapesOfConstants` |  |  |  |
| VR-2003 | 22.7 | front | `cmd/varesmith.TestGolden`, `cmd/varesmith.TestPrograms`, `cmd/varesmith.TestSize` |  |  |  |
| VR-2004 | 22.7 | front | `cmd/varesmith.TestPrograms` |  |  |  |
| VR-2005 | 22.7 | front | `internal/e2e.TestSmith`, `internal/e2e.TestSmithScript` |  |  |  |
| VR-2006 | 22.7 | front | `internal/e2e.TestSmithDiffers` |  |  |  |
| VR-2007 | 22.7 | front | `internal/e2e.TestSmith` |  |  |  |
| VR-2008 | 22.7 | front | `cmd/mutants.TestRun`, `internal/e2e.TestMutantsScript` |  |  |  |
| VR-2009 | 22.7 | front | `internal/e2e.TestMutantsScript` |  |  |  |
| VR-2010 | 22.7 | front | `cmd/mutants.TestTable` |  |  |  |
| VR-2011 | 22.7 | front | `cmd/mutants.TestTable` |  |  |  |
| VR-2012 | 22.8 | front | open: waits for step 31.8 (the runtime and the library in the profile) |  |  |  |
| VR-2013 | 22.8 | front | `internal/e2e.TestSafety`, `internal/profile.TestProfileAsked`, `testdata/errors/31.1-recursion` |  |  |  |
| VR-2014 | 22.8 | both |  | `testdata/run/31.2-arena`, `testdata/run/31.2-late-arena`, `testdata/run/31.2-late-heap`, `testdata/run/31.2-late-pages`, `testdata/run/31.2-late-resize`, `testdata/run/31.2-late-thread` | as native | `testdata/run/31.2-arena`, `testdata/run/31.2-late-arena`, `testdata/run/31.2-late-heap`, `testdata/run/31.2-late-pages`, `testdata/run/31.2-late-resize`, `testdata/run/31.2-late-thread` |
| VR-2015 | 22.8 | front | `testdata/errors/31.1-recursion` |  |  |  |
| VR-2016 | 22.8 | front | `testdata/errors/31.5-bodyless` |  |  |  |
| VR-2017 | 22.8 | front | `testdata/errors/31.2-startup` |  |  |  |
| VR-2018 | 22.8 | front | `internal/profile.TestChecksRemoved` |  |  |  |
| VR-2019 | 22.8 | front | `testdata/errors/31.3-rules` |  |  |  |
| VR-2020 | 22.8 | front | `internal/build.TestLibraryInProfile`, `internal/profile.TestUnsafeOfAModule`, `testdata/errors/31.3-rules` |  |  |  |
| VR-2021 | 22.8 | front | `testdata/errors/31.3-rules` |  |  |  |
| VR-2022 | 22.8 | front | `internal/profile.TestHandlerNeeded`, `testdata/errors/31.4-no-handler` |  |  |  |
| VR-2023 | 22.8 | both |  | `testdata/run/31.3-nil`, `testdata/run/31.3-rules` | as native | `testdata/run/31.3-nil`, `testdata/run/31.3-rules` |
| VR-2024 | 22.8 | front | `testdata/errors/31.3-rules` |  |  |  |
| VR-2025 | 22.8 | front | `testdata/errors/31.2-startup-directive.vare` |  |  |  |
| VR-2026 | 22.8 | front | `testdata/errors/31.5-directive.vare` |  |  |  |
| VR-2027 | 22.8 | front | `internal/build.TestCheckLibrary`, `internal/e2e.TestProfileOfTheLibrary` |  |  |  |
| VR-2028 | 22.8 | front | `cmd/varemara.TestDevProfile`, `internal/e2e.TestProfileOfTheLibrary`, `internal/e2e.TestProfileStdScript` |  |  |  |
| VR-2029 | 22.8 | front | `internal/profile.TestLibraryPlaces` |  |  |  |
| VR-2030 | 22.8 | front | `internal/e2e.TestCoverageRuntimeScript` |  |  |  |
| VR-2031 | 22.8 | front | `internal/e2e.TestCoverageRuntimeScript`, `std.TestUncovered` |  |  |  |
| VR-2032 | 22.8 | front | `internal/e2e.TestCoverageRuntimeScript` |  |  |  |
| VR-2033 | 22.9 | front | `cmd/varemara.TestStack`, `internal/e2e.TestSafetyLimit`, `internal/profile.TestStackOfPaths` |  |  |  |
| VR-2034 | 22.9 | front | `internal/profile.TestStackOfPaths` |  |  |  |
| VR-2035 | 22.9 | native |  | `internal/e2e.TestStackUsed`, `testdata/run/31.5-stack` | `internal/build.TestFramesAreTheCodeARM64`, `internal/e2e.TestStackUsed`, `internal/native/arm64.TestFacts`, `testdata/run/31.5-stack` |  |
| VR-2036 | 22.9 | c |  |  |  | `cmd/varemara.TestStackThroughC`, `internal/build.TestFreestandingStackC`, `internal/e2e.TestStackUsed` |
| VR-2037 | 22.9 | c |  |  |  | `cmd/varemara.TestStackThroughC`, `internal/build.TestReadStackUsage` |
| VR-2038 | 22.9 | c |  |  |  | `internal/build.TestSameCode`, `internal/e2e.TestStackUsed` |
| VR-2039 | 22.9 | c |  |  |  | `internal/build.TestCFrames`, `internal/build.TestReadStackUsage` |
| VR-2040 | 22.9 | front | `cmd/varemara.TestStack`, `internal/profile.TestStackOfPaths` |  |  |  |
| VR-2041 | 22.9 | front | `internal/build.TestFreestandingStackC`, `internal/e2e.TestSafety`, `internal/e2e.TestSafetyLimit`, `internal/profile.TestStackLimit` |  |  |  |
| VR-2042 | 22.9 | front | `internal/build.TestFlow`, `internal/build.TestLibraryInProfile` |  |  |  |
| VR-2043 | 22.9 | front | `internal/build.TestFlow` |  |  |  |
| VR-2044 | 22.9 | front | `internal/build.TestFlow` |  |  |  |
| VR-2045 | 22.9 | front | `internal/build.TestFlow`, `internal/build.TestFlowOfSource` |  |  |  |
| VR-2046 | 22.9 | front | `internal/build.TestFlow`, `internal/build.TestFlowOfSource`, `internal/lower.TestLoopLimits` |  |  |  |
| VR-2047 | 22.9 | front | `internal/build.TestFlowOfSource`, `internal/lower.TestLoopLimits` |  |  |  |
| VR-2048 | 22.9 | front | `internal/build.TestFlow`, `internal/build.TestFlowOfSource` |  |  |  |
| VR-2049 | 22.9 | c |  |  |  | `internal/build.TestFlowOfSource` |
| VR-2050 | 22.10 | both |  | `internal/build.TestHandlerKinds`, `internal/e2e.TestSafetyPanic` | `internal/build.TestHandlerKinds` | `internal/build.TestHandlerKinds`, `internal/e2e.TestSafetyPanic` |
| VR-2051 | 22.10 | front | `internal/profile.TestHandlerNeeded`, `testdata/errors/31.4-no-handler`, `testdata/errors/31.4-no-handler-freestanding` |  |  |  |
| VR-2052 | 22.10 | both |  | `testdata/run/31.4-handler`, `testdata/run/31.4-long`, `testdata/run/31.4-together` | as native | `testdata/run/31.4-handler`, `testdata/run/31.4-long`, `testdata/run/31.4-together` |
| VR-2053 | 22.10 | both |  | `internal/build.TestHandlerKinds`, `testdata/run/31.9-handler` | as native | `internal/build.TestHandlerKinds`, `testdata/run/31.9-handler` |
| VR-2054 | 22.10 | both |  | `internal/build.TestHandlerKinds`, `internal/e2e.TestSafetyPanic`, `std/runtime.TestPanicText` | `internal/build.TestHandlerKinds`, `std/runtime.TestPanicText` | `internal/build.TestHandlerKinds`, `internal/e2e.TestSafetyPanic`, `std/runtime.TestPanicText` |
| VR-2055 | 22.10 | both |  | `internal/build.TestHandlerKinds`, `std/runtime.TestPanicText` | as native | `internal/build.TestHandlerKinds`, `std/runtime.TestPanicText` |
| VR-2056 | 22.10 | front | `testdata/errors/31.4-directive` |  |  |  |
| VR-2057 | 22.10 | front | `internal/profile.TestNeverReturns`, `testdata/errors/31.4-handler` |  |  |  |
| VR-2058 | 22.10 | front | `testdata/errors/31.4-handler` |  |  |  |
| VR-2059 | 22.10 | both |  | `internal/build.TestHaltedForGood`, `testdata/run/31.4-again`, `testdata/run/31.4-handler`, `testdata/run/31.4-other-thread` | `testdata/run/31.4-again`, `testdata/run/31.4-handler`, `testdata/run/31.4-other-thread` | `internal/build.TestHaltedForGood`, `testdata/run/31.4-again`, `testdata/run/31.4-handler`, `testdata/run/31.4-other-thread` |
| VR-2060 | 22.10 | both |  | `internal/build.TestHaltedForGood` | open: the rule is about a program without a system, which is built for x86-64 only | `internal/build.TestHaltedForGood` |
| VR-2061 | 22.10 | both |  | `testdata/run/31.4-again`, `testdata/run/31.4-other-thread` | as native | `testdata/run/31.4-again`, `testdata/run/31.4-other-thread` |
| VR-2062 | 22.10 | both |  | `internal/e2e.TestStackUsed`, `testdata/run/31.5-stack` | as native | `internal/e2e.TestStackUsed`, `testdata/run/31.5-stack` |
| VR-2063 | 22.10 | both |  | `testdata/run/31.4-handler` | as native | `testdata/run/31.4-handler` |
| VR-2064 | 22.10 | both |  | `testdata/run/31.4-handler` | as native | `testdata/run/31.4-handler` |
| VR-2065 | 22.10 | both |  | `testdata/run/31.4-handler` | as native | `testdata/run/31.4-handler` |
| VR-2066 | 22.10 | both |  | `internal/build.TestHandlerKinds`, `testdata/run/31.9-handler` | as native | `internal/build.TestHandlerKinds`, `testdata/run/31.9-handler` |
| VR-2067 | 22.10 | both |  | `internal/build.TestHandlerKinds`, `testdata/run/31.4-handler` | as native | `internal/build.TestHandlerKinds`, `testdata/run/31.4-handler` |
| VR-2068 | 22.10 | both |  | `internal/build.TestInterruptsStay` | open: the rule is about a program without a system, which is built for x86-64 only | `internal/build.TestInterruptsStay` |
| VR-2069 | 22.10 | front | `internal/profile.TestHandlerNeeded` |  |  |  |
| VR-2070 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-2071 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-2072 | 22.11 | c |  |  |  | open: no test names it yet |
| VR-2073 | 22.11 | front | `cmd/varemara.TestBuildCommandErrors` |  |  |  |
| VR-2074 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC`, `testdata/run/28.5-plain` |
| VR-2075 | 22.11 | c |  |  |  | `internal/cgen.TestStrictHelpers`, `internal/e2e.TestStrictC`, `testdata/run/28.3-limits`, `testdata/run/29.6-warnings` |
| VR-2076 | 22.11 | c |  |  |  | `internal/cgen.TestStrictFlow`, `internal/e2e.TestStrictC` |
| VR-2077 | 22.11 | c |  |  |  | `internal/cgen.TestStrictFlow`, `internal/e2e.TestStrictC` |
| VR-2078 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-2079 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC`, `testdata/run/28.4-types` |
| VR-2080 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC`, `testdata/run/28.3-limits`, `testdata/run/29.6-warnings` |
| VR-2081 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-2082 | 22.11 | c |  |  |  | `internal/cgen.TestBuiltProgram`, `internal/cgen.TestLinkageOfCalls`, `internal/cgen.TestStrictHelpersNeeded`, `internal/cgen.TestStrictThreads`, `internal/cgen.TestStrictUsage`, `internal/e2e.TestStrictC` |
| VR-2083 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC`, `testdata/run/28.4-types` |
| VR-2084 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-2085 | 22.11 | c |  |  |  | `internal/build.TestStrictSymbols`, `internal/e2e.TestStrictC`, `testdata/run/28.4-types` |
| VR-2086 | 22.11 | front | `internal/e2e.TestStrictC`, `internal/testutil.TestRulesFile` |  |  |  |
| VR-2087 | 22.11 | c |  |  |  | `internal/e2e.TestStrictTidy` |
| VR-2088 | 22.11 | c |  |  |  | `internal/e2e.TestStrictTidy` |
| VR-2089 | 22.11 | c |  |  |  | `internal/e2e.TestStrictTidy` |
| VR-2090 | 22.11 | c |  |  |  | `internal/e2e.TestRun` |
| VR-2091 | 22.11 | c |  |  |  | `internal/cgen.TestStrictFlow`, `internal/cgen.TestStrictSetjmp`, `internal/e2e.TestStrictC`, `testdata/run/28.2-ways-out` |
| VR-2092 | 22.11 | c |  |  |  | `internal/cgen.TestStrictFlow`, `internal/cgen.TestStrictSharedEnd`, `internal/e2e.TestStrictC`, `testdata/run/28.2-ways-out` |
| VR-2093 | 22.11 | c |  |  |  | `internal/cgen.TestStrictHelpers`, `internal/cgen.TestStrictHelpersNeeded`, `internal/e2e.TestStrictC`, `testdata/run/28.3-limits` |
| VR-2094 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC`, `testdata/run/28.4-types` |
| VR-2095 | 22.11 | front | open: a sentence about the documents: docs/claims_test.go reads them for the words of §22.1 only |  |  |  |
| VR-2096 | 22.11 | front | open: a sentence about the documents: docs/claims_test.go reads them for the words of §22.1 only |  |  |  |
| VR-2097 | 22.12 | both |  | `internal/e2e.TestReproNative` | as native | `internal/e2e.TestReproC` |
| VR-2098 | 22.12 | both |  | `internal/build.TestWrittenNames`, `internal/e2e.TestReproNative` | `internal/e2e.TestReproNative` | `internal/build.TestWrittenNames`, `internal/e2e.TestReproC` |
| VR-2099 | 22.12 | native |  | `internal/e2e.TestReproNative` | as native |  |
| VR-2100 | 22.12 | c |  |  |  | `internal/e2e.TestReproC` |
| VR-2101 | 22.12 | c |  |  |  | `internal/e2e.TestReproC` |
| VR-2102 | 22.12 | front | `internal/e2e.TestBuildScript` |  |  |  |
| VR-2103 | 22.12 | front | `cmd/varemara.TestManifest`, `cmd/varemara.TestManifestSame` |  |  |  |
| VR-2104 | 22.12 | front | `cmd/varemara.TestManifestCheck`, `cmd/varemara.TestManifestCheckTools`, `cmd/varemara.TestManifestFlow`, `cmd/varemara.TestManifestValidator` |  |  |  |
| VR-2105 | 22.13 | front | `internal/e2e.TestRelease` |  |  |  |
| VR-2106 | 22.13 | front | open: no test makes, reads or uses a key (SPEC O31): the owner sees it at the first signed release |  |  |  |
| VR-2107 | 22.13 | front | `internal/e2e.TestTwoToolchains`, `internal/e2e.TestTwoToolchainsDiffer` |  |  |  |
| VR-2108 | 22.14 | front | `internal/e2e.TestEvidenceQuick`, `internal/e2e.TestEvidenceScript`, `internal/e2e.TestEvidenceTable` |  |  |  |
| VR-2109 | 22.14 | front | `docs.TestSafetyManual` |  |  |  |
| VR-2110 | 22.14 | front | `internal/build.TestStopped`, `internal/e2e.TestAnomalies`, `internal/e2e.TestDamagedCache` |  |  |  |
| VR-2111 | 22.14 | front | `internal/build.TestWriteFile`, `internal/e2e.TestAnomalies` |  |  |  |
| VR-2112 | 24 | both |  | open: waits for step 31.4 (the panic handler) | as native | open: waits for step 31.4 (the panic handler) |
| VR-2113 | 24 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2114 | 24.2 | both |  | `internal/e2e.TestLibraries` | `internal/e2e.TestLibrariesARM64` | `internal/e2e.TestLibraries` |
| VR-2115 | 22.8 | front | `testdata/errors/31.2-startup` |  |  |  |
| VR-2116 | 24.3 | front | `internal/types.TestEmbeddedFieldNames` |  |  |  |
| VR-2117 | 24.3 | both |  | `testdata/run/38.1-embedded` | as native | `testdata/run/38.1-embedded` |
| VR-2118 | 24.3 | front | `testdata/errors/38.1-embedded.vare`, `testdata/errors/38.2-promoted.vare` |  |  |  |
| VR-2119 | 24.3 | front | `internal/types.TestEmbeddedFieldNames` |  |  |  |
| VR-2120 | 24.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2121 | 24.3 | both |  | `testdata/run/38.1-embedded` | as native | `testdata/run/38.1-embedded` |
| VR-2122 | 24.3 | both |  | `testdata/run/38.2-anon-routes`, `testdata/run/38.2-promoted-routes` | as native | `testdata/run/38.2-anon-routes`, `testdata/run/38.2-promoted-routes` |
| VR-2123 | 24.3 | both |  | `testdata/run/38.2-promoted-routes` | as native | `testdata/run/38.2-promoted-routes` |
| VR-2124 | 24.3 | both |  | `testdata/run/38.3-embedded-json` | as native | `testdata/run/38.3-embedded-json` |
| VR-2125 | 24.3 | both |  | `testdata/run/38.4-binary-embedded-panic` | as native | `testdata/run/38.4-binary-embedded-panic` |
| VR-2126 | 24.3 | both |  | `testdata/run/38.1-embedded`, `testdata/run/38.3-embedded-json` | as native | `testdata/run/38.1-embedded`, `testdata/run/38.3-embedded-json` |
| VR-2127 | 24.3 | both |  | `testdata/run/38.4-forwarding-routes` | as native | `testdata/run/38.4-forwarding-routes` |
| VR-2128 | 24.3 | front | `internal/types.TestEmbeddedFieldNames` |  |  |  |
| VR-2129 | 24.3 | both |  | `testdata/run/38.4-forwarding-routes` | as native | `testdata/run/38.4-forwarding-routes` |
| VR-2130 | 24.4 | front | `internal/build.TestBelongs`, `std/vare/load.TestBelongs` |  |  |  |
| VR-2131 | 24.4 | front | `internal/build.TestBuildGrammar`, `internal/frontcompat.TestBuildLines` |  |  |  |
| VR-2132 | 24.4 | front | `cmd/varemara.TestTagsFlag`, `internal/build.TestKnownWords`, `internal/build.TestLinesAndNames`, `internal/frontcompat.TestBuildLines`, `std/vare/load.TestKnownWords` |  |  |  |
| VR-2133 | 24.4 | front | `cmd/varemara.TestTagsFlag`, `internal/build.TestKnownWords`, `internal/build.TestParseTags`, `internal/frontcompat.TestBuildLines`, `std/vare/load.TestKnownWords`, `std/vare/load.TestParseTags` |  |  |  |
| VR-2134 | 24.4 | front | `internal/build.TestLinesAndNames`, `internal/frontcompat.TestBuildLines`, `std/vare/load.TestLines` |  |  |  |
| VR-2135 | 24.4 | front | open: waits for step 34.2 (tags of a build): the manifest and the cache have every flag of today |  |  |  |
| VR-2136 | 24.5 | both |  | `testdata/run/39.1-complex-constants` | as native | `testdata/run/39.1-complex-constants` |
| VR-2137 | 24.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2138 | 24.5 | front | `testdata/errors/39.1-complex-builtins.vare`, `testdata/errors/39.1-complex-operators.vare` |  |  |  |
| VR-2139 | 24.5 | both |  | `testdata/run/39.2-complex-arith` | as native | `testdata/run/39.2-complex-arith` |
| VR-2140 | 24.5 | front | `testdata/errors/39.1-complex-order.vare` |  |  |  |
| VR-2141 | 24.5 | both |  | `testdata/run/39.2-complex-arith` | as native | `testdata/run/39.2-complex-arith` |
| VR-2142 | 24.5 | both |  | `testdata/run/39.2-complex-arith`, `testdata/run/39.3-cmplx-bits` | as native | `testdata/run/39.2-complex-arith`, `testdata/run/39.3-cmplx-bits` |
| VR-2143 | 24.5 | both |  | `testdata/run/39.2-complex-arith` | as native | `testdata/run/39.2-complex-arith` |
| VR-2144 | 24.5 | both |  | `testdata/run/39.2-complex-arith` | as native | `testdata/run/39.2-complex-arith` |
| VR-2145 | 24.5 | both |  | `testdata/run/39.2-complex-arith` | as native | `testdata/run/39.2-complex-arith` |
| VR-2146 | 24.5 | both |  | `testdata/run/39.2-complex-arith` | as native | `testdata/run/39.2-complex-arith` |
| VR-2147 | 24.5 | both |  | `testdata/run/39.2-complex-arith` | as native | `testdata/run/39.2-complex-arith` |
| VR-2148 | 24.5 | both |  | `testdata/run/39.2-complex-arith` | as native | `testdata/run/39.2-complex-arith` |
| VR-2149 | 24.5 | both |  | `testdata/run/39.2-complex-blocks` | as native | `testdata/run/39.2-complex-blocks` |
| VR-2150 | 24.5 | both |  | `testdata/run/39.2-complex-chan`, `testdata/run/39.2-complex-generic`, `testdata/run/39.2-complex-values` | as native | `testdata/run/39.2-complex-chan`, `testdata/run/39.2-complex-generic`, `testdata/run/39.2-complex-values` |
| VR-2151 | 24.5 | c |  |  |  | `testdata/run/39.1-complex-constants` |
| VR-2152 | 24.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2153 | 24.5 | both |  | `testdata/run/39.2-complex-blocks`, `testdata/run/39.2-complex-generic`, `testdata/run/39.2-complex-values` | as native | `testdata/run/39.2-complex-blocks`, `testdata/run/39.2-complex-generic`, `testdata/run/39.2-complex-values` |
| VR-2154 | 24.5 | both |  | `testdata/run/39.3-complex-parse` | as native | `testdata/run/39.3-complex-parse` |
| VR-2155 | 24.5 | both |  | `testdata/run/39.3-complex-fmt` | as native | `testdata/run/39.3-complex-fmt` |
| VR-2156 | 24.5 | both |  | `testdata/run/39.3-complex-parse` | as native | `testdata/run/39.3-complex-parse` |
| VR-2157 | 24.5 | both |  | `testdata/run/39.2-complex-json` | as native | `testdata/run/39.2-complex-json` |
| VR-2158 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2159 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2160 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2161 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2162 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2163 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2164 | 24.6 | both |  | `testdata/run/40.3-index-range`, `testdata/run/40.3-wrong-kind`, `testdata/run/40.3-zero-value` | as native | `testdata/run/40.3-index-range`, `testdata/run/40.3-wrong-kind`, `testdata/run/40.3-zero-value` |
| VR-2165 | 24.6 | both |  | `testdata/run/40.4-set-unaddressable` | as native | `testdata/run/40.4-set-unaddressable` |
| VR-2166 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2167 | 24.6 | both |  | `testdata/run/40.R-packed-addr`, `testdata/run/40.R-packed-set-interface`, `testdata/run/40.R-packed-slice`, `testdata/run/40.R-packed-typeassert-interface`, `testdata/run/40.R-packed-unsafeaddr` | as native | `testdata/run/40.R-packed-addr`, `testdata/run/40.R-packed-set-interface`, `testdata/run/40.R-packed-slice`, `testdata/run/40.R-packed-typeassert-interface`, `testdata/run/40.R-packed-unsafeaddr` |
| VR-2168 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2169 | 24.6 | both |  | `testdata/run/40.2-reflect-kinds` | as native | `testdata/run/40.2-reflect-kinds` |
| VR-2170 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2171 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2172 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2173 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2174 | 24.6 | both |  | `testdata/run/40.3-iterator-order` | as native | `testdata/run/40.3-iterator-order` |
| VR-2175 | 24.6 | both |  | `testdata/run/40.3-iterator-order` | as native | `testdata/run/40.3-iterator-order` |
| VR-2176 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2177 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2178 | 24.6 | both |  | `std/reflect.TestFieldByIndexErr` | as native | `std/reflect.TestFieldByIndexErr` |
| VR-2179 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2180 | 24.6 | both |  | `testdata/run/40.4-append-wrong-type`, `testdata/run/40.4-make-slice-overflow`, `testdata/run/40.4-set-wrong-type`, `testdata/run/40.4-wrong-kind`, `testdata/run/40.4-zero-value`, `testdata/run/40.R-append-unexported`, `testdata/run/40.R-appendslice-unexported` | as native | `testdata/run/40.4-append-wrong-type`, `testdata/run/40.4-make-slice-overflow`, `testdata/run/40.4-set-wrong-type`, `testdata/run/40.4-wrong-kind`, `testdata/run/40.4-zero-value`, `testdata/run/40.R-append-unexported`, `testdata/run/40.R-appendslice-unexported` |
| VR-2181 | 24.6 | both |  | `testdata/run/40.3-unexported`, `testdata/run/40.4-set-unaddressable`, `testdata/run/40.4-set-unexported`, `testdata/run/40.5-unexported-field`, `testdata/run/40.R-call-unexported-argument`, `testdata/run/40.R-set-unexported` | as native | `testdata/run/40.3-unexported`, `testdata/run/40.4-set-unaddressable`, `testdata/run/40.4-set-unexported`, `testdata/run/40.5-unexported-field`, `testdata/run/40.R-call-unexported-argument`, `testdata/run/40.R-set-unexported` |
| VR-2182 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2183 | 24.6 | both |  | `std/reflect.TestSetMapIndexAllocator` | as native | `std/reflect.TestSetMapIndexAllocator` |
| VR-2184 | 24.6 | both |  | `testdata/run/40.4-nil-map` | as native | `testdata/run/40.4-nil-map` |
| VR-2185 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2186 | 24.6 | both |  | `std/reflect.TestMapIterNext`, `std/reflect.TestMapIterNilMap` | as native | `std/reflect.TestMapIterNext`, `std/reflect.TestMapIterNilMap` |
| VR-2187 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2188 | 24.6 | both |  | `testdata/run/40.4-convert-panic` | as native | `testdata/run/40.4-convert-panic` |
| VR-2189 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2190 | 24.6 | both |  | `testdata/run/40.4-make-slice-overflow` | as native | `testdata/run/40.4-make-slice-overflow` |
| VR-2191 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2192 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2193 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2194 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2195 | 24.6 | both |  | `testdata/run/40.4-pointer-to-pointer` | as native | `testdata/run/40.4-pointer-to-pointer` |
| VR-2196 | 24.6 | both |  | `testdata/run/40.4-slice-bounds` | as native | `testdata/run/40.4-slice-bounds` |
| VR-2197 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2198 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2199 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2200 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2201 | 24.6 | both |  | `testdata/run/40.5-call-methods`, `testdata/run/40.5-unexported-method` | as native | `testdata/run/40.5-call-methods`, `testdata/run/40.5-unexported-method` |
| VR-2202 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2203 | 24.6 | both |  | `testdata/run/40.4-pointer-to-pointer` | as native | `testdata/run/40.4-pointer-to-pointer` |
| VR-2204 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2205 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2206 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2207 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2208 | 24.6 | both |  | `testdata/run/40.5-call-closure`, `testdata/run/40.5-call-kinds`, `testdata/run/40.5-call-methods`, `testdata/run/40.5-call-reentrant`, `testdata/run/40.5-call-threads`, `testdata/run/40.5-call-vectors`, `testdata/run/40.5-callslice-non-variadic` | as native | `testdata/run/40.5-call-closure`, `testdata/run/40.5-call-kinds`, `testdata/run/40.5-call-methods`, `testdata/run/40.5-call-reentrant`, `testdata/run/40.5-call-threads`, `testdata/run/40.5-call-vectors`, `testdata/run/40.5-callslice-non-variadic` |
| VR-2209 | 24.6 | both |  | `testdata/run/40.5-call-threads`, `testdata/run/40.R-call-copies` | as native | `testdata/run/40.5-call-threads`, `testdata/run/40.R-call-copies` |
| VR-2210 | 24.6 | both |  | `std/reflect.TestCallManyScratchPieces` | as native | `std/reflect.TestCallManyScratchPieces` |
| VR-2211 | 24.6 | both |  | `testdata/run/40.R-call-free-results` | as native | `testdata/run/40.R-call-free-results` |
| VR-2212 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2213 | 24.6 | both |  | `testdata/run/40.R-call-free-results` | as native | `testdata/run/40.R-call-free-results` |
| VR-2214 | 24.6 | both |  | `std/reflect.TestCallFailureLeaksNothing` | as native | `std/reflect.TestCallFailureLeaksNothing` |
| VR-2215 | 24.6 | both |  | `testdata/run/40.5-call-cant` | as native | `testdata/run/40.5-call-cant` |
| VR-2216 | 24.6 | both |  | `testdata/run/40.5-call-cant`, `testdata/run/40.5-call-closure`, `testdata/run/40.5-call-reentrant` | as native | `testdata/run/40.5-call-cant`, `testdata/run/40.5-call-closure`, `testdata/run/40.5-call-reentrant` |
| VR-2217 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2218 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2219 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2220 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2221 | 24.6 | both |  | `testdata/run/40.5-call-many` | as native | `testdata/run/40.5-call-many` |
| VR-2222 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2223 | 24.6 | both |  | `testdata/run/40.6-quick-generator` | as native | `testdata/run/40.6-quick-generator` |
| VR-2224 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2225 | 24.6 | front | `testdata/errors/31.3-rules` |  |  |  |
| VR-2226 | 24.6 | both |  | `testdata/run/40.6-quick-check` | as native | `testdata/run/40.6-quick-check` |
| VR-2227 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2228 | 24.6 | both |  | `testdata/run/40.6-quick-check` | as native | `testdata/run/40.6-quick-check` |
| VR-2229 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2230 | 24.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2231 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2232 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2233 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2234 | 25 | front | `tools/internal/record.TestStartWithoutTheVariable` |  |  |  |
| VR-2235 | 25 | front | `cmd/varemara.TestProfCommand`, `internal/build.TestToolPackage` |  |  |  |
| VR-2236 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2237 | 25 | front | `tools.TestEmbeddedFiles` |  |  |  |
| VR-2238 | 25 | front | `internal/build.TestToolBuild` |  |  |  |
| VR-2239 | 25 | front | `internal/build.TestToolBuild` |  |  |  |
| VR-2240 | 25 | front | `cmd/varemara.TestCmdTool` |  |  |  |
| VR-2241 | 25 | front | `cmd/varemara.TestDevToolErrors` |  |  |  |
| VR-2242 | 25 | front | `internal/build.TestToolSource` |  |  |  |
| VR-2243 | 25 | front | `internal/build.TestToolSource` |  |  |  |
| VR-2244 | 25 | front | `tools/routes.TestCurrentDirectory` |  |  |  |
| VR-2245 | 25 | front | `cmd/varemara.TestTestEnv`, `internal/build.TestToolEnv` |  |  |  |
| VR-2246 | 25 | front | `cmd/varemara.TestTestEnv` |  |  |  |
| VR-2247 | 25 | front | `cmd/varemara.TestDevTool`, `internal/frontcompat.TestDevToolDump` |  |  |  |
| VR-2248 | 25 | front | `internal/build.TestCleanCacheOfTools` |  |  |  |
| VR-2249 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2250 | 25 | front | `tools/fmt.TestNestedTooDeeply` |  |  |  |
| VR-2251 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2252 | 25 | front | `internal/frontcompat.TestAST`, `internal/frontcompat.TestDumpProgramTests` |  |  |  |
| VR-2253 | 25 | front | `internal/frontcompat.TestPrinter`, `std/vare/printer.TestFiles` |  |  |  |
| VR-2254 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2255 | 25 | front | `std/vare/printer.TestSortImports` |  |  |  |
| VR-2256 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2257 | 25 | front | `std/vare/printer.TestEveryCommentIsWritten` |  |  |  |
| VR-2258 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2259 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2260 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2261 | 25 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2262 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2263 | 25.1 | front | `std/vare/printer.TestFormat` |  |  |  |
| VR-2264 | 25.1 | front | `tools/fmt.TestWritesTheFile` |  |  |  |
| VR-2265 | 25.1 | front | `tools/fmt.TestFlagsAndExitCodes` |  |  |  |
| VR-2266 | 25.1 | front | `tools/fmt.TestFlagsAndExitCodes` |  |  |  |
| VR-2267 | 25.1 | front | `tools/vet.TestPatterns` |  |  |  |
| VR-2268 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2269 | 25.1 | front | `std/vare/load.TestListPackages` |  |  |  |
| VR-2270 | 25.1 | front | `tools/fmt.TestDiff` |  |  |  |
| VR-2271 | 25.1 | front | `tools/fmt.TestFlagsAndExitCodes` |  |  |  |
| VR-2272 | 25.1 | front | `tools/fmt.TestCannotWrite`, `tools/fmt.TestFlagsAndExitCodes` |  |  |  |
| VR-2273 | 25.1 | front | `tools/fmt.TestFlagsAndExitCodes` |  |  |  |
| VR-2274 | 25.1 | front | `tools/fmt.TestRecording` |  |  |  |
| VR-2275 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2276 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2277 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2278 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2279 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2280 | 25.1 | front | `std/vare/printer.TestSortImports` |  |  |  |
| VR-2281 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2282 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2283 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2284 | 25.1 | front | `internal/e2e.TestNoBareCant` |  |  |  |
| VR-2285 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2286 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2287 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2288 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2289 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2290 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2291 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2292 | 25.1 | front | `internal/parser.TestPrecedence` |  |  |  |
| VR-2293 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2294 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2295 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2296 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2297 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2298 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2299 | 25.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2300 | 25.1 | front | `tools/fmt.TestFlagsAndExitCodes`, `tools/fmt.TestSyntaxErrorIsNotChanged` |  |  |  |
| VR-2301 | 25.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2302 | 25.2 | front | `tools/vet.TestRecordingMissingOwnership`, `tools/vet/checks.TestMissingOwnershipOptional` |  |  |  |
| VR-2303 | 25.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2304 | 25.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2305 | 25.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2306 | 25.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2307 | 25.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2308 | 25.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2309 | 25.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2310 | 25.3 | front | `tools/doc.TestPagesOfLikeNames` |  |  |  |
| VR-2311 | 25.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2312 | 25.4 | front | open: waits for steps 27.7 to 27.11 (coverage of the compiler's code and of programs) |  |  |  |
| VR-2313 | 25.4 | front | `internal/e2e.TestFuzzFindsThePanic`, `internal/e2e.TestFuzzKinds` |  |  |  |
| VR-2314 | 25.4 | front | `cmd/varemara.TestParseFuzzList` |  |  |  |
| VR-2315 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2316 | 25.4 | front | `cmd/varemara.TestParseFuzzList` |  |  |  |
| VR-2317 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2318 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2319 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2320 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2321 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2322 | 25.4 | front | `tools/fuzz.TestParse` |  |  |  |
| VR-2323 | 25.4 | front | `tools/fuzz.TestLongInput` |  |  |  |
| VR-2324 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2325 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2326 | 25.4 | front | `tools/fuzz.TestHang` |  |  |  |
| VR-2327 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2328 | 25.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2329 | 25.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2330 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2331 | 25.4 | front | `tools/fuzz.TestParse` |  |  |  |
| VR-2332 | 25.4 | front | `tools/fuzz.TestHang` |  |  |  |
| VR-2333 | 25.4 | front | `cmd/varemara.TestRunProgramGroup`, `internal/e2e.TestFuzzSignal` |  |  |  |
| VR-2334 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2335 | 25.4 | front | `internal/e2e.TestFuzzFindsThePanic`, `tools/fuzz.TestHang` |  |  |  |
| VR-2336 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2337 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2338 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2339 | 25.4 | front | `tools/fuzz.TestProgress` |  |  |  |
| VR-2340 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2341 | 25.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2342 | 25.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2343 | 25.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2344 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2345 | 25.5 | front | `cmd/varemara.TestDebugFlags` |  |  |  |
| VR-2346 | 25.5 | front | `internal/e2e.TestCheckedFile` |  |  |  |
| VR-2347 | 25.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2348 | 25.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2349 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2350 | 25.5 | native |  | `internal/native.TestDebugGolden` | as native |  |
| VR-2351 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2352 | 25.5 | native |  | `internal/native.TestDebugGolden` | as native |  |
| VR-2353 | 25.5 | native |  | `internal/native.TestDebugColdLines`, `internal/native.TestDebugGolden` | as native |  |
| VR-2354 | 25.5 | native |  | `internal/native.TestDebugGolden`, `internal/native.TestDebugVars` | `internal/e2e.TestDebugGDBARM64`, `internal/native.TestDebugGolden`, `internal/native.TestDebugVars` |  |
| VR-2355 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2356 | 25.5 | native |  | `internal/native.TestDebugVars` | as native |  |
| VR-2357 | 25.5 | native |  | `internal/obj/dwarf.TestBlocks` | `internal/e2e.TestDebugGDBARM64` |  |
| VR-2358 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2359 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2360 | 25.5 | native |  | `internal/obj/dwarf.TestTypes` | `internal/e2e.TestDebugGDBARM64` |  |
| VR-2361 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2362 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2363 | 25.5 | front | `internal/e2e.TestDebugGDB` |  |  |  |
| VR-2364 | 25.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2365 | 25.5 | native |  | `internal/native.TestDebugColdLines` | as native |  |
| VR-2366 | 25.5 | native |  | `internal/native/amd64.TestNotes`, `internal/obj/dwarf.TestFrames` | open: the rule is about the code for x86-64 |  |
| VR-2367 | 25.5 | native |  | `internal/obj/dwarf.TestWideFrames` | open: the rule is about the code for x86-64 |  |
| VR-2368 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2369 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2370 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2371 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2372 | 25.5 | c |  |  |  | `internal/build.TestWrittenNames` |
| VR-2373 | 25.5 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2374 | 25.5 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2375 | 25.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2376 | 25.5 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2377 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2378 | 25.6 | front | `cmd/varemara.TestMemProfileLeaks` |  |  |  |
| VR-2379 | 25.6 | both |  | `testdata/run/43.5-thread-heap` | as native | `testdata/run/43.5-thread-heap` |
| VR-2380 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2381 | 25.6 | both |  | `testdata/run/43.4-thread-profile`, `testdata/vtest/43.4-cpuprofile.TestBurn` | `testdata/vtest/43.4-cpuprofile.TestBurn` | `testdata/run/43.4-thread-profile`, `testdata/vtest/43.4-cpuprofile.TestBurn` |
| VR-2382 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2383 | 25.6 | both |  | `std/runtime.TestProfileWalkStates` | `internal/build.TestProfileARM64`, `std/runtime.TestProfileWalkStates` | `std/runtime.TestProfileWalkStates` |
| VR-2384 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2385 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2386 | 25.6 | both |  | `std/runtime/pprof.TestLostSamples` | as native | `std/runtime/pprof.TestLostSamples` |
| VR-2387 | 25.6 | both |  | `testdata/run/43.4-thread-profile` | `internal/build.TestProfileARM64` | `testdata/run/43.4-thread-profile` |
| VR-2388 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2389 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2390 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2391 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2392 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2393 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2394 | 25.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2395 | 25.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2396 | 25.6 | front | `cmd/varemara.TestCPUProfileErrors` |  |  |  |
| VR-2397 | 25.6 | both |  | `testdata/vtest/43.5-memprofile.TestHeader` | as native | `testdata/vtest/43.5-memprofile.TestHeader` |
| VR-2398 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2399 | 25.6 | both |  | `testdata/run/43.4-thread-profile`, `testdata/run/43.5-thread-heap`, `testdata/vtest/43.4-cpuprofile.TestBurn` | `testdata/run/43.5-thread-heap`, `testdata/vtest/43.4-cpuprofile.TestBurn` | `testdata/run/43.4-thread-profile`, `testdata/run/43.5-thread-heap`, `testdata/vtest/43.4-cpuprofile.TestBurn` |
| VR-2400 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2401 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2402 | 25.6 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2403 | 25.6 | front | `cmd/varemara.TestMemProfileLeaks` |  |  |  |
| VR-2404 | 25.6 | front | `internal/build.TestTestMainMemProfile` |  |  |  |
| VR-2405 | 25.6 | front | `cmd/varemara.TestMemProfileClean` |  |  |  |
| VR-2406 | 25.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2407 | 25.6 | front | `cmd/varemara.TestMemProfileErrors` |  |  |  |
| VR-2408 | 25.6 | front | `internal/build.TestTestMainMemProfile` |  |  |  |
| VR-2409 | 25.6 | front | `cmd/varemara.TestMemProfileErrors` |  |  |  |
| VR-2410 | 25.6 | front | `tools/prof.TestRows`, `tools/prof.TestUsage` |  |  |  |
| VR-2411 | 25.6 | front | `tools/prof.TestRawAndEmpty` |  |  |  |
| VR-2412 | 25.6 | front | `tools/prof.TestRows` |  |  |  |
| VR-2413 | 25.6 | front | `tools/prof.TestRows` |  |  |  |
| VR-2414 | 25.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2415 | 25.6 | front | `tools/prof.TestHeapGolden` |  |  |  |
| VR-2416 | 25.6 | front | `cmd/varemara.TestCPUProfileFirstRow` |  |  |  |
| VR-2417 | 25.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2418 | 25.7 | front | `tools/mod.TestTagNotThere` |  |  |  |
| VR-2419 | 25.7 | front | `internal/mod.TestMajorPaths` |  |  |  |
| VR-2420 | 25.7 | front | `cmd/varemara.TestModulesBuildAndRun` |  |  |  |
| VR-2421 | 25.7 | front | `internal/mod.TestBuildList` |  |  |  |
| VR-2422 | 25.7 | front | `internal/mod.TestSumErrors`, `std/vare/mod.TestSumErrors` |  |  |  |
| VR-2423 | 25.7 | front | `cmd/varemara.TestModulesChangedFile`, `internal/build.TestDepsHashMismatch`, `tools/mod.TestWrongHash` |  |  |  |
| VR-2424 | 25.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2425 | 25.7 | front | `tools/mod.TestVendor` |  |  |  |
| VR-2426 | 25.7 | front | `cmd/varemara.TestManifest`, `internal/profile.TestUnsafeOfAModule` |  |  |  |
| VR-2427 | 25.7 | front | `internal/build.TestDepsLoad` |  |  |  |
| VR-2428 | 25.7 | front | `tools/mod.TestGetNotInBuild` |  |  |  |
| VR-2429 | 25.7 | front | `internal/mod.TestCacheDir` |  |  |  |
| VR-2430 | 25.7 | front | `internal/build.TestDepsNone` |  |  |  |
| VR-2431 | 25.7 | front | `std/vare/mod.TestHashDir` |  |  |  |
| VR-2432 | 25.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2433 | 25.7 | front | `internal/mod.TestSumErrors`, `std/vare/mod.TestSumErrors` |  |  |  |
| VR-2434 | 25.7 | front | `internal/build.TestDepsReplace` |  |  |  |
| VR-2435 | 25.7 | front | `cmd/varemara.TestModulesMissingAndNotInSum` |  |  |  |
| VR-2436 | 25.7 | front | `internal/build.TestDepsReplace` |  |  |  |
| VR-2437 | 25.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2438 | 25.7 | front | `internal/build.TestModuleList` |  |  |  |
| VR-2439 | 25.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2440 | 25.7 | front | `std/vare/load.TestLoadModulesFails` |  |  |  |
| VR-2441 | 25.7 | front | `tools/mod.TestUsage` |  |  |  |
| VR-2442 | 25.7 | front | `tools/mod.TestDownload` |  |  |  |
| VR-2443 | 25.7 | front | `tools/mod.TestTagNotThere` |  |  |  |
| VR-2444 | 25.7 | front | `tools/mod.TestTagNotThere` |  |  |  |
| VR-2445 | 25.7 | front | `tools/mod.TestWrongHash` |  |  |  |
| VR-2446 | 25.7 | front | `tools/mod.TestDownload`, `tools/mod.TestKnownHash` |  |  |  |
| VR-2447 | 25.7 | front | `internal/build.TestDepsReplace` |  |  |  |
| VR-2448 | 25.7 | front | `tools/mod.TestChildEnv` |  |  |  |
| VR-2449 | 25.7 | front | `tools/mod.TestRepository` |  |  |  |
| VR-2450 | 25.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2451 | 25.7 | front | `tools/mod.TestGet` |  |  |  |
| VR-2452 | 25.7 | front | `tools/mod.TestGet` |  |  |  |
| VR-2453 | 25.7 | front | `tools/mod.TestDownloadErrors` |  |  |  |
| VR-2454 | 25.7 | front | `tools/mod.TestTidy` |  |  |  |
| VR-2455 | 25.7 | front | `tools/mod.TestVerify` |  |  |  |
| VR-2456 | 25.7 | front | `tools/mod.TestVerify` |  |  |  |
| VR-2457 | 25.7 | front | `tools/mod.TestVendor` |  |  |  |
| VR-2458 | 25.7 | front | `internal/build.TestDepsVendor` |  |  |  |
| VR-2459 | 25.7 | front | `internal/build.TestDepsVendor` |  |  |  |
| VR-2460 | 25.7 | front | `internal/mod.TestMajorPaths` |  |  |  |
| VR-2461 | 25.7 | front | `std/vare/load.TestLoadModules` |  |  |  |
| VR-2462 | 25.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2463 | 25.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2464 | 25.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2465 | 25.8 | front | `tools/lsp.TestReadMessage`, `tools/lsp.TestSessions` |  |  |  |
| VR-2466 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-2467 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-2468 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-2469 | 25.8 | front | `editors.TestGrammar`, `editors.TestReadme`, `editors.TestVimHasTheWords` |  |  |  |
| VR-2470 | 25.9 | front | `tools/play.TestFormatAndVet` |  |  |  |
| VR-2471 | 25.9 | front | `tools/play.TestCommand`, `tools/play.TestRun` |  |  |  |
| VR-2472 | 25.9 | front | open: waits for M46 (WebAssembly) |  |  |  |
| VR-2473 | 25.10 | front | `tools/routes.TestDocumentedExample` |  |  |  |
| VR-2474 | 25.10 | front | `internal/lower.TestCoverGolden` |  |  |  |
| VR-2475 | 25.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2476 | 25.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2477 | 25.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2478 | 26.10 | front | `cmd/varemara.TestCantLockBackend`, `cmd/varemara.TestCantLockDiagnostics` |  |  |  |
| VR-2479 | 26.10 | front | `cmd/varemara.TestCantLockDiagnostics` |  |  |  |
| VR-2480 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2481 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2482 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2483 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2484 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2485 | 26.10 | front | `cmd/varemara.TestCantLockSet` |  |  |  |
| VR-2486 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2487 | 26.10 | front | `cmd/varemara.TestCantLockCommands` |  |  |  |
| VR-2488 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2489 | 26.10 | front | `cmd/varemara.TestCantLockTrees` |  |  |  |
| VR-2490 | 26.10 | front | `cmd/varemara.TestCantLockBackend` |  |  |  |
| VR-2491 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2492 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2493 | 26.10 | front | `internal/routes.TestTreeOfADenseGraph`, `std/vare/routes.TestTreeOfADenseGraph` |  |  |  |
| VR-2494 | 26.10 | front | `cmd/varemara.TestCantLockDense` |  |  |  |
| VR-2495 | 26.10 | front | `cmd/varemara.TestCantDiagnostics`, `cmd/varemara.TestGrowsDiagnostics` |  |  |  |
| VR-2496 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2497 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2498 | 26.10 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2499 | 26.10 | front | `cmd/varemara.TestCantLockErrors` |  |  |  |
| VR-2500 | 27.1 | front | `cmd/varemara.TestMemHistoryCommand` |  |  |  |
| VR-2501 | 27.1 | front | `cmd/varemara.TestMemHistoryArgs` |  |  |  |
| VR-2502 | 27.1 | front | `cmd/varemara.TestMemHistoryArgs` |  |  |  |
| VR-2503 | 27.1 | front | `cmd/varemara.TestMemHistoryErrors` |  |  |  |
| VR-2504 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2505 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2506 | 27.1 | front | `cmd/varemara.TestMemHistoryCommand` |  |  |  |
| VR-2507 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2508 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2509 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2510 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2511 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2512 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2513 | 27.1 | both |  | `testdata/vtest/54.3-history.TestDoubleFree` | as native | `testdata/vtest/54.3-history.TestDoubleFree` |
| VR-2514 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2515 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2516 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2517 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2518 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2519 | 27.1 | both |  | `std/mem.TestFreeAll`, `testdata/vtest/54.3-history.TestFreeAfterFreeAll` | as native | `std/mem.TestFreeAll`, `testdata/vtest/54.3-history.TestFreeAfterFreeAll` |
| VR-2520 | 27.1 | both |  | `testdata/run/54.2-history` | as native | `testdata/run/54.2-history` |
| VR-2521 | 27.1 | both |  | `std/mem.TestHistoryInterior`, `testdata/vtest/54.3-history.TestInterior` | as native | `std/mem.TestHistoryInterior`, `testdata/vtest/54.3-history.TestInterior` |
| VR-2522 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2523 | 27.1 | both |  | `testdata/vtest/54.3-history-small.TestEvicted`, `testdata/vtest/54.3-history.TestDoubleFree` | as native | `testdata/vtest/54.3-history-small.TestEvicted`, `testdata/vtest/54.3-history.TestDoubleFree` |
| VR-2524 | 27.1 | both |  | `std/mem.TestHistoryInterior`, `testdata/vtest/54.3-history.TestInterior` | as native | `std/mem.TestHistoryInterior`, `testdata/vtest/54.3-history.TestInterior` |
| VR-2525 | 27.1 | both |  | `testdata/vtest/54.3-history.TestBadResize` | as native | `testdata/vtest/54.3-history.TestBadResize` |
| VR-2526 | 27.1 | both |  | `std/mem.TestHistoryForeign` | as native | `std/mem.TestHistoryForeign` |
| VR-2527 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2528 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2529 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2530 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2531 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2532 | 27.1 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2533 | 27.1 | front | `cmd/varemara.TestMemHistoryCommand` |  |  |  |
| VR-2534 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2535 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2536 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2537 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2538 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2539 | 27.1 | front | `cmd/varemara.TestMemHistoryArgs` |  |  |  |
| VR-2540 | 27.1 | front | `cmd/varemara.TestMemHistoryArgs` |  |  |  |
| VR-2541 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2542 | 27.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2543 | 27.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2544 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2545 | 27.2 | front | `internal/lower.TestSiteTable` |  |  |  |
| VR-2546 | 27.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2547 | 27.2 | front | `internal/lower.TestSiteTable` |  |  |  |
| VR-2548 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2549 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2550 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2551 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2552 | 27.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2553 | 27.2 | front | `std/vare/load.TestLoadPath` |  |  |  |
| VR-2554 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2555 | 27.2 | front | `cmd/varemara.TestMemProfileLeaks` |  |  |  |
| VR-2556 | 27.2 | front | `tools/vet/checks.TestDoublefree` |  |  |  |
| VR-2557 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2558 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2559 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2560 | 27.2 | front | `internal/lower.TestSiteTable` |  |  |  |
| VR-2561 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2562 | 27.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2563 | 27.2 | both |  | `testdata/vtest/55.2-init.TestInitializer`, `testdata/vtest/55.2-sites.TestTwoOnALine`, `testdata/vtest/55.3-corpus.TestConvertedErrors` | as native | `testdata/vtest/55.2-init.TestInitializer`, `testdata/vtest/55.2-sites.TestTwoOnALine`, `testdata/vtest/55.3-corpus.TestConvertedErrors` |
| VR-2564 | 27.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2565 | 27.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2566 | 27.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2567 | 27.2 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2568 | 27.2 | both |  | `testdata/vtest/55.2-sites.TestTwoOnALine` | as native | `testdata/vtest/55.2-sites.TestTwoOnALine` |
| VR-2569 | 27.2 | both |  | `testdata/vtest/55.2-init.TestInitializer` | as native | `testdata/vtest/55.2-init.TestInitializer` |
| VR-2570 | 27.3 | front | `tools/vet.TestOwnershipCommand` |  |  |  |
| VR-2571 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2572 | 27.3 | front | `tools/vet/checks.TestDoublefreeMessages` |  |  |  |
| VR-2573 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2574 | 27.3 | front | `tools/vet/checks.TestIgnore` |  |  |  |
| VR-2575 | 27.3 | front | `tools/vet/checks.TestDoublefree` |  |  |  |
| VR-2576 | 27.3 | front | `tools/vet/checks.TestUseafterfree` |  |  |  |
| VR-2577 | 27.3 | front | `tools/vet/checks.TestViewfree` |  |  |  |
| VR-2578 | 27.3 | front | `tools/vet/checks.TestStackescape` |  |  |  |
| VR-2579 | 27.3 | front | `tools/vet/checks.TestWrongallocator`, `tools/vet/checks.TestWrongallocatorMessages` |  |  |  |
| VR-2580 | 27.3 | front | `tools/vet/checks.TestLostmemory` |  |  |  |
| VR-2581 | 27.3 | front | `tools/vet/checks.TestReleases` |  |  |  |
| VR-2582 | 27.3 | front | `tools/vet/checks.TestDoublefree` |  |  |  |
| VR-2583 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2584 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2585 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2586 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2587 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2588 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2589 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2590 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2591 | 27.3 | front | `tools/vet/checks.TestReleases` |  |  |  |
| VR-2592 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2593 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2594 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2595 | 27.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2596 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2597 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2598 | 27.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2599 | 27.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2600 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2601 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2602 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2603 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2604 | 27.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2605 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2606 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2607 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2608 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2609 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2610 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2611 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2612 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2613 | 27.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2614 | 27.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2615 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2616 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2617 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2618 | 27.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2619 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2620 | 27.4 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2621 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2622 | 27.4 | native |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native |  |
| VR-2623 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2624 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2625 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2626 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2627 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2628 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2629 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2630 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2631 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2632 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2633 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2634 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2635 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2636 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2637 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2638 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2639 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2640 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2641 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2642 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2643 | 27.4 | c |  |  |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2644 | 27.5 | front | `tools/vet/checks.TestOwnership` |  |  |  |
| VR-2645 | 27.5 | front | `tools/vet/checks.TestOwnership` |  |  |  |
| VR-2646 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2647 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2648 | 27.5 | front | `tools/vet.TestOwnershipCommand` |  |  |  |
| VR-2649 | 27.5 | front | `tools/vet/checks.TestOwnership` |  |  |  |
| VR-2650 | 27.5 | front | `tools/vet/checks.TestOwnership` |  |  |  |
| VR-2651 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2652 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2653 | 27.5 | front | `tools/vet.TestOwnershipCommand`, `tools/vet/checks.TestOwnership` |  |  |  |
| VR-2654 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2655 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2656 | 27.5 | front | `tools/vet/checks.TestOwnershipCallee` |  |  |  |
| VR-2657 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2658 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2659 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2660 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2661 | 27.5 | front | `tools/vet/checks.TestOwnershipCallee` |  |  |  |
| VR-2662 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2663 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2664 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2665 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2666 | 27.5 | front | `tools/vet/checks.TestOwnership`, `tools/vet/checks.TestOwnershipGeneric` |  |  |  |
| VR-2667 | 27.5 | front | `tools/vet/checks.TestLostmemory` |  |  |  |
| VR-2668 | 27.5 | front | `tools/vet/checks.TestMissingOwnershipUnannotated` |  |  |  |
| VR-2669 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2670 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2671 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2672 | 27.5 | front | `tools/vet/checks.TestOwnership` |  |  |  |
| VR-2673 | 27.5 | front | `tools/vet/checks.TestOwnershipGeneric` |  |  |  |
| VR-2674 | 27.5 | front | `tools/vet/checks.TestContractsAcrossPackages` |  |  |  |
| VR-2675 | 27.5 | front | `tools/vet.TestOwnershipCommand` |  |  |  |
| VR-2676 | 27.5 | front | `tools/vet/checks.TestOwnershipCallee` |  |  |  |
| VR-2677 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2678 | 27.5 | front | `tools/vet/checks.TestOwnershipCallee` |  |  |  |
| VR-2679 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2680 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2681 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2682 | 27.5 | front | `tools/vet/checks.TestOwnershipGeneric` |  |  |  |
| VR-2683 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2684 | 27.5 | front | `tools/vet/checks.TestContractsInOtherChecks` |  |  |  |
| VR-2685 | 27.5 | front | `tools/vet/checks.TestContractsInOtherChecks` |  |  |  |
| VR-2686 | 27.5 | front | `tools/vet/checks.TestOwnershipCaller` |  |  |  |
| VR-2687 | 27.5 | front | `tools/vet/checks.TestOwnershipCaller` |  |  |  |
| VR-2688 | 27.5 | front | `tools/vet/checks.TestOwnershipCallee` |  |  |  |
| VR-2689 | 27.5 | front | `tools/vet.TestOwnershipCommand` |  |  |  |
| VR-2690 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2691 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2692 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2693 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2694 | 27.5 | front | `tools/vet/checks.TestOwnershipAllocators` |  |  |  |
| VR-2695 | 27.5 | front | `tools/vet/checks.TestOwnershipAllocators` |  |  |  |
| VR-2696 | 27.5 | front | `tools/vet/checks.TestOwnershipAllocators` |  |  |  |
| VR-2697 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2698 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2699 | 27.5 | front | `tools/vet/checks.TestOwnershipNils` |  |  |  |
| VR-2700 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2701 | 27.5 | front | `tools/vet/checks.TestOwnershipNils` |  |  |  |
| VR-2702 | 27.5 | front | `tools/vet/checks.TestOwnershipNils` |  |  |  |
| VR-2703 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2704 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2705 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2706 | 27.5 | front | `tools/vet.TestMissingOwnershipCommand`, `tools/vet.TestRecordingMissingOwnership` |  |  |  |
| VR-2707 | 27.5 | front | `tools/vet/checks.TestMissingOwnershipOptional` |  |  |  |
| VR-2708 | 27.5 | front | `tools/vet.TestRecordingMissingOwnership` |  |  |  |
| VR-2709 | 27.5 | front | `tools/vet/checks.TestMissingOwnershipOptional` |  |  |  |
| VR-2710 | 27.5 | front | `tools/vet/checks.TestMissingOwnershipUnannotated` |  |  |  |
| VR-2711 | 27.5 | front | `tools/vet/checks.TestMissingOwnership` |  |  |  |
| VR-2712 | 27.5 | front | `tools/vet.TestMissingOwnershipCommand` |  |  |  |
| VR-2713 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2714 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2715 | 27.5 | front | `tools/vet/checks.TestMissingOwnership` |  |  |  |
| VR-2716 | 27.5 | front | `tools/vet/checks.TestMissingOwnership` |  |  |  |
| VR-2717 | 27.5 | front | `tools/vet/checks.TestMissingOwnership` |  |  |  |
| VR-2718 | 27.5 | front | `tools/vet/checks.TestMissingOwnership` |  |  |  |
| VR-2719 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2720 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2721 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2722 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2723 | 27.5 | front | `tools/vet/checks.TestRunOrder` |  |  |  |
| VR-2724 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2725 | 27.5 | front | `tools/vet.TestMissingOwnershipCommand` |  |  |  |
| VR-2726 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2727 | 27.5 | front | `tools/vet.TestRecordingMissingOwnership` |  |  |  |
| VR-2728 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2729 | 27.5 | front | `tools/vet/checks.TestMissingOwnership` |  |  |  |
| VR-2730 | 27.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2731 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2732 | 28.1 | front | `tools/routes/internal/evidence.TestRowsAreSubsets` |  |  |  |
| VR-2733 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2734 | 28.1 | front | `tools/routes/internal/evidence.TestOrderAndDuplicates` |  |  |  |
| VR-2735 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2736 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2737 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2738 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2739 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2740 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2741 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2742 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2743 | 28.1 | front | `tools/routes.TestCurrentDirectory` |  |  |  |
| VR-2744 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2745 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2746 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2747 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2748 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2749 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2750 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2751 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2752 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2753 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2754 | 28.1 | front | `tools/routes/internal/model.TestMerge` |  |  |  |
| VR-2755 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2756 | 28.1 | front | `tools/routes/internal/model.TestShapes` |  |  |  |
| VR-2757 | 28.1 | front | `tools/routes/internal/model.TestShapes` |  |  |  |
| VR-2758 | 28.1 | front | `tools/routes/internal/model.TestKeyIsNotDisplay` |  |  |  |
| VR-2759 | 28.1 | front | `tools/routes/internal/model.TestMerge` |  |  |  |
| VR-2760 | 28.1 | front | `tools/routes/internal/model.TestMovedDeclaration` |  |  |  |
| VR-2761 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2762 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2763 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2764 | 28.1 | front | `tools/routes/internal/inventory.TestErrorsAreCantRoutes` |  |  |  |
| VR-2765 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2766 | 28.1 | front | `tools/routes/internal/inventory.TestOutcomesAreGrowsRoutes` |  |  |  |
| VR-2767 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2768 | 28.1 | front | `internal/lower.TestStaticOfAnotherPackage` |  |  |  |
| VR-2769 | 28.1 | front | `tools/routes/internal/model.TestKeyIsNotDisplay` |  |  |  |
| VR-2770 | 28.1 | front | `tools/routes/internal/model.TestParseShapes` |  |  |  |
| VR-2771 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2772 | 28.1 | front | `tools/routes/internal/model.TestAssertedIsExecuted` |  |  |  |
| VR-2773 | 28.1 | front | `tools/routes/internal/model.TestRoundTrip` |  |  |  |
| VR-2774 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2775 | 28.1 | front | `tools/routes/internal/model.TestKeyIsNotDisplay` |  |  |  |
| VR-2776 | 28.1 | front | `tools/routes/internal/inventory.TestErrorsThroughNoStep` |  |  |  |
| VR-2777 | 28.1 | front | `internal/routes.TestEachRouteLimit`, `std/vare/routes.TestEachRouteLimit` |  |  |  |
| VR-2778 | 28.1 | front | `tools/routes/internal/inventory.TestErrorsOfASelection` |  |  |  |
| VR-2779 | 28.1 | front | `std/vare/load.TestLoadPatternsStd` |  |  |  |
| VR-2780 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2781 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2782 | 28.1 | front | `tools/routes/internal/inventory.TestErrorsThroughNoStep` |  |  |  |
| VR-2783 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2784 | 28.1 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2785 | 28.1 | front | `internal/routes.TestResumeTree`, `std/vare/routes.TestResumeTree` |  |  |  |
| VR-2786 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2787 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2788 | 28.2 | front | `tools/routes/internal/inventory.TestEnded` |  |  |  |
| VR-2789 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2790 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2791 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2792 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2793 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2794 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2795 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2796 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2797 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2798 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2799 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2800 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2801 | 28.2 | front | `tools/routes/internal/evidence.TestUnmatched` |  |  |  |
| VR-2802 | 28.2 | front | `tools/routes/internal/evidence.TestUnmatched` |  |  |  |
| VR-2803 | 28.2 | front | `tools/routes/internal/model.TestLimitations` |  |  |  |
| VR-2804 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2805 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2806 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2807 | 28.2 | front | `tools/routes/internal/inventory.TestEnded` |  |  |  |
| VR-2808 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2809 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2810 | 28.2 | front | `tools/routes/internal/inventory.TestEnded`, `tools/routes/internal/model.TestLimitations` |  |  |  |
| VR-2811 | 28.2 | front | `tools/routes/internal/inventory.TestLimitationsOfBounds` |  |  |  |
| VR-2812 | 28.2 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2813 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2814 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2815 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2816 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2817 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2818 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2819 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2820 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2821 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2822 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2823 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2824 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2825 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2826 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2827 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2828 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2829 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2830 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2831 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2832 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2833 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2834 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2835 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2836 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2837 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2838 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2839 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2840 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2841 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2842 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2843 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2844 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2845 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2846 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2847 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2848 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2849 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2850 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2851 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2852 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2853 | 28.3 | front | `tools/routes.TestReports` |  |  |  |
| VR-2854 | 28.3 | front | `tools/routes.TestReports` |  |  |  |
| VR-2855 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2856 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2857 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2858 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2859 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2860 | 28.3 | front | `cmd/varemara.TestEvidenceFile` |  |  |  |
| VR-2861 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2862 | 28.3 | front | `cmd/varemara.TestEvidenceErrors` |  |  |  |
| VR-2863 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2864 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2865 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2866 | 28.3 | front | `internal/build.TestEvidenceMain` |  |  |  |
| VR-2867 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2868 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2869 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2870 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2871 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2872 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2873 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2874 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2875 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2876 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2877 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2878 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2879 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2880 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2881 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2882 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2883 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2884 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2885 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2886 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2887 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2888 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2889 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2890 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2891 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2892 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2893 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2894 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2895 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2896 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2897 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2898 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2899 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2900 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2901 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2902 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2903 | 28.3 | both |  | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) | as native | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |
| VR-2904 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2905 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2906 | 28.3 | front | `tools/routes/internal/evidence.TestTruncated` |  |  |  |
| VR-2907 | 28.3 | front | `tools/routes/internal/evidence.TestRefused` |  |  |  |
| VR-2908 | 28.3 | front | `tools/routes/internal/evidence.TestFailedAfterAssertion` |  |  |  |
| VR-2909 | 28.3 | front | `tools/routes/internal/evidence.TestCases` |  |  |  |
| VR-2910 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2911 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2912 | 28.3 | front | `tools/routes/internal/evidence.TestCredit` |  |  |  |
| VR-2913 | 28.3 | front | `tools/routes/internal/model.TestAssertedIsExecuted` |  |  |  |
| VR-2914 | 28.3 | front | `tools/routes/internal/evidence.TestCredit` |  |  |  |
| VR-2915 | 28.3 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2916 | 28.3 | front | `tools/routes/internal/evidence.TestOrderAndDuplicates` |  |  |  |
| VR-2917 | 28.3 | front | `tools/routes/internal/evidence.TestUnmatched` |  |  |  |
| VR-2918 | 28.3 | front | `tools/routes/internal/evidence.TestTruncated` |  |  |  |
| VR-2919 | 28.3 | front | `tools/routes/internal/model.TestAssertedIsExecuted` |  |  |  |
| VR-2920 | 28.4 | front | `tools/routes.TestOnceAndAgain` |  |  |  |
| VR-2921 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2922 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2923 | 28.4 | front | `cmd/varemara.TestEvidenceRun` |  |  |  |
| VR-2924 | 28.4 | front | `tools/routes.TestReports` |  |  |  |
| VR-2925 | 28.4 | front | `tools/routes.TestHTML` |  |  |  |
| VR-2926 | 28.4 | front | `tools/routes.TestPlaces` |  |  |  |
| VR-2927 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2928 | 28.4 | front | `tools/routes.TestPolicy` |  |  |  |
| VR-2929 | 28.4 | front | `tools/routes.TestDetails` |  |  |  |
| VR-2930 | 28.4 | front | `tools/routes.TestDetails` |  |  |  |
| VR-2931 | 28.4 | front | `tools/routes/internal/text.TestDetailWants` |  |  |  |
| VR-2932 | 28.4 | front | `tools/routes.TestFuncRefused` |  |  |  |
| VR-2933 | 28.4 | front | `tools/routes.TestFuncRefused` |  |  |  |
| VR-2934 | 28.4 | front | `tools/routes/internal/text.TestDetailWants` |  |  |  |
| VR-2935 | 28.4 | front | `tools/routes.TestDetails` |  |  |  |
| VR-2936 | 28.4 | front | `tools/routes.TestPlaces` |  |  |  |
| VR-2937 | 28.4 | front | `tools/routes.TestPlaces` |  |  |  |
| VR-2938 | 28.4 | front | `tools/routes.TestPlaces` |  |  |  |
| VR-2939 | 28.4 | front | `tools/routes.TestPlaces` |  |  |  |
| VR-2940 | 28.4 | front | `tools/routes.TestPlaces` |  |  |  |
| VR-2941 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2942 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2943 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2944 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2945 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2946 | 28.4 | front | `tools/routes/internal/text.TestCounts` |  |  |  |
| VR-2947 | 28.4 | front | `tools/routes/internal/text.TestNotes` |  |  |  |
| VR-2948 | 28.4 | front | `tools/routes/internal/text.TestColumns` |  |  |  |
| VR-2949 | 28.4 | front | `tools/routes/internal/text.TestColumns` |  |  |  |
| VR-2950 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2951 | 28.4 | front | `internal/e2e.TestRoutesOfTheLibrary` |  |  |  |
| VR-2952 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2953 | 28.4 | front | `tools/routes.TestHasTests` |  |  |  |
| VR-2954 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2955 | 28.4 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2956 | 28.4 | front | `tools/routes.TestCurrentDirectory` |  |  |  |
| VR-2957 | 28.4 | front | `tools/routes.TestOnceAndAgain` |  |  |  |
| VR-2958 | 28.4 | front | `tools/routes.TestReports` |  |  |  |
| VR-2959 | 28.4 | front | `tools/routes.TestJSON` |  |  |  |
| VR-2960 | 28.4 | front | `cmd/varemara.TestEvidenceStartFailed` |  |  |  |
| VR-2961 | 28.5 | front | `tools/routes.TestJSON` |  |  |  |
| VR-2962 | 28.5 | front | `tools/routes.TestJSON` |  |  |  |
| VR-2963 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2964 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2965 | 28.5 | front | `tools/routes.TestPlaces` |  |  |  |
| VR-2966 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2967 | 28.5 | front | `tools/routes/internal/report.TestIndependentDecoding` |  |  |  |
| VR-2968 | 28.5 | front | `tools/routes/internal/report.TestNoHostValues` |  |  |  |
| VR-2969 | 28.5 | front | `tools/routes.TestDocumentedExample` |  |  |  |
| VR-2970 | 28.5 | front | `tools/routes.TestJSON`, `tools/routes/internal/report.TestShuffledEvidence` |  |  |  |
| VR-2971 | 28.5 | front | `tools/routes.TestHTML` |  |  |  |
| VR-2972 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2973 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2974 | 28.5 | front | `tools/routes/internal/html.TestEscaping` |  |  |  |
| VR-2975 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2976 | 28.5 | front | `tools/routes.TestHTML` |  |  |  |
| VR-2977 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2978 | 28.5 | front | `tools/routes.TestCollisions` |  |  |  |
| VR-2979 | 28.5 | front | `tools/routes.TestJSONNotWritten`, `tools/routes/internal/report.TestWriteFile` |  |  |  |
| VR-2980 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2981 | 28.5 | front | `tools/routes.TestDocumentedExample` |  |  |  |
| VR-2982 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2983 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2984 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2985 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2986 | 28.5 | front | `tools/routes.TestJSON` |  |  |  |
| VR-2987 | 28.5 | front | `tools/routes.TestJSONNotWritten` |  |  |  |
| VR-2988 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2989 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2990 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2991 | 28.5 | front | `tools/routes/internal/report.TestReadRefuses` |  |  |  |
| VR-2992 | 28.5 | front | `tools/routes/internal/html.TestEscaping` |  |  |  |
| VR-2993 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2994 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2995 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2996 | 28.5 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-2997 | 28.5 | front | `tools/routes.TestHTML` |  |  |  |
| VR-2998 | 28.5 | front | `tools/routes.TestCollisions` |  |  |  |
| VR-2999 | 28.6 | front | `tools/routes.TestPolicy`, `tools/routes/internal/policy.TestPercent` |  |  |  |
| VR-3000 | 28.6 | front | `tools/routes/internal/policy.TestApply` |  |  |  |
| VR-3001 | 28.6 | front | `tools/routes/internal/policy.TestApply` |  |  |  |
| VR-3002 | 28.6 | front | `tools/routes/internal/policy.TestParse` |  |  |  |
| VR-3003 | 28.6 | front | `tools/routes/internal/policy.TestMeets` |  |  |  |
| VR-3004 | 28.6 | front | `tools/routes/internal/policy.TestMeets` |  |  |  |
| VR-3005 | 28.6 | front | `tools/routes.TestPolicy` |  |  |  |
| VR-3006 | 28.6 | front | `tools/routes.TestPolicy` |  |  |  |
| VR-3007 | 28.6 | front | `tools/routes.TestPolicy` |  |  |  |
| VR-3008 | 28.6 | front | `tools/routes.TestJSONStatus` |  |  |  |
| VR-3009 | 28.6 | front | `tools/routes.TestBaseline` |  |  |  |
| VR-3010 | 28.6 | front | `tools/routes.TestBaseline` |  |  |  |
| VR-3011 | 28.6 | front | `tools/routes/internal/compare.TestFields` |  |  |  |
| VR-3012 | 28.6 | front | `tools/routes.TestBaseline` |  |  |  |
| VR-3013 | 28.6 | front | `tools/routes.TestBaseline` |  |  |  |
| VR-3014 | 28.6 | front | `tools/routes/internal/report.TestReadRefuses` |  |  |  |
| VR-3015 | 28.6 | front | `tools/routes.TestBaseline`, `tools/routes/internal/compare.TestCompare` |  |  |  |
| VR-3016 | 28.6 | front | `tools/routes/internal/compare.TestCompare` |  |  |  |
| VR-3017 | 28.6 | front | `tools/routes.TestBaseline` |  |  |  |
| VR-3018 | 28.6 | front | `tools/routes.TestBaseline` |  |  |  |
| VR-3019 | 28.6 | front | `tools/routes.TestRegression`, `tools/routes/internal/compare.TestRegressions` |  |  |  |
| VR-3020 | 28.6 | front | `tools/routes.TestTakenAway`, `tools/routes/internal/compare.TestCompare` |  |  |  |
| VR-3021 | 28.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3022 | 28.6 | front | `tools/routes.TestReports` |  |  |  |
| VR-3023 | 28.6 | front | `tools/routes.TestReports` |  |  |  |
| VR-3024 | 28.6 | front | `tools/routes.TestRefused` |  |  |  |
| VR-3025 | 28.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3026 | 28.6 | front | `tools/routes.TestReports` |  |  |  |
| VR-3027 | 28.6 | front | `tools/routes.TestPolicy` |  |  |  |
| VR-3028 | 28.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3029 | 28.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3030 | 28.6 | front | `tools/routes/internal/policy.TestParse` |  |  |  |
| VR-3031 | 28.6 | front | `tools/routes.TestRefused` |  |  |  |
| VR-3032 | 28.6 | front | `tools/routes.TestPolicyJSON` |  |  |  |
| VR-3033 | 28.6 | front | `tools/routes.TestPolicy` |  |  |  |
| VR-3034 | 28.6 | front | `tools/routes.TestPolicy` |  |  |  |
| VR-3035 | 28.6 | front | `tools/routes/internal/compare.TestFields` |  |  |  |
| VR-3036 | 28.6 | front | `cmd/varemara.TestEvidenceBuildLine` |  |  |  |
| VR-3037 | 28.6 | front | `tools/routes.TestCollisions` |  |  |  |
| VR-3038 | 28.6 | front | `tools/routes/internal/evidence.TestTruncated` |  |  |  |
| VR-3039 | 28.6 | front | `tools/routes/internal/compare.TestCompare` |  |  |  |
| VR-3040 | 28.6 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3041 | 28.6 | front | `tools/routes.TestBaseline` |  |  |  |
| VR-3042 | 28.6 | front | `tools/routes.TestRegression`, `tools/routes/internal/compare.TestRegressions` |  |  |  |
| VR-3043 | 28.6 | front | `tools/routes.TestRegression` |  |  |  |
| VR-3044 | 28.6 | front | `tools/routes.TestRegression` |  |  |  |
| VR-3045 | 28.6 | front | `tools/routes.TestRegression` |  |  |  |
| VR-3046 | 28.6 | front | `tools/routes.TestRegression` |  |  |  |
| VR-3047 | 28.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3048 | 28.7 | front | `tools/routes.TestRecording` |  |  |  |
| VR-3049 | 28.7 | front | `tools/routes.TestRecording` |  |  |  |
| VR-3050 | 28.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3051 | 28.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3052 | 28.7 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3053 | 28.7 | front | `tools/routes.TestRecording` |  |  |  |
| VR-3054 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3055 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3056 | 28.9 | front | `tools/routes.TestStarts` |  |  |  |
| VR-3057 | 28.9 | front | `tools/routes.TestStarts` |  |  |  |
| VR-3058 | 28.9 | front | `tools/routes.TestStarts` |  |  |  |
| VR-3059 | 28.9 | front | `tools/routes/internal/evidence.TestEntries` |  |  |  |
| VR-3060 | 28.9 | front | `tools/routes.TestStarts` |  |  |  |
| VR-3061 | 28.9 | front | `tools/routes.TestStarts` |  |  |  |
| VR-3062 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3063 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3064 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3065 | 28.9 | front | `tools/routes/internal/report.TestArrangeSeen` |  |  |  |
| VR-3066 | 28.9 | front | `tools/routes.TestStarts` |  |  |  |
| VR-3067 | 28.9 | front | `tools/routes.TestStarts` |  |  |  |
| VR-3068 | 28.9 | front | `tools/routes.TestStarts` |  |  |  |
| VR-3069 | 28.9 | front | `tools/routes.TestStarts` |  |  |  |
| VR-3070 | 28.9 | front | `internal/build.TestLoadTestErrors` |  |  |  |
| VR-3071 | 28.9 | front | `std/vare/routes.TestEdges` |  |  |  |
| VR-3072 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3073 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3074 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3075 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3076 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3077 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3078 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3079 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3080 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3081 | 28.9 | front | `tools/routes/internal/evidence.TestEntries` |  |  |  |
| VR-3082 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3083 | 28.9 | front | `tools/routes/internal/evidence.TestUnmatched` |  |  |  |
| VR-3084 | 28.9 | front | `tools/routes.TestTakenAway` |  |  |  |
| VR-3085 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3086 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3087 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3088 | 28.9 | front | `internal/routes.TestCalledLiteral`, `std/vare/routes.TestCalledLiteral` |  |  |  |
| VR-3089 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3090 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3091 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3092 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3093 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3094 | 28.9 | front | `internal/routes.TestResumeTree`, `std/vare/routes.TestResumeTree` |  |  |  |
| VR-3095 | 28.9 | front | `tools/routes/internal/evidence.TestOpenRoutes` |  |  |  |
| VR-3096 | 28.9 | front | `tools/routes/internal/evidence.TestOpenRoutes` |  |  |  |
| VR-3097 | 28.9 | front | `tools/routes/internal/evidence.TestOpenRoutes` |  |  |  |
| VR-3098 | 28.9 | front | `tools/routes/internal/evidence.TestOpenRoutes` |  |  |  |
| VR-3099 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3100 | 28.9 | front | `tools/routes/internal/text.TestPassedIn` |  |  |  |
| VR-3101 | 28.9 | front | `tools/routes/internal/text.TestPassedIn` |  |  |  |
| VR-3102 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3103 | 28.9 | front | `tools/routes/internal/report.TestArrangeSeen` |  |  |  |
| VR-3104 | 28.9 | front | `tools/routes/internal/evidence.TestPassedIn` |  |  |  |
| VR-3105 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3106 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3107 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3108 | 28.9 | front | `cmd/varemara.TestCantRoutesLimit`, `cmd/varemara.TestGrowsRoutesLimit` |  |  |  |
| VR-3109 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3110 | 28.9 | front | `tools/routes/internal/text.TestCounts` |  |  |  |
| VR-3111 | 28.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3112 | 28.9 | front | `tools/routes.TestTakenAway`, `tools/routes/internal/policy.TestApply` |  |  |  |
| VR-3113 | 25.8 | front | `tools/internal/ide.TestAtWithMistakes` |  |  |  |
| VR-3114 | 25.8 | front | `tools/internal/ide.TestAtWithMistakes` |  |  |  |
| VR-3115 | 25.8 | front | `tools/internal/ide.TestCheckedAgain` |  |  |  |
| VR-3116 | 25.8 | front | `tools/internal/ide.TestFreeLeavesNothing` |  |  |  |
| VR-3117 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-3118 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-3119 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-3120 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-3121 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-3122 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-3123 | 25.8 | front | `tools/internal/ide.TestCantLine`, `tools/internal/ide.TestDeclarations`, `tools/lsp.TestSessions` |  |  |  |
| VR-3124 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-3125 | 25.8 | front | `tools/internal/ide.TestDeclarations`, `tools/lsp.TestSessions` |  |  |  |
| VR-3126 | 25.8 | front | `tools/internal/ide.TestDeclarations`, `tools/lsp.TestSessions` |  |  |  |
| VR-3127 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-3128 | 25.8 | front | `tools/internal/ide.TestComplete`, `tools/lsp.TestSessions` |  |  |  |
| VR-3129 | 25.8 | front | `tools/lsp.TestSessions` |  |  |  |
| VR-3130 | 25.8 | front | `tools/lsp.TestRenameBuilds`, `tools/lsp.TestSessions` |  |  |  |
| VR-3131 | 25.9 | front | `tools/play.TestRun` |  |  |  |
| VR-3132 | 25.9 | front | `cmd/varemara.TestToolRunner`, `tools/play.TestSignal` |  |  |  |
| VR-3133 | 25.9 | front | open: no test names it yet: step 27.6 named the tests whose comments say what they test, and did not reach this rule (QUESTIONS 1007) |  |  |  |
| VR-3134 | 5 | front | `testdata/errors/2.1-decls.vare`, `testdata/errors/2.1-types.vare`, `testdata/errors/2.2-assign.vare`, `testdata/errors/2.2-constants.vare`, `testdata/errors/2.4-arrays.vare`, `testdata/errors/2.4-pointers.vare`, `testdata/errors/2.4-structs.vare`, `testdata/errors/30.10-constants.vare`, `testdata/errors/33.R-constraint-names-itself.vare`, `testdata/errors/4.1-methods.vare` |  |  |  |
| VR-3135 | 7 | front | `testdata/errors/2.2-comparisons.vare`, `testdata/errors/2.2-operators.vare`, `testdata/errors/2.2-shifts.vare`, `testdata/errors/2.3-assign.vare`, `testdata/errors/2.3-calls.vare`, `testdata/errors/2.3-statements.vare`, `testdata/errors/2.4-builtins.vare`, `testdata/errors/2.5-more.vare` |  |  |  |
| VR-3136 | 22.3 | both |  | `testdata/run/27.8-cover-pkg` | as native | `testdata/run/27.8-cover-pkg` |
| VR-3137 | 16.5 | c |  |  |  | `internal/cgen.TestStrictDeclarations`, `internal/cgen.TestStrictDeclaredInParts`, `internal/cgen.TestStrictForeign`, `internal/cgen.TestStrictParts`, `internal/cgen.TestStrictReasons`, `internal/cgen.TestStrictVariadic`, `testdata/run/28.5-library` |
| VR-3138 | 22.11 | c |  |  |  | `internal/build.TestStrictSymbols` |
| VR-3139 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-3140 | 22.11 | c |  |  |  | `internal/cgen.TestStrictNothing`, `internal/cgen.TestStrictParts`, `internal/cgen.TestStrictPlain`, `testdata/run/28.5-empty-literal`, `testdata/run/28.5-plain` |
| VR-3141 | 22.11 | c |  |  |  | `internal/cgen.TestStrictComparisons`, `internal/cgen.TestStrictTwice`, `testdata/run/28.5-plain` |
| VR-3142 | 22.11 | c |  |  |  | `internal/cgen.TestStrictNever` |
| VR-3143 | 22.11 | c |  |  |  | `testdata/run/28.6-long-strings` |
| VR-3144 | 22.11 | c |  |  |  | `internal/e2e.TestRun` |
| VR-3145 | 22.11 | c |  |  |  | open: no test names it yet |
| VR-3146 | 22.11 | front | `cmd/varemara.TestBuildCommandErrors` |  |  |  |
| VR-3147 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-3148 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-3149 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-3150 | 22.11 | c |  |  |  | `internal/e2e.TestStrictC` |
| VR-3151 | 16.5 | c |  |  |  | `internal/e2e.TestStrictC`, `testdata/run/28.5-plain` |
| VR-3152 | 25.6 | c |  |  |  | open: no test names it yet |
| VR-3153 | 7.1 | both |  | `internal/e2e.TestEndlessLoop` | as native | `internal/e2e.TestEndlessLoop` |
| VR-3154 | 22.4 | c |  |  |  | `internal/cgen.TestCheckedHead`, `internal/e2e.TestCheckedC` |
| VR-3155 | 22.4 | c |  |  |  | `internal/e2e.TestCheckedC` |
| VR-3156 | 22.4 | front | `internal/build.TestChecked` |  |  |  |
| VR-3157 | 22.6 | front | `internal/native/amd64.TestAllLLVM` |  |  |  |
| VR-3158 | 22.6 | front | `internal/rewrite.TestFiles` |  |  |  |
| VR-3159 | 22.6 | front | `internal/build.TestRules`, `internal/lower.TestRules` |  |  |  |
| VR-3160 | 22.7 | front | `cmd/varesmith.TestChosen`, `cmd/varesmith.TestFeatures` |  |  |  |
| VR-3161 | 22.7 | front | `cmd/varesmith.TestGo` |  |  |  |
| VR-3162 | 22.7 | front | `cmd/varesmith.TestLeaks` |  |  |  |
| VR-3163 | 22.4 | native |  | `internal/native/amd64.TestListing`, `internal/native/amd64.TestShapes` | open: the rule is about the checked mode, which the native backend has for x86-64 only (SPEC §23.5) |  |
| VR-3164 | 22.7 | front | `internal/e2e.TestSmithScript` |  |  |  |
| VR-3165 | 22.7 | front | `internal/e2e.TestSmithScript` |  |  |  |
| VR-3166 | 22.7 | front | `cmd/varereduce.TestReduce`, `internal/e2e.TestSmithDiffers` |  |  |  |
| VR-3167 | 22.7 | front | `cmd/mutants.TestRun`, `cmd/mutants.TestSlow` |  |  |  |
| VR-3168 | 22.7 | front | `cmd/mutants.TestTable` |  |  |  |
| VR-3169 | 22.4 | front | `cmd/varemara.TestCheckedBuild` |  |  |  |
| VR-3170 | 22.4 | front | `internal/build.TestValidator` |  |  |  |
| VR-3171 | 22.4 | front | `internal/build.TestValidator` |  |  |  |
| VR-3172 | 22.4 | front | `cmd/varemara.TestCheckedBuild` |  |  |  |
| VR-3173 | 22.4 | front | `cmd/varemara.TestCheckedBuild` |  |  |  |
| VR-3174 | 22.4 | c |  |  |  | `internal/build.TestCheckedRelease` |
| VR-3175 | 22.4 | front | `cmd/varemara.TestCheckedBuild` |  |  |  |
| VR-3176 | 16.1 | front | `cmd/varemara.TestCheckedBuild` |  |  |  |
| VR-3177 | 5 | front | `testdata/errors/30.8-type-size.vare` |  |  |  |
| VR-3178 | 22.4 | c |  |  |  | `check/c.TestSanitizers`, `internal/e2e.TestAsanHooks` |
| VR-3179 | 9.6 | both |  | `testdata/run/30.10-defer-error` | as native | `testdata/run/30.10-defer-error` |
| VR-3180 | 9.6 | both |  | `testdata/run/30.10-error-moving` | as native | `testdata/run/30.10-error-moving` |
| VR-3181 | 5.3 | front | `testdata/errors/30.10-type-parameter-names.vare` |  |  |  |
| VR-3182 | 9.6 | both |  | `testdata/run/30.10-package-looked-at` | as native | `testdata/run/30.10-package-looked-at` |
| VR-3183 | 16.1 | front | `cmd/varemara.TestRunLeavesNothingAtASignal` |  |  |  |
| VR-3184 | 5.2 | both |  | `testdata/run/30.10-method-value-loop` | as native | `testdata/run/30.10-method-value-loop` |
| VR-3185 | 9.6 | both |  | `testdata/run/30.10-literal-unfinished` | as native | `testdata/run/30.10-literal-unfinished` |
| VR-3186 | 9.6 | both |  | `testdata/run/30.10-literal-unfinished` | as native | `testdata/run/30.10-literal-unfinished` |
| VR-3187 | 5 | both |  | `testdata/run/30.10-slice-literal-loop` | as native | `testdata/run/30.10-slice-literal-loop` |
| VR-3188 | 6 | both |  | `testdata/run/30.10-init-order-constant` | as native | `testdata/run/30.10-init-order-constant` |
| VR-3189 | 25.2 | front | `tools/vet/checks.TestLoopshare` |  |  |  |
| VR-3190 | 16.1 | front | `cmd/varemara.TestRunLeavesNothingAtASignal`, `internal/build.TestCCWorkDirectory` |  |  |  |
| VR-3191 | 25 | front | `internal/build.TestToolSweep` |  |  |  |
| VR-3192 | 16.5 | c |  |  |  | `testdata/run/30.10-nan-after-compare` |
| VR-3193 | 9.4 | both |  | `std/runtime.TestErrorOfFourGigabytes` | as native | `std/runtime.TestErrorOfFourGigabytes` |
| VR-3194 | 8.3 | both |  | `testdata/run/30.10-branch-names`, `testdata/vtest/10.2-branch.TestBranch_ANameThatIsFreed` | as native | `testdata/run/30.10-branch-names`, `testdata/vtest/10.2-branch.TestBranch_ANameThatIsFreed` |
| VR-3195 | 16.6 | both |  | `std/os/signal.TestSignalsOfAStartedProgram`, `std/os/signal.TestStartWhileSignalsCome`, `std/runtime.TestSpawnSignals` | as native | `std/os/signal.TestSignalsOfAStartedProgram`, `std/os/signal.TestStartWhileSignalsCome`, `std/runtime.TestSpawnSignals` |
| VR-3196 | 25.8 | front | `tools/internal/ide.TestPositionsDoNotRunOut` |  |  |  |
| VR-3197 | 25.1 | front | `std/vare/printer.TestFormat`, `tools/fmt.TestLeavesABrokenText` |  |  |  |
| VR-3198 | 25.1 | front | `tools/fmt.TestReadOnlyFile`, `tools/fmt.TestWritesBehindALink` |  |  |  |
| VR-3199 | 25.8 | front | `tools/internal/ide.TestInstancesOfSharedPackages` |  |  |  |
| VR-3200 | 25.9 | front | `tools/play.TestForeignPage` |  |  |  |
| VR-3201 | 16.1 | front | `cmd/varemara.TestToolsLeaveNothingAtASignal`, `tools/internal/workdir.TestMakeAndRemove` |  |  |  |
| VR-3202 | 22.8 | front | `cmd/varemara.TestBuildCommandErrors`, `internal/profile.TestProfileAsked` |  |  |  |
| VR-3203 | 22.8 | front | `internal/profile.TestProfileOfAModule` |  |  |  |
| VR-3204 | 22.8 | front | `internal/profile.TestProfileOfATest` |  |  |  |
| VR-3205 | 22.8 | front | `internal/profile.TestLibraryPlaces`, `testdata/errors/31.1-recursion` |  |  |  |
| VR-3206 | 22.8 | front | `testdata/errors/31.1-recursion` |  |  |  |
| VR-3207 | 22.8 | front | `internal/profile.TestThreadIsNoCall` |  |  |  |
| VR-3208 | 22.8 | front | `testdata/errors/31.2-startup` |  |  |  |
| VR-3209 | 22.8 | front | `testdata/errors/31.2-startup` |  |  |  |
| VR-3210 | 22.8 | front | `internal/profile.TestStartKept`, `testdata/errors/31.2-startup` |  |  |  |
| VR-3211 | 22.8 | front | `testdata/errors/31.2-startup` |  |  |  |
| VR-3212 | 22.8 | front | `internal/profile.TestStartKept`, `testdata/errors/31.2-freestanding-late` |  |  |  |
| VR-3213 | 22.8 | front | `testdata/errors/31.2-startup` |  |  |  |
| VR-3214 | 22.8 | front | `testdata/errors/31.2-startup-main` |  |  |  |
| VR-3215 | 22.8 | front | `internal/e2e.TestSafety`, `internal/profile.TestStartKept`, `testdata/errors/31.2-freestanding-late`, `testdata/errors/31.2-freestanding-no-seal` |  |  |  |
| VR-3216 | 22.8 | both |  | `testdata/run/31.2-arena`, `testdata/run/31.2-late-arena` | as native | `testdata/run/31.2-arena`, `testdata/run/31.2-late-arena` |
| VR-3217 | 22.8 | both |  | `testdata/run/31.2-arena`, `testdata/run/31.2-late-resize`, `testdata/run/31.9-sealed` | as native | `testdata/run/31.2-arena`, `testdata/run/31.2-late-resize`, `testdata/run/31.9-sealed` |
| VR-3218 | 22.8 | both |  | `testdata/run/31.2-late-thread`, `testdata/run/31.2-threads`, `testdata/run/31.9-sealed` | as native | `testdata/run/31.2-late-thread`, `testdata/run/31.2-threads`, `testdata/run/31.9-sealed` |
| VR-3219 | 22.8 | front | `internal/profile.TestUnsafeInLibrary`, `testdata/errors/31.3-rules` |  |  |  |
| VR-3220 | 22.8 | front | `internal/profile.TestUnsafeOfAModule`, `testdata/errors/31.3-rules` |  |  |  |
| VR-3221 | 22.8 | front | `testdata/errors/31.3-rules` |  |  |  |
| VR-3222 | 22.8 | front | `testdata/errors/31.3-rules` |  |  |  |
| VR-3223 | 22.8 | front | `testdata/errors/31.3-rules` |  |  |  |
| VR-3224 | 22.8 | both |  | `check/native.TestNil`, `testdata/run/31.3-rules` | `testdata/run/31.3-rules` | `testdata/run/31.3-rules` |
| VR-3225 | 22.8 | both |  | `testdata/run/31.3-nil` | as native | `testdata/run/31.3-nil` |
| VR-3226 | 22.8 | front | `internal/lower.TestNilChecks` |  |  |  |
| VR-3227 | 22.8 | front | `testdata/errors/31.3-rules` |  |  |  |
| VR-3228 | 22.8 | front | `internal/profile.TestChecksRemoved` |  |  |  |
| VR-3229 | 22.8 | front | `internal/profile.TestPanicIsNoCycle` |  |  |  |
| VR-3230 | 22.10 | both |  | `testdata/vtest/31.4-handler.TestAt` | as native | `testdata/vtest/31.4-handler.TestAt` |
| VR-3231 | 22.10 | both |  | `internal/build.TestHandlerKinds` | as native | `internal/build.TestHandlerKinds` |
| VR-3232 | 22.10 | both |  | `internal/build.TestHandlerKinds` | as native | `internal/build.TestHandlerKinds` |
| VR-3233 | 22.10 | both |  | `internal/build.TestHandlerKinds` | as native | `internal/build.TestHandlerKinds` |
| VR-3234 | 22.10 | both |  | `testdata/run/31.4-together` | as native | `testdata/run/31.4-together` |
| VR-3235 | 22.10 | both |  | `testdata/run/31.4-long` | as native | `testdata/run/31.4-long` |
| VR-3236 | 22.10 | front | `testdata/errors/31.4-directive` |  |  |  |
| VR-3237 | 13.1 | front | `testdata/errors/31.4-no-handler-freestanding` |  |  |  |
| VR-3238 | 22.10 | front | `testdata/errors/31.4-handler` |  |  |  |
| VR-3239 | 22.10 | front | `internal/profile.TestNeverReturns`, `testdata/errors/31.4-handler` |  |  |  |
| VR-3240 | 22.9 | native |  | `internal/build.TestStackOfTheStart` | as native |  |
| VR-3241 | 22.9 | front | `internal/profile.TestStackOfPaths` |  |  |  |
| VR-3242 | 22.9 | front | `internal/profile.TestStackOfPaths` |  |  |  |
| VR-3243 | 22.8 | both |  | `testdata/run/31.5-arena`, `testdata/run/31.9-sealed` | as native | `testdata/run/31.5-arena`, `testdata/run/31.9-sealed` |
| VR-3244 | 22.9 | front | `cmd/varemara.TestStack` |  |  |  |
| VR-3245 | 22.8 | front | `testdata/errors/31.5-bodyless` |  |  |  |
| VR-3246 | 16.1 | both |  | `internal/e2e.TestStackUsed` | as native | `internal/e2e.TestStackUsed` |
| VR-3247 | 22.9 | both |  | `internal/build.TestBoundAtStart`, `internal/build.TestCLibraryStack` | open: the numbers of the functions of C are for glibc on x86-64 (SPEC §22.9) | `internal/build.TestBoundAtStart`, `internal/build.TestCLibraryStack` |
| VR-3248 | 22.9 | front | `internal/profile.TestStackOfPaths` |  |  |  |
| VR-3249 | 22.9 | front | `internal/lower.TestLoopLimits` |  |  |  |
| VR-3250 | 22.9 | native |  | `internal/build.TestFlow` | `internal/build.TestFlowARM64`, `internal/native/arm64.TestFacts` |  |
| VR-3251 | 22.9 | front | `internal/build.TestFlowOfSource` |  |  |  |
| VR-3252 | 22.8 | both |  | `testdata/run/31.8-packages` | as native | `testdata/run/31.8-packages` |
| VR-3253 | 22.8 | front | `internal/profile.TestLibraryPlaces` |  |  |  |
| VR-3254 | 22.8 | both |  | `testdata/run/31.8-allocators`, `testdata/run/31.8-under` | as native | `testdata/run/31.8-allocators`, `testdata/run/31.8-under` |
| VR-3255 | 22.8 | front | `internal/build.TestCheckLibrary` |  |  |  |
| VR-3256 | 22.8 | front | `internal/profile.TestLibraryPlaces` |  |  |  |
| VR-3257 | 22.8 | front | `internal/build.TestCheckLibrary`, `internal/e2e.TestProfileOfTheRuntime` |  |  |  |
| VR-3258 | 22.8 | front | `internal/build.TestCheckLibrary` |  |  |  |
| VR-3259 | 22.8 | front | `internal/e2e.TestCoverageRuntimeScript` |  |  |  |
| VR-3260 | 16.1 | front | `cmd/varemara.TestEnvironment` |  |  |  |
| VR-3261 | 16.1 | both |  | `internal/e2e.TestReproNative` | as native | `internal/e2e.TestReproC` |
| VR-3262 | 16.1 | front | `internal/build.TestBuildOptions` |  |  |  |
| VR-3263 | 22.12 | both |  | `internal/e2e.TestReproNative` | as native | `internal/e2e.TestReproC` |
| VR-3264 | 22.12 | c |  |  |  | `internal/e2e.TestReproC` |
| VR-3265 | 25.5 | both |  | `internal/build.TestWrittenNames` | open: the test is for this machine (internal/build/debug_test.go); the names of the files are made before the backend | `internal/build.TestWrittenNames` |
| VR-3266 | 22.12 | front | `internal/e2e.TestBuildScript` |  |  |  |
| VR-3267 | 22.12 | front | `internal/e2e.TestBuildScript`, `std.TestHash` |  |  |  |
| VR-3268 | 22.12 | front | `cmd/varemara.TestStamp`, `cmd/varemara.TestVersionVerbose` |  |  |  |
| VR-3269 | 22.12 | front | `cmd/varemara.TestManifest`, `cmd/varemara.TestManifestFlow`, `cmd/varemara.TestManifestLibrary`, `internal/build.TestManifestFiles`, `internal/build.TestManifestToolPath` |  |  |  |
| VR-3270 | 22.12 | front | `cmd/varemara.TestManifest`, `cmd/varemara.TestManifestCommand` |  |  |  |
| VR-3271 | 22.12 | front | `cmd/varemara.TestManifestCheck` |  |  |  |
| VR-3272 | 22.13 | front | `internal/e2e.TestTwoToolchainsDiffer` |  |  |  |
| VR-3273 | 22.13 | front | `internal/e2e.TestRelease`, `internal/e2e.TestReleaseRefused` |  |  |  |
| VR-3274 | 22.13 | front | `internal/e2e.TestReleaseSignRefuses` |  |  |  |
| VR-3275 | 22.13 | front | `internal/e2e.TestReleaseVerify` |  |  |  |
| VR-3276 | 22.12 | front | `cmd/varemara.TestManifestValidator` |  |  |  |
| VR-3277 | 22.4 | front | `cmd/varemara.TestFilesTaken` |  |  |  |
| VR-3278 | 22.14 | front | `cmd/varemara.TestProfileErrors`, `internal/e2e.TestAnomalies`, `internal/e2e.TestSignalsOfARun` |  |  |  |
| VR-3279 | 22.14 | front | `internal/e2e.TestAnomalies` |  |  |  |
| VR-3280 | 22.14 | front | `cmd/varemara.TestEndOfASession`, `cmd/varemara.TestSignalSeenByTheToolFirst`, `internal/build.TestRunToolWaitsForTheSignal`, `internal/e2e.TestAnomalies` |  |  |  |
| VR-3281 | 22.14 | front | `cmd/varemara.TestCaught`, `cmd/varemara.TestInterruptWhileAProgramStarts`, `cmd/varemara.TestRunLeavesNothingAtASignal`, `internal/e2e.TestSignalsOfARun` |  |  |  |
| VR-3282 | 16.1 | front | `internal/e2e.TestAnomalies` |  |  |  |
| VR-3283 | 22.14 | front | `internal/e2e.TestAnomalies` |  |  |  |
| VR-3284 | 22.14 | front | `internal/e2e.TestEvidenceScript`, `internal/e2e.TestScriptsWithoutTheirTools` |  |  |  |
| VR-3285 | 22.14 | front | `internal/e2e.TestEvidenceScript` |  |  |  |
| VR-3286 | 4.1 | front | `internal/build.TestTargetFiles`, `internal/frontcompat.TestFiles`, `std/vare/load.TestLoadTarget`, `std/vare/load.TestWants` |  |  |  |
| VR-3287 | 23.2 | front | `internal/build.TestTargetFiles`, `internal/frontcompat.TestFiles`, `std/vare/load.TestWants` |  |  |  |
| VR-3288 | 23.2 | front | `internal/build.TestTargetFiles`, `internal/frontcompat.TestFiles`, `std/vare/load.TestWants` |  |  |  |
| VR-3289 | 23.2 | front | `internal/build.TestTargetFiles`, `internal/build.TestUnixFiles`, `internal/frontcompat.TestFiles`, `std/vare/load.TestWants` |  |  |  |
| VR-3290 | 23.2 | front | `internal/build.TestTargetFiles`, `internal/frontcompat.TestFiles`, `std/vare/load.TestWants` |  |  |  |
| VR-3291 | 23.2 | front | `internal/build.TestWrongNames`, `internal/frontcompat.TestFiles`, `std/vare/load.TestWrongNames` |  |  |  |
| VR-3292 | 23.1 | front | `internal/build.TestParseTarget`, `internal/build.TestTargetsThatAreNotBuilt`, `std/vare/load.TestParseTarget` |  |  |  |
| VR-3293 | 16.1 | front | `cmd/varemara.TestVersionTargets`, `internal/build.TestTargetLines` |  |  |  |
| VR-3294 | 14.3 | front | `internal/build.TestOtherProcessor` |  |  |  |
| VR-3295 | 23.2 | front | `internal/build.TestAssemblyFiles` |  |  |  |
| VR-3296 | 24.4 | front | `internal/build.TestBelongs`, `internal/build.TestWrongLines`, `internal/frontcompat.TestBuildLines`, `std/vare/load.TestBelongs`, `std/vare/load.TestLines` |  |  |  |
| VR-3297 | 24.4 | front | `internal/build.TestParseTags`, `internal/frontcompat.TestBuildLines`, `std/vare/load.TestParseTags` |  |  |  |
| VR-3298 | 24.4 | front | `internal/build.TestLinesAndNames` |  |  |  |
| VR-3299 | 24.4 | front | `internal/build.TestWrongLines`, `std/vare/load.TestLines` |  |  |  |
| VR-3300 | 4.5 | front | `internal/build.TestBelongs` |  |  |  |
| VR-3301 | 23.2 | front | `internal/build.TestSysNames` |  |  |  |
| VR-3302 | 16.1 | front | `cmd/varemara.TestSysrootFlag` |  |  |  |
| VR-3303 | 16.1 | front | `cmd/varemara.TestExecFlag`, `internal/build.TestFindRunner` |  |  |  |
| VR-3304 | 23.1 | c |  |  |  | `internal/build.TestCompilerOfABuild`, `internal/build.TestCrossArgs`, `internal/e2e.TestArm64` |
| VR-3305 | 23.1 | front | `cmd/varemara.TestExecFlag`, `internal/build.TestFindRunner` |  |  |  |
| VR-3306 | 23.5 | c |  |  |  | `internal/build.TestFindRunner`, `internal/e2e.TestArm64` |
| VR-3307 | 23.3 | both |  | `internal/e2e.TestLibraries` | `internal/e2e.TestLibrariesARM64` | `internal/e2e.TestLibraries` |
| VR-3308 | 23.3 | front | `internal/build.TestLibraryMistakes` |  |  |  |
| VR-3309 | 23.3 | both |  | `internal/e2e.TestLibraries`, `internal/e2e.TestLibraryReaches` | `internal/e2e.TestLibrariesARM64` | `internal/e2e.TestLibraries` |
| VR-3310 | 23.3 | both |  | `internal/e2e.TestLibraries` | `internal/e2e.TestLibrariesARM64` | `internal/cgen.TestHeader`, `internal/e2e.TestLibraries` |
| VR-3311 | 23.3 | both |  | `internal/e2e.TestLibraries`, `internal/e2e.TestLibraryReaches` | `internal/e2e.TestLibrariesARM64` | `internal/e2e.TestLibraries` |
| VR-3312 | 23.3 | both |  | `internal/e2e.TestLibraries` | `internal/e2e.TestLibrariesARM64` | `internal/e2e.TestLibraries` |
| VR-3313 | 23.3 | both |  | `internal/e2e.TestLibraries` | `internal/e2e.TestLibrariesARM64` | `internal/e2e.TestLibraries` |
| VR-3314 | 23.3 | front | `cmd/varemara.TestBuildCommandErrors`, `internal/e2e.TestLibraries` |  |  |  |
| VR-3315 | 23.3 | both |  | `internal/e2e.TestLibraries` | `internal/e2e.TestLibrariesARM64` | `internal/e2e.TestLibraries` |
| VR-3316 | 16.1 | front | `cmd/varemara.TestLibraryNamesOfTheCommand` |  |  |  |
| VR-3317 | 22.6 | front | `internal/native/arm64.TestAllGNU`, `internal/native/arm64.TestAllGolden`, `internal/native/arm64.TestAllLLVM`, `internal/native/arm64.TestAllReadBack` |  |  |  |
| VR-3318 | 22.6 | front | `internal/native/arm64.TestErrors` |  |  |  |
| VR-3319 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-3320 | 14.3 | front | `internal/asm.TestAgainstGNUARM64`, `internal/asm.TestAllFormsARM64` |  |  |  |
| VR-3321 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-3322 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-3323 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-3324 | 14.3 | front | `internal/asm.TestAssembleFor`, `internal/asm.TestMistakes` |  |  |  |
| VR-3325 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-3326 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-3327 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-3328 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-3329 | 14.3 | front | `internal/asm.TestAllFormsARM64`, `internal/asm.TestObjects` |  |  |  |
| VR-3330 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-3331 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-3332 | 14.3 | front | `internal/asm.TestMistakes` |  |  |  |
| VR-3333 | 23.2 | front | `internal/build.TestSysNames` |  |  |  |
| VR-3334 | 16.4 | native-arm64 |  |  | `internal/obj.TestELFARM64` |  |
| VR-3335 | 16.4 | native-arm64 |  |  | `internal/build.TestCacheOfTargets`, `internal/e2e.TestRun` |  |
| VR-3336 | 16.4 | native-arm64 |  |  | `internal/native.TestIntegers`, `internal/native/arm64.TestListing` |  |
| VR-3337 | 16.4 | native-arm64 |  |  | `internal/native.TestARM64Convention`, `internal/native/arm64.TestListing` |  |
| VR-3338 | 16.4 | native-arm64 |  |  | `internal/native.TestARM64Frames`, `internal/native/arm64.TestFarJumps`, `internal/native/arm64.TestFrameSizes` |  |
| VR-3339 | 16.4 | native-arm64 |  |  | `internal/native.TestIntegers`, `internal/native/arm64.TestListing` |  |
| VR-3340 | 16.4 | native-arm64 |  |  | `internal/native.TestARM64Errors` |  |
| VR-3341 | 16.4 | native-arm64 |  |  | `internal/build.TestVectorsARM64`, `internal/e2e.TestRun`, `internal/native/arm64.TestListing`, `testdata/run/36.7-literals`, `testdata/run/36.7-round-once` |  |
| VR-3342 | 16.4 | front | `internal/build.TestNativeARM64Refused` |  |  |  |
| VR-3343 | 23.5 | native-arm64 |  |  | `internal/e2e.TestRun`, `internal/e2e.TestVaremaraTests` |  |
| VR-3344 | 16.6 | native |  | `std/runtime.TestPageSizeBehind` | as native |  |
| VR-3345 | 23.5 | front | `internal/build.TestFindRunner` |  |  |  |
| VR-3346 | 16.4 | native-arm64 |  |  | `internal/e2e.TestLibrariesARM64`, `internal/native.TestCompileUnit` |  |
| VR-3347 | 16.4 | native-arm64 |  |  | `internal/native/arm64.TestListingCrypto`, `testdata/run/36.7-crypto` |  |
| VR-3348 | 16.4 | native-arm64 |  |  | `internal/native.TestCPUFeaturesARM64`, `testdata/run/36.7-assumed` |  |
| VR-3349 | 14.3 | front | `internal/asm.TestMistakes`, `internal/asm.TestObjects` |  |  |  |
| VR-3350 | 14.3 | front | `internal/asm.TestObjects` |  |  |  |
| VR-3351 | 25.5 | native-arm64 |  |  | `internal/e2e.TestDebugGDBARM64`, `internal/native/arm64.TestNotes`, `internal/obj/dwarf.TestFramesARM64` |  |
| VR-3352 | 25.5 | native-arm64 |  |  | `internal/obj/dwarf.TestFramesARM64` |  |
| VR-3353 | 16.4 | native-arm64 |  |  | `internal/native/arm64.TestListing`, `testdata/run/36.9-call-keeps`, `testdata/run/40.5-call-kinds`, `testdata/run/40.5-call-many` |  |
| VR-3354 | 22.2 | front | `cmd/reqtrace.TestReport` |  |  |  |
| VR-3355 | 22.2 | front | `cmd/reqtrace.TestReport` |  |  |  |
| VR-3356 | 22.2 | front | `cmd/reqtrace.TestReport` |  |  |  |
| VR-3357 | 22.7 | front | `internal/e2e.TestSmithScript` |  |  |  |
| VR-3358 | 22.7 | front | `internal/e2e.TestScriptsWithoutTheirTools` |  |  |  |
| VR-3359 | 22.9 | native-arm64 |  |  | `internal/build.TestFramesAreTheCodeARM64` |  |
