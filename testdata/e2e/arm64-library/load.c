/* A loader of one shared library for a program that is linked statically: on a
 * machine without the shared C library of the other processor nothing else can
 * load one. It maps the segments at an address that the system chooses, fills in
 * the places that the linker left to the loader, and calls the start of the
 * library, all before the function main of the program (internal/e2e/lib_test.go).
 *
 * The test writes two tables in assembly: vr_have has the names that the library
 * needs with their addresses in this program, and vr_want a pair for each function
 * that the program takes from the library: where it lies in the library, and the
 * place for its address, which a small function of its name jumps through. */
#include <elf.h>
#include <fcntl.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <unistd.h>

struct name {
	const char *name;
	uint64_t address;
};
struct want {
	uint64_t offset;
	uint64_t address;
};
extern struct name vr_have[]; /* both end with a 0 */
extern struct want vr_want[];

/* What the relocations of the processor do: a name's address, or the place that the
 * library lies at. */
#ifdef __riscv
enum { NAME = R_RISCV_64, NAME_TOO = R_RISCV_64, NAME_OF_A_CALL = R_RISCV_JUMP_SLOT, PLACE = R_RISCV_RELATIVE };
#else
enum { NAME = R_AARCH64_ABS64, NAME_TOO = R_AARCH64_GLOB_DAT, NAME_OF_A_CALL = R_AARCH64_JUMP_SLOT, PLACE = R_AARCH64_RELATIVE };
#endif

static void stop(const char *why, const char *what) {
	fprintf(stderr, "load.c: %s %s\n", why, what);
	exit(99);
}

static uint64_t have(const char *name) {
	for (struct name *n = vr_have; n->name; n++) {
		if (strcmp(n->name, name) == 0) return n->address;
	}
	stop("the program has not", name);
	return 0;
}

__attribute__((constructor(101))) static void load(void) {
	const char *file = getenv("VR_LIBRARY");
	int fd = file ? open(file, O_RDONLY) : -1;
	Elf64_Ehdr e;
	Elf64_Phdr p[16];
	if (fd < 0 || pread(fd, &e, sizeof e, 0) != sizeof e || e.e_type != ET_DYN || e.e_phnum > 16 ||
	    pread(fd, p, e.e_phnum * sizeof *p, (off_t)e.e_phoff) != (ssize_t)(e.e_phnum * sizeof *p)) {
		stop("cannot read", file ? file : "VR_LIBRARY");
	}
	uint64_t size = 0, page = (uint64_t)sysconf(_SC_PAGESIZE);
	for (int i = 0; i < e.e_phnum; i++) {
		if (p[i].p_type == PT_LOAD && p[i].p_vaddr + p[i].p_memsz > size) size = p[i].p_vaddr + p[i].p_memsz;
	}
	char *base = mmap(0, size, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
	if (base == MAP_FAILED) stop("no memory for", file);
	Elf64_Dyn *d = 0;
	for (int i = 0; i < e.e_phnum; i++) {
		if (p[i].p_type == PT_LOAD && pread(fd, base + p[i].p_vaddr, p[i].p_filesz, (off_t)p[i].p_offset) != (ssize_t)p[i].p_filesz) stop("cannot read", file);
		if (p[i].p_type == PT_DYNAMIC) d = (Elf64_Dyn *)(void *)(base + p[i].p_vaddr);
	}
	uint64_t of[40] = {0}; /* the entries of the dynamic section by their numbers */
	for (; d && d->d_tag != DT_NULL; d++) {
		if (d->d_tag > 0 && d->d_tag < 40) of[d->d_tag] = d->d_un.d_val;
	}
	if (of[DT_TEXTREL]) stop("the code would have to be changed in", file);
	const Elf64_Sym *symbols = (const Elf64_Sym *)(void *)(base + of[DT_SYMTAB]);
	const char *names = base + of[DT_STRTAB];
	const struct {
		uint64_t at, size;
	} lists[] = {{of[DT_RELA], of[DT_RELASZ]}, {of[DT_JMPREL], of[DT_PLTRELSZ]}};
	for (int l = 0; l < 2; l++) {
		const Elf64_Rela *r = (const Elf64_Rela *)(void *)(base + lists[l].at);
		for (uint64_t i = 0; i < lists[l].size / sizeof *r; i++) {
			const Elf64_Sym *s = &symbols[ELF64_R_SYM(r[i].r_info)];
			uint64_t value = (uint64_t)base + (uint64_t)r[i].r_addend, type = ELF64_R_TYPE(r[i].r_info);
			if (type == NAME || type == NAME_TOO || type == NAME_OF_A_CALL) {
				value = (uint64_t)r[i].r_addend + (s->st_shndx ? (uint64_t)base + s->st_value : have(names + s->st_name));
			} else if (type != PLACE) {
				stop("a relocation that is not known in", file);
			}
			int writes = 0;
			for (int j = 0; j < e.e_phnum; j++) {
				writes |= p[j].p_type == PT_LOAD && (p[j].p_flags & PF_W) && r[i].r_offset >= p[j].p_vaddr && r[i].r_offset + 8 <= p[j].p_vaddr + p[j].p_memsz;
			}
			if (!writes) stop("a relocation in the code of", file);
			memcpy(base + r[i].r_offset, &value, 8);
		}
	}
	for (struct want *w = vr_want; w->offset; w++) w->address = (uint64_t)base + w->offset;
	for (int i = 0; i < e.e_phnum; i++) {
		if (p[i].p_type != PT_LOAD) continue;
		uint64_t from = p[i].p_vaddr & ~(page - 1);
		int prot = (p[i].p_flags & PF_R ? PROT_READ : 0) | (p[i].p_flags & PF_W ? PROT_WRITE : 0) | (p[i].p_flags & PF_X ? PROT_EXEC : 0);
		if (mprotect(base + from, p[i].p_vaddr + p[i].p_memsz - from, prot) != 0) stop("cannot protect", file);
	}
	close(fd);
	__builtin___clear_cache(base, base + size);
	void (**start)(void) = (void (**)(void))(void *)(base + of[DT_INIT_ARRAY]);
	for (uint64_t i = 0; i < of[DT_INIT_ARRAYSZ] / sizeof *start; i++) start[i]();
}
