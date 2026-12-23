package lower

import (
	"maps"
	"slices"
	"strings"
)

// FileWords returns the words and the signs that a file of the lowered form may
// have, for the test of its document: "|" as a table of Markdown writes it.
func FileWords() []string {
	words := []string{"word 32", "true", "false", "cpufeatures", "var", "file", "init", "shape", "site", "counter", "renamed", "end", "break"}
	words = slices.AppendSeq(words, maps.Keys(typeWords))
	words = slices.AppendSeq(words, maps.Values(unaryWords))
	words = slices.AppendSeq(words, maps.Values(whyWords))
	words = slices.AppendSeq(words, maps.Values(atomicWords))
	for _, r := range roles(&Program{}) {
		words = append(words, r.word)
	}
	for op := Add; op <= MulHigh; op++ {
		words = append(words, strings.ReplaceAll(op.String(), "|", `\|`))
	}
	return append(words, panicNames[1:]...)
}
