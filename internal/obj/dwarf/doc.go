// Package dwarf writes the debug information of a native program in the
// format DWARF, version 5, which the debuggers gdb and lldb and the tools of
// LLVM read (SPEC §25.5). It is written anew from the standard (the DWARF
// Debugging Information Format, version 5, dwarfstd.org, sections 2, 3, 6.2
// and 6.4), and copies nothing.
//
// What it writes is four sections: .debug_abbrev and .debug_info (the program
// and each function with its name, file, line and range of addresses),
// .debug_line (the table of lines) and .debug_frame (how a debugger finds the
// frame of the caller from any address of a function).
//
// The package knows bytes and the format, and nothing of the language: its
// input is a Program, which the native backend makes. Addresses are offsets
// into the section .text, and a Reloc says where the address of that section
// has to be added, by the writer of an executable that knows it or by the
// linker that joins an object file.
package dwarf
