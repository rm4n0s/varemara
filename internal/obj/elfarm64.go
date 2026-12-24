package obj

// What an executable for arm64 has differently (SPEC §23.1): a kernel for this
// processor may have pages of 4, 16 or 64 KB, and a segment must start on one of
// any of them. So the segments lie on pages of 64 KB in memory. In the file they
// follow each other as closely as before, since the system takes a place of the
// file that lies as far behind the start of a page as the address does.

// emAArch64 is the number of the processor in the format.
const emAArch64 = 183

// largestPage is the largest page of arm64.
const largestPage = 1 << 16

// page returns what the address of a segment and its place in the file are equal
// modulo: the largest page of the processor.
func (m Machine) page() uint64 {
	if m == ARM64 {
		return largestPage
	}
	return PageSize
}

// forARM64 gives the sections up to .data their places.
func (l *Layout) forARM64() {
	l.start[Text], l.file[Text] = PageSize, PageSize
	for s := ROData; s <= Data; s++ {
		l.file[s] = roundUp(l.file[s-1]+l.size[s-1], 64)
		l.start[s] = roundUp(l.start[s-1]+l.size[s-1], largestPage) + l.file[s]%largestPage
	}
}
