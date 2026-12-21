# The exceptions of strict C

The places where the C that `-strict-c` writes does not keep a rule of SPEC §22.11, each with its reason. `RULES.tsv`, beside this file, has the rules with what checks each; `internal/testutil` reads both (`ParseRules`, `ParseExceptions`), and `TestStrictC` of `internal/e2e` holds the C of every test program to them.

The file has two parts. The first is the list of the functions of the C library that a hosted program calls (SC-11), a line `` - `name` `` for each; a freestanding program calls none. The second has a heading `### E-<number>: <rule>, <where>` for each exception, numbered from 1, where `<where>` is the function of the backend that writes it, or the flag; the reason stands below it. Where the backend writes an exception into the C, the line has the comment `/* E-<number> */`; an exception that is a flag of the C compiler has its comment in the first lines of the file, beside the line that names the flags.

## The functions of the C library

Step 28.5 writes the list.

## The exceptions

None yet: the steps of M28 add each exception with the rule that it is one of.
