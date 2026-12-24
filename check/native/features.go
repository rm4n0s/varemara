package native

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"strings"
)

// featuresName is the name of the function that asks what the processor has. The
// compiler writes it, and the lowered form has no function for it.
const featuresName = "vr_cpu_features"

// featuresText is the block `cpu` of SHAPES-native.md: the bytes of an instruction,
// two spaces at least, and what it is.
//
//go:embed features.txt
var featuresText string

// featuresCode returns the bytes of featuresText.
func featuresCode() []byte {
	var code []byte
	for line := range strings.Lines(featuresText) {
		b, _, _ := strings.Cut(line, "  ")
		inst, err := hex.DecodeString(strings.ReplaceAll(b, " ", ""))
		if err != nil {
			panic(err) // the text is a constant, and TestFeatures reads it
		}
		code = append(code, inst...)
	}
	return code
}

// wrongFeatures compares the code of that function, when the file has it.
func wrongFeatures(img *Image) []string {
	s := img.File.Symbol(featuresName)
	if s == nil {
		return nil
	}
	if code, _ := s.Bytes(); !bytes.Equal(code, featuresCode()) {
		return []string{featuresName + " has other code than SHAPES-native.md gives it"}
	}
	return nil
}
