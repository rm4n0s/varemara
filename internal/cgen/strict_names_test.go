package cgen_test

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
)

// TestStrictThreads: the file threads.c of strict C has the functions that the
// program calls and no other.
// covers: VR-2082
func TestStrictThreads(t *testing.T) {
	all := []string{"vr_thread_start", "vr_sizeof_mutex", "vr_sizeof_cond"}
	tests := []struct {
		name  string
		calls []string
		want  []string // the functions that the file defines
	}{
		{"all", all, []string{"vr_thread_entry", "vr_thread_start", "vr_sizeof_mutex", "vr_sizeof_cond"}},
		{"a mutex", all[1:2], all[1:2]},
		{"a thread", all[:1], []string{"vr_thread_entry", "vr_thread_start"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &lower.Program{Funcs: []*lower.Func{{Symbol: "main_main"}}}
			for _, name := range tt.calls {
				p.Funcs = append(p.Funcs, &lower.Func{Symbol: "runtime_x", Extern: name})
			}
			text := cgen.StrictThreads(p)
			if len(tt.calls) == len(all) && text != cgen.Threads {
				t.Errorf("a program that calls them all has another file:\n%s", text)
			}
			var got []string
			for _, line := range strings.Split(text, "\n") {
				if head, _, ok := strings.Cut(line, "("); ok && strings.HasSuffix(line, ") {") && line[0] != ' ' {
					got = append(got, strings.TrimPrefix(head[strings.LastIndex(head, " ")+1:], "*"))
				}
			}
			if strings.Join(got, " ") != strings.Join(tt.want, " ") {
				t.Errorf("the file defines %v, want %v", got, tt.want)
			}
			for _, name := range all {
				if want := strings.Contains(strings.Join(tt.calls, " "), name); strings.Contains(text, name) != want {
					t.Errorf("the file names %s: %v, want %v", name, !want, want)
				}
			}
			if strings.Count(text, "/*") != strings.Count(text, "*/") {
				t.Errorf("a comment is cut:\n%s", text)
			}
		})
	}
}
