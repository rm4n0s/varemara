# The tests of `rm4n0s/errors`, ported

Source: `github.com/rm4n0s/errors` v0.3.2 (`reference/errors`), MIT: `tests/errors_test.go`, `tests/path_test.go`, `tests/crash2`, `examples/challenge/main.go`.

A test is ported when it is about tags, messages, metadata, routes, `HasRoute`, where a route starts for its reader, or the challenge. It keeps its name. A test about something that Varemara does not have is left out, with the reason: SPEC §9.7 lists what is gone from the library, and SPEC §20 how the language differs from it.

| | Tests there | Ported | Left out |
|---|---|---|---|
| `tests/errors_test.go` | 40 | 10 | 30 |
| `tests/path_test.go` | 8 | 4 | 4 |
| `examples/challenge/main.go` | a program | 1 (`TestChallenge`) | |
| `tests/async_test.go` | 19 | 11, in `testdata/vtest/9.6-async-port` | 8 |
| **all** | **67 and a program** | **26** | **42** |

Run them with `go run ./cmd/varemara test testdata/vtest/8.4-errors-port`.

## How a test is ported

- The library makes an error with `errors.New("Tag", "message", "key", value)` in the function that fails. Here that function fails with `fail Tag("message", key: value)`, and a tag is declared by its signature. So every test has a small function to call, next to it in the test file.
- `e.Metadata["userID"]` is `err.Int("userID")`, with the type in the name of the method (SPEC §9.2).
- `e.Route()` is `err.Route()`, a `route`; the tests compare it as a string.
- `e.HasRoute("A->B.Tag")` is `err.HasRoute(A->B.Tag)`, a route written in the source, which the compiler checks against the calls of the program (SPEC §8.6). A route that the program cannot take does not compile, so the cases that ask for one that is not there are written as `route("...")`.
- `e.StackTrace()` is `err.Trace()`. The library has the frames as a list too (`StackFrames`); here they are the lines of the trace.

## Ported

| Test | What changed |
|---|---|
| `TestNew_SetsTagAndMessage` | the tag is compared with the tag of the function, `setsTagAndMessage.SomeTag`, not with a string |
| `TestNew_NoMetadataYieldsEmptyMap` | `len(err.Keys())` |
| `TestNew_WithMetadataPairs` | `err.Int`, `err.String` |
| `TestNew_CapturesCallStack` | the trace has the function that failed. In the library it has the test, which called `errors.New` itself; here the test reads the error, and what it reads starts below it |
| `TestError_StackTrace_ContainsCallerAndLocation` | the same; the file is `errors_test.vare` |
| `TestError_Route_EndsWithTag` | none |
| `TestError_HasRoute_MatchesSubstring` | the two cases of the library hold; one case is added for the difference that SPEC §20 lists: a part of a name is not found (P7) |
| `TestErrorJson_Route_BuildsExpectedString` | the three frames that the test writes down there are three calls here: `Third`, `MyStruct.Second`, `First` |
| `TestErrorJson_Route_SingleFrame` | one call, `Solo` |
| `TestErrorJson_HasRoute` | two calls; the two routes that the error does not have are `route("...")` |
| `TestErrorRoute_Filepath` | the packages `crash2` and `crash2/crash1` are ported with it; "the error is of the library's type" is "there is an error" |
| `TestHasRoute_TrimmedLikeRoute` | none |
| `TestStackFrames_TrimmedLikeRoute` | the two frames are the two lines of the trace |
| `TestRoute_InFunctionThatCreatedTheError` | `fail` leaves the function that makes the error, so no function reads an error that it made. The function calls itself once: the reader is on the route of the error, with the name of the function that failed, and the route is the same `createAndInspect.Local` |
| `TestChallenge` | the program of `examples/challenge`, with a counter in place of the random numbers: the four ways, each with its route and with the line that the example prints |

## Left out

| Test | Why |
|---|---|
| `TestFromError_Success`, `TestFromError_NonErrorType`, `TestFromError_NilError`, `TestFromError_WrappedErrorNotUnwrapped` | `FromError` is gone (SPEC §9.7): `error` is the one type of an error, and nothing wraps it |
| `TestFromJson_CopiesTagAndMessage`, `TestFromJson_SetsOriginalErr`, `TestFromJson_NoOriginalErr`, `TestFromJson_EmptyMetadataIsSkipped`, `TestFromJson_KeepsStackFrames`, `TestFromJson_NoStackFrames`, `TestFromJson_JsonMetadata` | `FromJson` has no counterpart: only `fail` makes an error (SPEC §9.2). An error is written as JSON by `log.Error` (step 11.20); `encoding/json` (step 10.4) does not encode an `error` (`docs/QUESTIONS.md` 47) |
| `TestError_ErrorReturnsMessage` | there is no method `Error`: the message is the field `Message`, which `TestNew_SetsTagAndMessage` reads. The test makes its error as a struct literal, which does not exist here |
| `TestError_UnwrapReturnsOriginalErr`, `TestError_UnwrapNilWhenNoOriginalErr`, `TestError_CompatibleWithStdlibUnwrapChain` | `Unwrap` is gone: an error wraps no other (SPEC §9.7, P6) |
| `TestError_IsMatchesOnTag`, `TestError_IsFailsOnDifferentTag`, `TestError_IsFailsOnNonErrorTarget`, `TestPackageIs_DispatchesToCustomIs` | `Is` and sentinels are gone: tags are compared, `err.Tag == f.NotFound` |
| `TestPackageAs_FindsErrorInChain` | `As` is gone, with wrapping |
| `TestError_StackFrames_AllTrueReturnsFrames`, `TestError_StackFrames_AllFalseNeverExceedsAllTrue` | there is no list of frames and no reading of the whole stack: a route is read as text, always from its reader on (SPEC §9.3). What the trimmed list has is `TestStackFrames_TrimmedLikeRoute` |
| `TestErrorJson_Route_EmptyFrames` | an error without a step does not exist: it has at least the function of its `fail` statement |
| `TestNewErrf_Format` | `NewErrf` is gone: a message is a constant, and data is metadata (SPEC §20, P2) |
| `TestNewErr_SetMessage` | `NewErr` and `SetMessage` are gone: there are no foreign errors to wrap (P6) |
| `TestSetMetadata_MergesWithExisting`, `TestSetMetadata_ChainedCallsKeepAllKeys`, `TestSetMetadata_NilMetadata`, `TestRemoveMetadata_RemovesExistingAndIgnoresMissing`, `TestRemoveMetadata_NilMetadata` | `SetMetadata` and `RemoveMetadata` are gone: an error is not changed after `fail` made it (SPEC §9.7) |
| `TestRoute_ErrorWithoutStack` | a sentinel, an error that no function made, does not exist |
| `TestToJson_CopiesMetadata`, `TestLogValue_ReplaysAsErrorJson` | an error as JSON is what `log.Error` writes (step 11.20), and `log/slog` for the second |
| `TestFormat` | the verbs of `fmt` for an error come with `fmt`, step 11.18 |

## The tests about goroutines

`tests/async_test.go`, 19 tests about a route that goes on in another goroutine (`Async` there, `thread.Start` here), is ported in `testdata/vtest/9.6-async-port` (step 9.6): 11 tests ported, 8 left out, listed in its `PORT.md`.

## Where a rule differs

No ported test failed because Varemara has another rule. The one difference that the tests touch is in SPEC §20: `HasRoute` matches whole names, where the library matches any substring. Both cases of `TestError_HasRoute_MatchesSubstring` hold under either rule.
