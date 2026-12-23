package lowered

import (
	"fmt"
	"maps"
	"slices"

	"github.com/rm4n0s/errors"
)

// said is an error with everything that it knows, in one line.
func said(err error) string {
	appErr, ok := errors.FromError(err)
	if !ok {
		return fmt.Sprint(err)
	}
	s := appErr.Error()
	for _, k := range slices.Sorted(maps.Keys(appErr.Metadata)) {
		s += fmt.Sprintf("; %s %v", k, appErr.Metadata[k])
	}
	return s
}
