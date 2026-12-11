// Package routes builds the call graph of a program, collects the tags that
// each function can fail with or grow, and checks route literals against the
// graph. It implements SPEC §8.6 and the commands cant and grows of §16.1.
package routes
