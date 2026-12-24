package c

import "slices"

// Count says how many functions there are, how many of them are shown, and the
// names of those that are taken as written, which count as neither.
func (r *Report) Count() (all, shown int, taken []string) {
	exported := map[string]bool{}
	for i := range r.Functions {
		exported[r.Functions[i].Function.Export] = true
	}
	for i := range r.Functions {
		switch v := &r.Functions[i]; {
		case v.Taken && v.Function.Extern != "" && exported[v.Function.Extern]:
			// The program has its body, under another name.
		case v.Taken && slices.Contains(fixedNames(), v.Function.Extern):
			// Its text is compared with the one of SHAPES-c.md.
		case v.Taken:
			taken = append(taken, v.Function.Extern)
		case v.Shown:
			all, shown = all+1, shown+1
		default:
			all++
		}
	}
	taken = append(taken, r.outside...)
	slices.Sort(taken)
	return all, shown, slices.Compact(taken)
}

// CountTables says how many tables there are, and how many of them are shown.
func (r *Report) CountTables() (all, shown int) {
	for _, t := range r.Tables {
		if all++; t.Shown {
			shown++
		}
	}
	return all, shown
}

// Shown says whether everything is.
func (r *Report) Shown() bool {
	all, shown, _ := r.Count()
	tables, tablesShown := r.CountTables()
	return all == shown && tables == tablesShown && r.Entries == r.EntriesShown && len(r.Problems) == 0
}

// fixedNames are functions without a body in the lowered form that the C file
// has: their text is compared as it is.
func fixedNames() []string {
	return []string{reflectName, installName, "vr_asan_poison", "vr_asan_unpoison", "vr_asan_active"}
}
