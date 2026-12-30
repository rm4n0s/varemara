package lowered

import (
	"testing"

	"github.com/rm4n0s/errors"
)

func TestCLayout(t *testing.T) {
	p := &Program{Files: []File{{Name: "main.vare", Number: 1}}}
	for _, data := range []string{"{", "{}", `{"Version":1,"Release":false,"Sources":[{"Path":"../a.c","File":1}],"Globals":null,"Other":null}`, `{"Version":1,"Release":false,"Sources":[{"Path":"main/a.c","File":2}],"Globals":null,"Other":null}`} {
		_, err := ReadCLayout(p, []byte(data))
		e, ok := errors.FromError(err)
		if !ok || !e.HasRoute("ReadCLayout.BadCLayout") {
			t.Fatalf("unexpected failure: %v %+v", err, e)
		}
	}
}
