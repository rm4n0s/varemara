# `os`, ported

Source: Go 1.27.3, `reference/go/src/os` (`file.go`, `file_posix.go`, `file_unix.go`, `types.go`, `types_unix.go`, `stat.go`, `stat_unix.go`, `stat_linux.go`, `dir.go`, `dir_unix.go`, `dirent_linux.go`, `getwd.go`, `path.go`, `path_unix.go`, `removeall_at.go`, `root.go`, `root_unix.go`, `root_openat.go`, `root_nonwindows.go`, `statat.go`, `statat_unix.go`, `tempfile.go`, `env.go`, `proc.go`, `error.go`, `exec.go`, `exec_posix.go`, `exec_unix.go`, `pipe2_unix.go`; for Windows `file_windows.go`, `path_windows.go`, `types_windows.go`, `stat_windows.go`, `dir_windows.go`, `sys_windows.go`, `executable_windows.go`, `root_windows.go`; and the tests `os_test.go`, `read_test.go`, `tempfile_test.go`, `path_test.go`, `removeall_test.go`, `env_test.go`, `error_test.go`, `stat_test.go`, `getwd_unix_test.go`, `root_test.go`, `root_unix_test.go`), the files of `reference/go/src/internal/syscall/unix` that say which call of the system each `*at` function is (`at.go`, `at_fstatat.go`, `fchmodat_linux.go`, `nofollow_posix.go`), and the table of error texts of `reference/go/src/syscall/zerrors_linux_amd64.go`; BSD 3-Clause, see `third_party/go/LICENSE`.

The package is the files of the operating system: a `File` with its reads, writes and seeks, the functions that take a name (`Open`, `Stat`, `Mkdir`, `Rename`, `Remove`, `ReadDir`, `ReadFile`, `WriteFile`, `MkdirAll`, `RemoveAll`, `CreateTemp`, `MkdirTemp`), the directory of the process, its environment, its arguments, its number and `Exit`. A part of Go's package is here: the part of step 11.15 and those of step 19.10 (`DirFS`, `CopyFS`, `Symlink`, `Readlink`), of step 19.11 (processes: `StartProcess`, `Process`, `ProcessState`, `Signal`, `Pipe`, and `Setenv`, `Unsetenv`, `Clearenv`) and of step 19.14 (owners, times, hard links, `File.Chdir`, `Hostname`, `Executable`, the directories of the user, `Expand`). `Root` and the calls that take a directory (`*at`) are those of step 41.10 (`docs/QUESTIONS.md` 65 and 446 to 452). Deadlines come with milestone M20.

Below the package Go has `syscall` and `internal/poll`. Here it is the layer to the system of the runtime (`std/runtime/file_hosted.vare`, SPEC §16.6), whose functions return a result and an error number. On the C library they call the functions of the same names; a file is opened in blocking mode, and a read or a write blocks its thread.

`go run ./cmd/portcheck os` prints nothing for this package.

The files have Go's names (ending in `.vare`) where one file of Go became one file here; `file.vare` has `file.go`, `file_posix.go` and `file_unix.go`, `types.vare` has `types.go`, `types_unix.go` and `stat_linux.go`, `stat.vare` has `stat.go` and `stat_unix.go`, `dir.vare` has `dir.go`, `dir_unix.go` and `dirent_linux.go`, `path.vare` has `path.go` and `path_unix.go`, `removeall_at.vare` has `removeall_at.go` (and `splitPath` of `path_unix.go`), `root.vare` has `root.go` and the methods of `root_unix.go` and `root_openat.go` that Go calls `rootChmod`, `rootMkdir`, and so on, `root_unix.vare` has `root_unix.go` (the functions of the system that those use) and `root_nonwindows.go`, `root_openat.vare` has `root_openat.go` (the way through a path, `doInRoot`), `statat.vare` has `statat.go` and `statat_unix.go`, `signals_linux.vare` has the signals of `syscall` for Linux, with the numbers of the runtime, and `zerrors_linux.vare` their texts; the texts of the errors are in `std/internal/errno`. Go's comments are kept.

## Changed

**A `File` is a value, and holds no memory.** Go's `*File` points to a value that the collector frees, which closes the descriptor. Here a `File` is a few words (the descriptor, whether it is open, the name, the append flag, whether it is a pipe), returned by value from `Open`, `Create`, `OpenFile`, `CreateTemp` and `NewFile`; its methods are called on the variable that holds it, and `&f` is what an interface of `io` takes. It is closed with `Close` and only with `Close`. The zero value holds no descriptor and is what a nil `*File` is in Go: every method fails with `Invalid` on it. A copy of the variable is a second holder of the same descriptor, which knows nothing of a `Close` through the first. `Stdin`, `Stdout` and `Stderr` are pointers to three variables of the package, as in Go.

**`File.Name` is a view** of the string that the file was opened with, which must live as long as the name is used. Go's string is kept alive by the collector. For `CreateTemp` the name is new memory (below).

**`FileInfo`, `DirEntry` and `FileMode` are the types of `io/fs`**, as in Go, and the first two are values there (`std/io/fs/PORT.md` says why), so that `Stat` needs no memory. `FileInfo.Name` is a view: of the name that `Stat` or `Lstat` was given (its last element), of the name of the `File`, or of the entry's name. `FileInfo.Sys` is nil: there is no `syscall.Stat_t`. `SameFile` compares what `FileInfo.FileID` returns.

**Go's errors are tags, each of the function that fails** (below), and what `PathError`, `LinkError` and `SyscallError` hold is metadata.

**A read returns its bytes or fails** (SPEC §9.1, `std/io/PORT.md`). `File.ReadAt` returns fewer bytes than `len(b)` when the file ends inside them, without an error, and fails with `EOF` only when there is no byte at the offset; Go returns the bytes and `io.EOF` together. `File.Write` and `File.WriteAt` return the count or fail (Go returns `n` beside the error), and every error of the two has the metadata `written`: the number of bytes of this call that the system took before the failure, so that a program that tries again sends no byte twice. It is 0 for a `File` that is closed or was never opened, for `AppendMode` and for `NegativeOffset`. `WriteString` passes the error on. It is the name that the errors of a connection of `net` have, so `net.Buffers.WriteTo` takes out of its buffers what a file took.

**The signatures**, Go's beside what is here (a function that is not in the table has Go's signature, or Go's with `cant` in place of the `error` result, as SPEC §17.1 says):

| Go | Here | Why |
|---|---|---|
| `func Open(name string) (*File, error)` | `func Open(name string) File cant` | a `File` is a value; the tags are the ones of `OpenFile` |
| `func Create(name string) (*File, error)` | `func Create(name string) File cant` | the same |
| `func OpenFile(name string, flag int, perm FileMode) (*File, error)` | `func OpenFile(name string, flag int, perm FileMode) File cant NotExist, Exist, Permission, Invalid, Failed` | the same |
| `func NewFile(fd uintptr, name string) *File` | `func NewFile(fd uintptr, name string) File` | the zero `File` for a descriptor that is not valid, where Go returns nil. It does not ask the system about the descriptor (Go asks whether it is non-blocking) |
| `func (f *File) ReadDir(n int) ([]DirEntry, error)` | `func (f *File) ReadDir(n int, a mem.Allocator = context.allocator) []DirEntry cant EOF, Closed, Invalid, Failed` | new memory |
| `func ReadDir(name string) ([]DirEntry, error)` | `func ReadDir(name string, a mem.Allocator = context.allocator) []DirEntry cant` | new memory |
| `func ReadFile(name string) ([]byte, error)` | `func ReadFile(name string, a mem.Allocator = context.allocator) []byte cant` | new memory |
| `func Getwd() (dir string, err error)` | `func Getwd(a mem.Allocator = context.allocator) (dir string) cant NotExist, Failed` | new memory |
| `func Environ() []string` | `func Environ(a mem.Allocator = context.allocator) []string` | new memory: the list; its strings are views |
| `func CreateTemp(dir, pattern string) (*File, error)` | `func CreateTemp(dir, pattern string, a mem.Allocator = context.allocator) File cant PatternHasSeparator` | the name of the file is new memory, which the `File` does not own |
| `func MkdirTemp(dir, pattern string) (string, error)` | `func MkdirTemp(dir, pattern string, a mem.Allocator = context.allocator) string cant PatternHasSeparator` | new memory |
| `func SameFile(fi1, fi2 FileInfo) bool` | the same | both values are of this package, so Go's check of the type is gone |
| `func DirFS(dir string) fs.FS` | `func DirFS(dir string) DirTree` | a value that holds `dir`, in place of an interface that would need memory; it satisfies `fs.FS`, `fs.StatFS`, `fs.ReadFileFS`, `fs.ReadDirFS` and `fs.ReadLinkFS` |
| `func Pipe() (r *File, w *File, err error)` | `func Pipe() (r, w File) cant Failed` | a `File` is a value |
| `func StartProcess(name string, argv []string, attr *ProcAttr) (*Process, error)` | `func StartProcess(name string, argv []string, attr *ProcAttr) Process cant NotExist, Permission, Invalid, Failed` | a `Process` is a value |
| `func FindProcess(pid int) (*Process, error)` | `func FindProcess(pid int) Process` | on Unix it always succeeds |
| `func (p *Process) Wait() (*ProcessState, error)` | `func (p *Process) Wait() ProcessState cant Released, Failed` | a value; the zero value is what nil is in Go |
| `func (p *Process) Release() error` | `func (p *Process) Release()` | it does not fail on Unix |
| `func (p *ProcessState) String() string` | `func (p ProcessState) String(a mem.Allocator = context.allocator) string` | new memory |
| `type Signal interface { String() string; Signal() }` | `type Signal int` | the number of the signal, which is `syscall.Signal` in Go |
| `func Getgroups() ([]int, error)` | `func Getgroups(a mem.Allocator = context.allocator) []int cant Failed` | new memory |
| `func Hostname() (name string, err error)` | `func Hostname(a mem.Allocator = context.allocator) (name string) cant Failed` | new memory |
| `func Executable() (string, error)` | `func Executable(a mem.Allocator = context.allocator) string cant` | new memory; the tags of `Readlink` |
| `func UserHomeDir() (string, error)` | `func UserHomeDir() string cant NotDefined` | a view of the environment |
| `func UserCacheDir() (string, error)`, `UserConfigDir` | `func UserCacheDir(a mem.Allocator = context.allocator) string cant NotDefined, Relative`, `UserConfigDir` | new memory; on macOS, uses `~/Library/Caches` and `~/Library/Application Support` as Go does |
| `func Expand(s string, mapping func(string) string) string`, `func ExpandEnv(s string) string` | the same with `a` | a new string, also when nothing was replaced |
| `func Setenv(key, value string) error` | `func Setenv(key, value string) cant Invalid` | |
| `func Unsetenv(key string) error` | `func Unsetenv(key string)` | it does not fail on Unix |
| `func Readlink(name string) (string, error)` | `func Readlink(name string, a mem.Allocator = context.allocator) string cant NotExist, Permission, Invalid, Failed` | new memory |
| `var Args []string` | `var Args = runtimeArgs()` | filled before `main` from what the runtime has; its strings are views of the arguments of the process |

Other differences:

- *`DirEntry.Info` asks the system at every call* (Go's value keeps the answer of the first). The entry has the name of its directory in the block of the list, so a list is good when the `File` and its name are gone.
- *`DirTree.Open` fails with tags of its own*, whose `path` is the name that it was given; for the other methods of a `DirTree` the errors are those of `ReadFile`, `ReadDir`, `Stat`, `Lstat` and `Readlink`, whose `path` has the directory in front. Go takes it off.
- *The file that `DirTree.Open` returns is no `*File`* but a file of `io/fs` with `Read`, `ReadAt`, `Seek`, `ReadDir`, `Stat` and `Close`, whose `Close` gives its memory back.
- *`CopyFS` joins the directory and the slash-separated path* as `filepathlite.Localize` gives it, since the separator of the system is the slash. What it cannot copy (a path that is not local, a file of another kind) it notes in the function of the walk and fails with after the walk, since the tags of that function would be ones that no program can name.
- *`File.ReadDir` with `n <= 0` reads the whole directory into one block* (the list, then the names), and with `n > 0` returns at most `n` entries and moves the directory back to the entry after the last one it returned (`lseek` to the entry's `d_off`), where Go keeps what it read in a buffer of the `File`. A `File` so stays without memory. On macOS no entry says where the next one is: there the `File` keeps what is left in a page of the system (`dirrest_darwin.vare`), made by the first `ReadDir` that leaves something over, and `Close` gives it back. The order is the one of the system; the function `ReadDir` sorts by name.
- *An entry whose type the system does not say* (`DT_UNKNOWN`) is asked for with `lstat`, as in Go; an entry that vanished between the two calls is skipped, as in Go.
- *WASI holds a directory listing in the runtime heap* from the first read until the descriptor is closed or rewound. Removing a returned entry leaves the position of subsequent entries intact. The next read after rewind takes a fresh listing.
- *`Getwd` has the walk up the tree* (`getwd.go`): when the system says that the path is too long (`ENAMETOOLONG` or the layer's `ERANGE`), it opens `..`, `../..` and so on, finds in each the name of the directory below by comparing the device and the number of the file of each entry (asked with `fstatat` below the open directory), and puts `/name` in front of the path. It stops when its path to the parent reaches 1024 bytes, which is 340 levels, as Go does (the failure is `Failed` with `ENAMETOOLONG`). Go keeps the answer in a variable of the package, to try it first the next time (`getwdCache`); this port keeps nothing. Go's two tests of it (`getwd_unix_test.go`) are ported, and `TestGetwdLongPath` asks the failure.
- *`RemoveAll` is the version with `openat` and `unlinkat`* (`removeall_at.go`): it removes the path if it can (`unlink`, then `rmdir`, as `Remove` does), else opens the directory that holds it and goes down with `openat`, one name at a time, so that no path of the system is longer than a name; a link is removed and never followed. It differs from Go in two things. (1) Go's `removeAllFrom` calls itself for each directory; here the calls are the frames of a dynamic array (`rmFrame`: the descriptor, the names read, the first error), so the depth of a tree is memory of the heap and no stack of the program. The limit is the one of Go: a descriptor stays open at each level while the entries of that directory are removed, so a tree is as deep as the process may have descriptors open (`RLIMIT_NOFILE`, 1024 as a rule; `TestRemoveAllDeepTree` removes one of 700 levels and a path of 4200 bytes). (2) Its failures are its own tags (`Exist`, `Permission`, `Invalid`, `Failed`), with the metadata `op` ("remove", "open", "unlinkat", "openfdat" or "readdirnames", Go's), `path` (Go's `PathError.Path`: the path that was given, with the names below it) and `errno`; the tags of `Remove`, `OpenFile` and `Lstat` that step 11.15 passed on are gone. A path that ends in `.` is `Invalid` as in Go. A path that ends in `..` is not removed under a shorter name, as step 11.15 did and Go does not: `RemoveAll("x/y/..")` removes what is in `x` (`y` too) and fails with `Exist` (`ENOTEMPTY`) for the directory `..` that it cannot remove; Go's test of it joins the path with `filepath.Join`, which cleans it (`TestRemoveAllDotDot`; `TestRemoveAllDotDotRaw` asks Go's behaviour for the path as it stands). The names are read by `readNames`, which is Go's `Readdirnames` (1024 at a time or some more: it gives all names of the last read of the system, where Go's `File` keeps the ones above 1024 for the next call, since macOS has no way back to an entry; `.` and `..` left out); it asks nothing about the entries, so a file system that does not say the type of an entry (`DT_UNKNOWN`) costs no `lstat`.
- *`MkdirAll` handles the errors of the calls that it tries*, and an error is a block of `context.allocator` until it is freed: it allocates and frees such blocks when a step fails and goes on (a directory that exists, a file that is gone).
- *`Rename` carries the two names* as the metadata `old` and `new` (Go's `LinkError`), and fails with `Exist` when the new name is a directory, as Go does.
- *`Close` of a descriptor that a signal interrupted* succeeds: on Linux the descriptor is closed. Go's `internal/poll` does the same.
- *The environment is read where the system put it*, behind the arguments, until the first `Setenv`, `Unsetenv` or `Clearenv`: from then on it is a list of this package with a lock. Go copies it into a map at the first use. `Getenv` and `LookupEnv` return views, so the text of a variable stays when another value replaces it: a program that sets variables without end grows. Code in C does not see what `Setenv` sets (in Go neither, without cgo).
- *A `Process` has no handle* (`pidfd_open`), which Go uses on Linux where it can. `Wait` waits for the end without taking it (`waitid` with `WNOWAIT`), marks the process as done, and takes it: no `Signal` goes to a number that belongs to another process by then. This is Go's way for systems without handles.
- *`ProcessState.Signal`* is not in Go, where a program gets the number from `Sys().(syscall.WaitStatus)`; `Terminate` is `syscall.SIGTERM`.
- *`StartProcess` starts the new process with `clone(CLONE_VM | CLONE_VFORK)`* on system calls, where the new process does nothing but a list of system calls (a directory, the descriptors, the signals, `execve`), and with `posix_spawn` on the C library. In both an error of the new process comes back from the call. The metadata of a failure is `op` ("fork/exec"), `path`, `errno`, `text`.
- *A write to a pipe that nobody reads* fails with `Failed` (`EPIPE`), for the files of `Pipe`. The signal `SIGPIPE` is held back during the write and taken away after it. For every other descriptor the signal does what it does in any program: it ends it. Go ends the program only for the descriptors 1 and 2.
- *A name with a zero byte* fails with `Invalid` before the system is asked, as Go's `syscall.BytePtrFromString` does; a name of 4096 bytes or more fails with `Failed` and the error number `ENAMETOOLONG`, since the name is copied to a buffer on the stack to get its final zero.
- *`open` gets the flag `O_CLOEXEC`* always, as in Go, and never `O_NONBLOCK`: there is no poller, a read blocks its thread.
- *The random part of a temporary name* is from a SplitMix64 generator over the number of the process, a counter and an address of the stack; Go takes `runtime_rand`.


**The numbers of the signals** (step 41.6): Go has them in `syscall`, which is not ported (SPEC §17). They are constants of `os` of the type `os.Signal` beside `Interrupt`, `Kill` and `Terminate`, with the names and the values that `syscall` has for Linux: `SIGABRT`, `SIGALRM`, `SIGBUS`, `SIGCHLD`, `SIGCLD`, `SIGCONT`, `SIGFPE`, `SIGHUP`, `SIGILL`, `SIGINT`, `SIGIO`, `SIGIOT`, `SIGKILL`, `SIGPIPE`, `SIGPOLL`, `SIGPROF`, `SIGPWR`, `SIGQUIT`, `SIGSEGV`, `SIGSTKFLT`, `SIGSTOP`, `SIGSYS`, `SIGTERM`, `SIGTRAP`, `SIGTSTP`, `SIGTTIN`, `SIGTTOU`, `SIGUNUSED`, `SIGURG`, `SIGUSR1`, `SIGUSR2`, `SIGVTALRM`, `SIGWINCH`, `SIGXCPU`, `SIGXFSZ`. A program sends one with `Process.Signal(os.SIGUSR1)` and asks for it with `os/signal`. The other systems have other numbers, and their steps write them (the file that has them is `exec.vare` for now). `Signal.String` gives the text of `syscall.Signal.String`, as before. They are named in no row of Go's table of `os`, which has none of them, so `portcheck` counts nothing for them.

## Root (step 41.10)

`Root` is Go 1.24's way to keep a program inside one directory: a `Root` holds the descriptor of the directory, and every name that a method takes is walked one element at a time, each opened below the one before (`openat` with `O_NOFOLLOW`), a link followed by hand and counted, so that no element of a name can lead out of the directory. `root_openat.vare` is `root_openat.go` line by line: `doInRoot`, `splitPathInRoot`, the limits (255 steps and 8 restarts caused by `..`, 8 links), the restart from the root when a `..` or a link changes what was walked, the handling of a name that ends in a slash. The 26 names of Go are all here: `OpenRoot`, `OpenInRoot` and the methods `Chmod`, `Chown`, `Chtimes`, `Close`, `Create`, `FS`, `Lchown`, `Link`, `Lstat`, `Mkdir`, `MkdirAll`, `Name`, `Open`, `OpenFile`, `OpenRoot`, `ReadFile`, `Readlink`, `Remove`, `RemoveAll`, `Rename`, `Stat`, `Symlink`, `WriteFile`.

| Go | Here | Why |
|---|---|---|
| `func OpenRoot(name string) (*Root, error)` | `func OpenRoot(name string, a mem.Allocator = context.allocator) Root cant NotExist, Permission, Invalid, Failed grows Opened` | a `Root` is a value, as a `File` is (`docs/QUESTIONS.md` 65); it owns a copy of the name, in memory of `a` |
| `func OpenInRoot(dir, name string) (*File, error)` | `func OpenInRoot(dir, name string) File cant` | the failures are those of `OpenRoot` and `Root.OpenFile`; the Root is closed before it returns |
| `func (r *Root) Open(name string) (*File, error)`, `Create`, `OpenFile` | `... File cant`, `OpenFile` with `cant NotExist, Exist, Permission, Invalid, PathEscapes, Closed, Failed grows Opened` | |
| `func (r *Root) OpenRoot(name string) (*Root, error)` | `func (r *Root) OpenRoot(name string, a mem.Allocator = context.allocator) Root cant NotExist, Permission, Invalid, PathEscapes, Closed, Failed grows Opened` | the name of the new `Root` is new memory |
| `Chmod`, `Chown`, `Lchown`, `Chtimes` | `cant NotExist, Permission, Invalid, PathEscapes, Closed, Failed grows Changed` | |
| `Mkdir`, `MkdirAll`, `Link`, `Symlink`, `Rename`, `Remove` | the same with `Exist`; `grows Created`, `Created`, `Linked`, `Linked`, `Renamed`, `Removed` | |
| `RemoveAll` | `cant Permission, Invalid, PathEscapes, Closed, Failed grows Removed` | `NotExist` is no failure of it (as in Go), and `ENOTEMPTY`, which only a file that appears while the directory is removed gives, is `Failed` |
| `Stat`, `Lstat`, `Readlink` | `cant NotExist, Permission, Invalid, PathEscapes, Closed, Failed`; `Readlink(name, a)` has new memory | |
| `func (r *Root) ReadFile(name string) ([]byte, error)`, `WriteFile` | `ReadFile(name, a) []byte cant`, `WriteFile cant` | |
| `func (r *Root) FS() fs.FS` | `func (r *Root) FS() RootTree` | the type of Go's result has no name outside the package; here it has, as `DirTree` has |
| `func (r *Root) Name() string`, `Close() error` | `Name() string`, `Close() cant Invalid grows Shut` | |

**What a `Root` owns, and `Close`.** A `Root` is a value that owns its descriptor and a copy of its name (memory of the allocator that `OpenRoot` was given). `Close` ends it: the descriptor is closed and the name freed, by the last of the methods that run when some do (Go counts them too: `incref` and `decref` under a mutex, and the descriptor is closed when `closed` is set and none runs). A second `Close` does nothing, as in Go; the `Close` of a `Root` that was never opened (the zero value) is `Invalid`, and every other method of it is `Closed`. After `Close`, `Name` is "" (Go says it is safe to call: the name here is memory that goes). A `Root` must not be copied after it was opened: the copy would close the descriptor again. Go closes the descriptor in a finalizer; there is none here, and a `Root` that is not closed holds its descriptor until the program ends. A `Root` is safe for several threads (`TestRootConcurrentClose`, `TestRootSwapDirectory`).

**The names of what a `Root` opens are the names that the program gave.** In Go `Root.OpenFile` names its file `joinPath(root.Name(), name)`, and `FileInfo.Name` is the last element of what was given. A `File` here holds its name as a view (`File.Name`), and a joined name is new memory with no owner, so `File.Name` is the string that was given to the method (`TestRootName`, `TestRootRenameAfterOpen`), and an outcome has it as `name`. The errors say `path` as the program gave it, or the part of it that failed for the failures that happen inside (below).

**Errors.** Go's `errPathEscapes` is the tag `PathEscapes` ("path escapes from parent") of the method that met it, with `op` and `path`. The error numbers pick the other tags as for the functions of the package; the `PathError` of Go has the ops `openat`, `statat`, `mkdirat`, `chmodat`, `chownat`, `lchownat`, `chtimesat`, `readlinkat`, `removeat`, `RemoveAll`, `symlinkat`, and the `LinkError` (`renameat`, `linkat`) the metadata `old` and `new`; they are the `op` here. The errors that Go makes with `errors.New` are `Invalid` ("empty path", "unsupported file mode" for a `perm` with bits above 0o777, with the metadata `text`) and, for a name with a zero byte, `Invalid` with the error number `EINVAL` (Go's `BytePtrFromString`). `ENOTDIR` for an `OpenRoot` of a file is `Failed` ("not a directory" in Go). A method of a `Root` that was closed is `Closed` with `op` and `path`. The `PathError` that the callbacks of `MkdirAll` make (`openat`, `mkdirat`) has the path of the element that failed, joined from the parts that were walked; for the others `path` is the name that was given.

**What is not Go's.** `Root.logOpen`/`logStat` (`testlog`) and the finalizer are left out. Go's `errSymlink` carries the text of a link; here the callbacks return the number `rootErrSymlink` and leave the text in the `rootWalk` of the call, which copies it (the parts of the path that continues are views of it, and a link may be found eight times) and frees the copies at the end. Go's `doInRoot` is generic in the result of its callback; here a callback returns an error number and the method keeps the result in a variable that the callback uses. `rootCleanPath` and `isDirectoryLink` are for Windows. The call that Linux has no flag for, `fchmodat` without following links, is `fchmodat2` and, where the kernel has none (before 6.6), the open of the file as a path and a `chmod` of `/proc/self/fd/N`, as Go's `unix.Fchmodat` does (`runtime.Fchmodat` of the layer); on the C library it is the C library's, and a link that is the last element is `EOPNOTSUPP`, which `chmodat` never sees since it asks first whether the last element is a link (the race that Go documents: the element may become a link in between, and then the link is changed and nothing outside the root is).

**The layer** (`std/runtime/file_hosted.vare`, `os_sys_linux.vare`, `os_libc.vare`) has the eleven calls, each with the descriptor of an open directory first (`runtime.AtCwd`, -100, for the directory of the process): `Openat`, `Mkdirat`, `Unlinkat` (with `dir` it removes a directory), `Renameat`, `Fstatat` (`statx`), `Readlinkat`, `Symlinkat`, `Linkat` (a link that is the last element is not followed), `Fchmodat`, `Fchownat` and `Utimensat` (the last three with `follow`). `layer_test.vare` calls each in the layer of the build: the system calls for the native backend, the C library for the builds through C and for `-layer libc`.

**Memory.** `OpenRoot` allocates the name (one block of `a`, freed by `Close`). A walk allocates the parts of the path (`splitPathInRoot`), the copies of the links that it followed (at most 8), and the joined path of a failure that happened inside, all of `context.allocator` and freed before the method returns. `RootTree.Open(name, a)` allocates the file and its name, as `DirTree.Open` does. `Root.Name` does not allocate: the string is the one that the `Root` owns. No descriptor stays open when a method returns, whether it worked or not (`TestRootDescriptors` counts the descriptors of the process in `/proc/self/fd`).

## Windows

`file_windows.vare` has what the package has of its own on Windows, `file_nonwindows.vare` the same functions for the other systems, taken out of `file.vare`, `path.vare`, `error.vare` and `removeall_at.vare`; `signals_windows.vare` has the signals and their texts. The places where Go asks for `runtime.GOOS` ask for the constant `windows` of those files. What the calls of the system do is in the layer (`std/runtime/file_libc_windows.vare`, and `fileat_libc_windows.vare` for the `*at` functions), ported after Go's `syscall`, `internal/syscall/windows` and `internal/poll`; it gives `os` the same functions as on Unix, so the files `root.vare`, `root_openat.vare`, `root_unix.vare`, `removeall_at.vare`, `dir.vare` and `stat.vare` are for both.

What differs from Unix, as in Go:

- The separators are `\` and `/`, the list separator is `;`, `DevNull` is `NUL`. `TempDir` is `%TMP%`, `%TEMP%`, `%USERPROFILE%` or the directory of Windows, the order in which `GetTempPath` looks; Go calls that function, and here the string is a view of the environment. `UserHomeDir`, `UserCacheDir` and `UserConfigDir` are `%USERPROFILE%`, `%LocalAppData%` and `%AppData%`.
- A mode has the one bit that Windows has: a file without `0200` may only be read. `Chmod` of a link is one of the link. `Chown`, `Lchown` and `File.Chown` fail with `EWINDOWS`.
- Which error number is `NotExist`, `Exist` or `Permission` is Go's `Errno.Is` for Windows: `ERROR_PATH_NOT_FOUND` is `NotExist` as well, `ERROR_DIR_NOT_EMPTY` and `ERROR_FILE_EXISTS` are `Exist`. The text is what `FormatMessage` says, in English when the system has it (`std/internal/errno/errno_windows.vare`).
- The path of a method of a `Root` is cleaned by the system before it is walked (`rootCleanPath`), and one with a `?` is refused.
- `Hostname` is the DNS name of the computer, `Executable` what `GetModuleFileName` says.

The arguments of the program are split from the command line in the way of Go's `commandLineToArgv` (`runtime.NextArg`, in `env_libc_windows.vare`). For the names of variables capital letters and small ones are the same: `Setenv("Path", ...)` sets the variable `PATH`; the letters of ASCII are compared here and other ones by the system (`CompareStringOrdinal`). A name may start with an equals sign: `=C:` is the current directory of a disk. `Environ` gives those too, as Go's does.

Processes (`exec_windows.vare`, and `process_libc_windows.vare` of the runtime, after `os/exec_windows.go` and `syscall/exec_windows.go`):

- The arguments become one line with Go's `EscapeArg`, and a program is looked for relative to `Dir`, as in Go. A process gets its three streams and no other file: `Files` with a fourth is `Failed` with `EWINDOWS`, as Go's `StartProcess` says. The process inherits its streams alone (`PROC_THREAD_ATTRIBUTE_HANDLE_LIST`), so two threads can start processes at once.
- `ProcessState.ExitCode` is all 32 bits of the exit code, `Signal` is 0, and `String` writes a code from 65536 on as a hexadecimal number.
- `Process.Signal` knows `Kill`, which ends the process with the exit code 1, and 0, which asks whether it runs; every other signal is `Failed` with `EWINDOWS`.
- A program without an extension is not completed here but in `os/exec`, as in Go.

What differs from Go on Windows:

- `File.ReadDir` with `n > 0` asks the system for no more entries than are wanted (`runtime.DirRoom`), since Windows gives an entry of an open directory once and a `File` has no buffer; Go keeps the rest in one.
- `Seek(0, 0)` on a directory uses a new enumeration handle opened relative to the original one. Under Wine a restart on the same handle can miss files added after the first read. The next rewind or close releases the enumeration handle. `TestReadDirRewind` checks repeated rewinds and `TestReadDirRewindAccess` checks that an attributes-only handle cannot acquire listing rights.
- `RemoveAll` is the version with descriptors of directories (`removeall_at.go`), which Go has for Windows too.
- `UserCacheDir` and `UserConfigDir` fail with `Relative` for a relative path, as on Unix. Go does not look.

Under Wine 11.23 a few things differ from Windows, and the tests that meet them ask `internal/testsys.Wine` and leave the case out, each with its reason beside it: a rename over a link leaves the link half there, a file cannot be renamed over a link to a directory, the target `/` of a link is on the current drive, and a link whose target is too long says that the file exists.

## Left out

| What | Why |
|---|---|
| `ErrInvalid`, `ErrPermission`, `ErrExist`, `ErrNotExist`, `ErrClosed` | they are tags of the functions (below) |
| `PathError`, `LinkError`, `LinkError.Error`, `LinkError.Unwrap`, `SyscallError`, `SyscallError.Error`, `SyscallError.Timeout`, `SyscallError.Unwrap`, `NewSyscallError` | what they hold is the metadata of an error: `op`, `path` (or `old` and `new`), `errno`, `text` |
| `ErrNoDeadline`, `ErrDeadlineExceeded`, `IsTimeout`, `File.SetDeadline`, `File.SetReadDeadline`, `File.SetWriteDeadline` | deadlines need descriptors that can be waited for: milestone M20 (step 20.1 has cancelling, 20.2 the waiting). A file of a disk has no deadline in Go either. The tag `DeadlineExceeded` comes with them |
| `File.ReadFrom`, `File.WriteTo` | in Go they are the copies inside the kernel (`copy_file_range`, `splice`, `sendfile`), which `io.Copy` finds; `io.Copy` copies through its buffer here. No step has them yet |
| `File.SyscallConn` | it returns a `syscall.RawConn`; `Fd` gives the descriptor |
| `File.Readdir`, `File.Readdirnames` | Go's older forms of `File.ReadDir`, which gives the names and, through `Info`, what `Readdir` gives |
| `ErrProcessDone` | the tag `Done` of `Process.Signal` |
| `Process.WithHandle`, `ErrNoHandle` | a `Process` has no handle |
| `ProcessState.Sys`, `ProcessState.SysUsage`, and the field `Sys` of `ProcAttr` | they are types of `syscall`. `ProcessState.Signal`, `UserTime` and `SystemTime` say what programs ask for most |

## Errors and their tags

A function of Go's package returns a `*PathError` (or a `*LinkError`, a `*SyscallError`) around an error number of the system, and `errors.Is` matches it with one of five variables. Here every failing function has its own tags, and the error number decides which:

| Go | Here | Metadata |
|---|---|---|
| `ErrNotExist` (`ENOENT`) | the tag `NotExist`, "no such file or directory" | `op`, `path`, `errno`, `text` |
| `ErrExist` (`EEXIST`, `ENOTEMPTY`) | the tag `Exist`, "file exists" | the same |
| `ErrPermission` (`EACCES`, `EPERM`) | the tag `Permission`, "permission denied" | the same |
| `ErrInvalid` | the tag `Invalid`, "invalid argument": a method on a `File` that holds no descriptor (Go's nil `*File`), and a name with a zero byte | `op`, and `path` for a name |
| `ErrClosed` | the tag `Closed`, "file already closed", of every method of a `File` and of a `Root` | `op`, `path` |
| `errPathEscapes` | the tag `PathEscapes`, "path escapes from parent", of every method of a `Root` that takes a name | `op`, `path` |
| every other error number in a `PathError` | the tag `Failed`, "system error" | `op`, `path`, `errno`, `text` |
| `io.EOF` | the tag `EOF` of `File.Read`, `File.ReadAt` and `File.ReadDir`; the first is `io.Reader`'s (`err.Tag == io.Reader.Read.EOF`), the second `io.ReaderAt`'s | none |
| the `PathError` "negative offset" of `ReadAt` and `WriteAt` | the tag `NegativeOffset` of `File.ReadAt` and `File.WriteAt` | `op`, `path`, `off` |
| `errWriteAtInAppendMode` | the tag `AppendMode` of `File.WriteAt` | `op`, `path` |
| `errPatternHasSeparator` | the tag `PatternHasSeparator` of `CreateTemp` and `MkdirTemp` | `op` ("createtemp", "mkdirtemp"), `path` (the pattern) |
| `LinkError` of `Rename` | the tags of `Rename` | `op` ("rename"), `old`, `new`, `errno`, `text` |
| `IsExist`, `IsNotExist`, `IsPermission` | the same functions: true for the tag of that name of any function (they compare `err.Tag.Name`) | |

The functions and their tags (141 in all):

| Function | Tags |
|---|---|
| `OpenFile` (and through it `Open`, `Create`, `CreateTemp`, `ReadFile`, `WriteFile`, `ReadDir`) | `NotExist`, `Exist`, `Permission`, `Invalid`, `Failed` |
| `Mkdir`, `Rename`, `Remove`, `Symlink` | `NotExist`, `Exist`, `Permission`, `Invalid`, `Failed` |
| `Stat`, `Lstat`, `Chdir`, `Chmod`, `Truncate`, `Readlink` | `NotExist`, `Permission`, `Invalid`, `Failed` |
| `File.Read`, `File.ReadDir` | `EOF`, `Closed`, `Invalid`, `Failed` |
| `File.ReadAt` | `EOF`, `Closed`, `Invalid`, `NegativeOffset`, `Failed` |
| `File.Write` (each with the metadata `written`), `File.Seek`, `File.Close`, `File.Sync`, `File.Truncate`, `File.Chmod`, `File.Stat` | `Closed`, `Invalid`, `Failed` |
| `File.WriteAt` (each with the metadata `written`) | `Closed`, `Invalid`, `NegativeOffset`, `AppendMode`, `Failed` |
| `Chown`, `Lchown`, `Chtimes` | `NotExist`, `Permission`, `Invalid`, `Failed` |
| `Link` | `NotExist`, `Exist`, `Permission`, `Invalid`, `Failed` (`old` and `new` as for `Rename`) |
| `File.Chown`, `File.Chdir` | `Closed`, `Invalid`, `Failed` |
| `Hostname` | `Failed` (`op` is "uname"), and the tags of `Open` and `File.Read` for `/proc/sys/kernel/hostname`, which is read when the name is cut off at 64 bytes |
| `Getgroups` | `Failed` (`op` is "getgroups") |
| `UserHomeDir` | `NotDefined` |
| `UserCacheDir`, `UserConfigDir` | `NotDefined`, `Relative` (`path`) |
| `Pipe` | `Failed` (`op` is "pipe2") |
| `StartProcess` | `NotExist`, `Permission`, `Invalid` (a zero byte), `Failed` |
| `Process.Wait` | `Released` (after `Release`, and the zero value), `Failed` |
| `Process.Signal` | `Done`, `Released`, `Permission`, `Failed` |
| `Setenv` | `Invalid` (`op` is "setenv", and `key`) |
| `Getwd` | `NotExist` (the directory of the process was removed), `Failed` (the system and the walk through `..` could not say the path: `ENAMETOOLONG`) |
| `MkdirAll` | `Failed` (the path is a file that is no directory: `ENOTDIR`), and the tags of `Mkdir` passed on |
| `RemoveAll` | `Invalid` (the path ends in `.`, or has a zero byte), `Exist` (`ENOTEMPTY`), `Permission`, `Failed`; `op` is "remove", "open", "unlinkat", "openfdat" or "readdirnames", and `path` the path of the file that could not be removed |
| `OpenRoot` | `NotExist`, `Permission`, `Invalid` (a zero byte), `Failed` (also `ENOTDIR`: the name is no directory) |
| `Root.OpenFile` | `NotExist`, `Exist`, `Permission`, `Invalid` (a zero byte, an empty path, a mode above 0o777), `PathEscapes`, `Closed`, `Failed` |
| `Root.Mkdir`, `Root.MkdirAll`, `Root.Remove`, `Root.Rename`, `Root.Link`, `Root.Symlink` | the same: `NotExist`, `Exist`, `Permission`, `Invalid`, `PathEscapes`, `Closed`, `Failed` (`Rename`, `Link` and `Symlink` have `old` and `new`) |
| `Root.OpenRoot`, `Root.Chmod`, `Root.Chown`, `Root.Lchown`, `Root.Chtimes`, `Root.Stat`, `Root.Lstat`, `Root.Readlink` | `NotExist`, `Permission`, `Invalid`, `PathEscapes`, `Closed`, `Failed` |
| `Root.RemoveAll` | `Permission`, `Invalid` (a name that ends in `.`, and the others), `PathEscapes`, `Closed`, `Failed` |
| `Root.Close` | `Invalid` (the zero `Root`) |
| `Root.ReadFile`, `Root.WriteFile`, `Root.Open`, `Root.Create`, `OpenInRoot` | the tags of the functions that they call |
| `RootTree.Open`, `ReadDir`, `ReadFile`, `ReadLink`, `Stat`, `Lstat` | `Invalid` (a name that is no `fs.ValidPath`), and the tags of the methods of `Root` that they call |
| `CreateTemp`, `MkdirTemp` | `PatternHasSeparator`, and the tags of `OpenFile` or of `Mkdir` and `Stat` passed on |
| `DirTree.Open` | `NotExist`, `Permission`, `Invalid` (a name that is no `fs.ValidPath`, or an empty directory), and the rest of `OpenFile` passed on |
| `DirTree.ReadFile`, `ReadDir`, `Stat`, `Lstat`, `ReadLink` | `Invalid` (a name that is no `fs.ValidPath`, or an empty directory), and the tags of the functions that they call |
| `CopyFS` | `InvalidPath` (a path that the walk has and `filepathlite.Localize` refuses, "invalid path"; `op` "copyfs", `path`), `Invalid` (a file that is no directory, no regular file and no link), and the tags of `fs.WalkDir`, `OpenFile`, `MkdirAll`, `Symlink` and `io.Copy` passed on |

`errno` is the number of Linux (`err.Int("errno")`), and `text` what Go's `syscall.Errno.Error` says for it ("no such file or directory", "is a directory", "not a directory", …), from Go's table. The message of an error is the constant text of its tag: a message of Go such as "open /x: no such file or directory" is the metadata `op`, the metadata `path` and the message.

`Remove` asks `unlink` and then `rmdir`, as Go does, and reports the error of `rmdir` unless that one is `ENOTDIR`.

## Memory

A `File`, a `FileInfo` and a `DirEntry` hold no memory of their own.

- `ReadFile(name, a)` allocates: the contents are one block of `a`, which the caller frees with `free(data, a)`. The contents of an empty file are no block. Nothing stays allocated when it fails.
- `ReadDir(name, a)` and `File.ReadDir(n, a)` allocate: the list, the names of its entries and the one of the directory are one block of `a`, which the caller frees with `free(entries, a)`. Nothing is allocated when they fail or the list is empty. The names, and what `DirEntry.Info` returns as the name, are gone with the list.
- `Getwd(a)` allocates the string, which the caller frees with `strings.Free(dir, a)`.
- `Environ(a)` allocates the list, which the caller frees with `free(list, a)`; the strings in it are views of the environment of the process.
- `CreateTemp(dir, pattern, a)` allocates the name of the file, which is what `File.Name` returns; the caller frees it with `strings.Free(f.Name(), a)` when the file and its name are no longer used. Nothing stays allocated when it fails.
- `MkdirTemp(dir, pattern, a)` allocates the name, which the caller frees with `strings.Free(name, a)`.
- `Readlink(name, a)` and `DirTree.ReadLink(name, a)` allocate the string, which the caller frees with `strings.Free(target, a)`.
- `DirTree.Open(name, a)` allocates the file and its name, two blocks of `a`, which its `Close` gives back. `DirFS` does not allocate.
- `DirEntry.Info` joins the directory and the name in memory of `context.allocator`, which it frees before it returns.
- `MkdirAll` and `RemoveAll` allocate nothing that stays: `RemoveAll` keeps the frames of the walk (one for each directory that it is in) in a dynamic array of `context.allocator`, reads a directory in parts of 1024 names into memory of the same (the text of the names and the list of them), and frees each before it goes on; the path of a failure is a copy of the same, freed with the others; `MkdirAll` frees the errors that it handles.
- `OpenRoot(name, a)` and `Root.OpenRoot(name, a)` allocate the name of the `Root`, which `Root.Close` gives back; `Root.Readlink(name, a)` allocates the string, freed with `strings.Free(target, a)`; `Root.ReadFile(name, a)` the contents; `RootTree.Open(name, a)` the file and its name. `Root.Name` does not allocate (the string is the one that the Root owns). See "Root" above.
- `File.Name` does not allocate: the string is a view of the name that the file was opened with.
- `Getenv` does not allocate: the string is a view of the environment of the process.
- `LookupEnv` does not allocate: the same view.
- `ProcessState.String(a)` allocates the string, which the caller frees with `strings.Free(s, a)`. `Signal.String` does not allocate anything that a caller frees: a name is a constant, and the text of a number without one, "signal 34", is written with `context.temp`.
- `StartProcess` allocates from `context.allocator` what the new process reads (the arguments and the environment with their zero bytes), and frees it before it returns. A `Process` and a `ProcessState` hold no memory.
- `Setenv` allocates the text of the variable, and the first of `Setenv`, `Unsetenv` and `Clearenv` the list, from the heap. They belong to the program until it ends.
- `Hostname(a)`, `Executable(a)`, `UserCacheDir(a)`, `UserConfigDir(a)`, `Expand(s, mapping, a)` and `ExpandEnv(s, a)` allocate the string, which the caller frees with `strings.Free`. `Getgroups(a)` allocates the list, freed with `free(list, a)`.
- `UserHomeDir` does not allocate: the string is a view of the environment, or on Android, when `HOME` is not set, the constant "/sdcard", as in Go.
- `TempDir` does not allocate: the string is a view of the environment, or the constant "/tmp" ("/data/local/tmp" on Android, as in Go; an app has a directory of its own, which it names in `TMPDIR`).
- An error is a block of `context.allocator`, with its metadata (the path is copied into it), freed with its variable.

A path is copied to a buffer of 4096 bytes on the stack to get its final zero byte; a directory is read through a buffer of 8192 bytes on the stack.

## Outcomes

A tree that records (SPEC §10.4) gets a leaf for what the package did to files and directories (SPEC §17.5). A leaf grows behind the call of the layer that succeeded; a call that fails grows nothing. A value is the name of a file as the program gave it (`File.Name` for the methods of a `File`), a number or a mode, never what was read or written. A function that only calls others is a step in the routes of their leaves: `Open`, `Create`, `ReadFile`, `WriteFile`, `ReadDir`, `MkdirAll`, `MkdirTemp`, `CreateTemp`, `CopyFS`, the methods of `DirTree`. So `ReadFile` of a file that has something in it grows `ReadFile->Open->OpenFile.Opened`, `ReadFile->File.Read.Read` and `ReadFile->ReadFile.func1->File.Close.Shut` (the close is deferred in a function literal, which is a step).

The standard input, output and error output are files like any other: a write to `os.Stdout`, by `fmt.Println` too, is `File.Write.Written` with the name `/dev/stdout`. The builtins `print` and `println` are of the runtime and grow nothing.

**The name of a `File` must live while the file is used** (above, "Changed"): a tree that records copies it at each read, write and close. **So must the name that `StartProcess` was given**, while the `Process` is waited for, killed or signalled: its `path` is a view of that name. It is `""` for a `Process` of `FindProcess` and for one that a program wrote.

**`Kill` does its work in an unexported function**, `kill`, which stops the recording below itself: it is a step in the routes of the errors of `Kill`, `Process.Kill->Process.kill->Process.Signal.Done`, whose tags are those of `Signal` as before.

**`RemoveAll` grows one leaf.** It does its work in an unexported function, `removeAllPath`, which sets `context.fate` to nil in its own scope and so stops the recording below itself (it opens, reads and removes through the layer alone). `RemoveAll` grows the one leaf after it. `Root.RemoveAll` does the same in the callback of `doInRoot`, a function literal that has its own context.

**`Root.MkdirAll` grows `Created` for each directory it made**, after the walk (the callbacks of `doInRoot` grow nothing: they only count). The methods of `Root` that only call others (`Open`, `Create`, `ReadFile`, `WriteFile`, `OpenInRoot`, `RootTree`'s) grow nothing themselves: the leaf is of the method that they call, `Root.Open->Root.OpenFile.Opened`.

**Free the tree behind what reaches the system.** A call that is deferred before `defer tree.Free()` runs after it, with the tree still in the context: `defer os.RemoveAll(dir)` above `tree := destiny.NewTree()` grows on a freed tree. Make the tree and defer its `Free` first (SPEC §10.2).

### Outcomes

| Function | Outcome | Values |
|---|---|---|
| `OpenFile` | `Opened` | `name`; `flag`: the flags `O_...` of the program |
| `File.Read`, `File.ReadAt` | `Read` | `name`; `bytes`: how many were read. An empty read, and one that finds only the end, have no leaf |
| `File.Write`, `File.WriteAt` | `Written` | `name`; `bytes`: how many were written. An empty write has no leaf |
| `File.Close` | `Shut` | `name`. Not `Closed`, which is the tag of the error of a second `Close`, and a name stands after `cant` or after `grows` (SPEC §10.1) |
| `File.Sync` | `Synced` | `name` |
| `File.Truncate`, `Truncate` | `Truncated` | `name`; `size`: the new size |
| `Mkdir` | `Created` | `name` |
| `Remove` | `Removed` | `name` |
| `RemoveAll` | `Removed` | `name`; `entries`: the files and directories that are gone, one leaf for all of them. Nothing removed, no leaf |
| `Rename` | `Renamed` | `from`, `to` |
| `Symlink`, `Link` | `Linked` | `from`: what the link names (`oldname`); `to`: the link that was made (`newname`) |
| `Chmod`, `File.Chmod` | `Changed` | `name`; `mode`: the `FileMode` that the program gave |
| `Chown`, `Lchown`, `File.Chown` | `Changed` | `name`; `uid`, `gid`: as the program gave them, -1 for one that stays |
| `Chtimes` | `Changed` | `name`. Two zero times change nothing and have no leaf |
| `Chdir`, `File.Chdir` | `Changed` | `name`: the directory |
| `File.ReadDir` | `Listed` | `name` of the directory; `entries`: how many this call returned. A call with `n > 0` that finds the end fails and has no leaf |
| `OpenRoot`, `Root.OpenRoot` | `Opened` | `name`: the directory as the program gave it; `flag`: 0 |
| `Root.OpenFile` | `Opened` | `name` as the program gave it (not joined to the name of the `Root`); `flag`: the flags `O_...` of the program. `Root.Open`, `Root.Create`, `Root.ReadFile`, `Root.WriteFile` and `OpenInRoot` grow it through it |
| `Root.Close` | `Shut` | `name`: the name of the `Root`. The second `Close` has no leaf |
| `Root.Mkdir` | `Created` | `name` |
| `Root.MkdirAll` | `Created` | `name` as the program gave it, one leaf for each directory that was made; none for a directory that was there |
| `Root.Remove` | `Removed` | `name` |
| `Root.RemoveAll` | `Removed` | `name`; `entries`: the files and directories that are gone, one leaf for all of them. Nothing removed, no leaf |
| `Root.Rename` | `Renamed` | `from`, `to` |
| `Root.Symlink`, `Root.Link` | `Linked` | `from`: what the link names (`oldname`); `to`: the link that was made (`newname`) |
| `Root.Chmod` | `Changed` | `name`; `mode`: the `FileMode` that the program gave |
| `Root.Chown`, `Root.Lchown` | `Changed` | `name`; `uid`, `gid`: as the program gave them, -1 for one that stays |
| `Root.Chtimes` | `Changed` | `name`. Two zero times change nothing and have no leaf |
| `Pipe` | `Opened` | none: the two ends have no names of the program's (`File.Name` says "\|0" and "\|1") |
| `StartProcess` | `Started` | `path`: the name of the program as it was given; `args`: the number of the arguments, `argv[0]` included, never their text |
| `Process.Wait` | `Exited` | `path`; `code`: the exit code, -1 for a process that a signal ended |
| `Process.Kill` | `Killed` | `path`. One leaf: no `Signaled` beside it |
| `Process.Signal` | `Signaled` | `path`; `signal`: the number. The signal 0 sends nothing and has no leaf |

### Grows nothing

| Function | Calls | Why |
|---|---|---|
| `Stat`, `Lstat` | `runtime.FileStatAt` | it reads the program's own state: what the system says of a file |
| `Root.Stat`, `Root.Lstat` | `runtime.Fstatat` | the same, below the directory of the `Root` |
| `Root.Readlink` | `runtime.Readlinkat` | it reads the program's own state: what a link says |
| `File.Stat` | `runtime.FileStatOf` | the same |
| `Readlink` | `runtime.Readlink` | it reads the program's own state: what a link says |
| `Getwd` | `runtime.FileStatAt`, `runtime.Getcwd`, `runtime.Openat`, `runtime.DirRead`, `runtime.Fstatat` | it reads the program's own state |
| `Environ`, `LookupEnv` | `runtime.NumEnv`, `runtime.Env` | it reads the program's own state: the environment |
| `Getpid`, `Getppid` | `runtime.Getpid`, `runtime.Getppid` | it reads the program's own state |
| `Getuid`, `Geteuid`, `Getgid`, `Getegid`, `Getgroups` | the functions of those names | it reads the program's own state |
| `Getpagesize` | `runtime.PageSize` | it reads the program's own state |
| `Hostname` | `runtime.Hostname` | it reads the program's own state. A name that is cut off is read from a file, which is on the tree as any file |
| `File.Seek` | `runtime.FileSeek` | it moves the position of the open file, which is state of the program: nothing outside changes |
| `Exit` | `runtime.Exit` | the program ends there: nothing can read a leaf afterwards |

## SIMD

Nothing in this package is a loop over bytes or numbers that vectors would help: the work is done by the system. Go has no assembly for the package. The functions of step 41.10 were looked at one by one:

- `splitPathInRoot` (`root_openat.vare`) has a byte loop over the name that is walked, twice: once to count the separators, once to cut the name into parts (a part is a view; the loop stops at each slash). What it looks for is the next `/`, a search that `strings.IndexByte` has in its vector form (`internal/bytealg`). **No vector version was written**, after a measurement (a throwaway test, not kept, of a million calls of the function and a hundred thousand of `runtime.Openat` of a name that is not there, in a directory on a tmpfs, on the machine of this step): `splitPathInRoot` of `a/b/c/d/e/f/g/h` takes 1003 ns with the native backend and 173 ns through gcc `-release`; of `../ROOT/x` 548 ns and 78 ns; of a name of 130 bytes with one slash 3049 ns and 448 ns. Those times include the block of parts that each call takes from the heap and gives back (the measurement did not separate it from the loops). One `openat` takes 3795 ns natively and 3691 ns through C, and a walk makes one for each part: a path of 8 parts costs about 30000 ns of system calls beside the 1000 of the cut, 3 in 100, so a vector search that is twice as fast for the long name and no faster for the short parts (which are 1 to 8 bytes: the call of `IndexByte` would cost more than the loop) cannot change what a program sees. A change would have to be measured against that; it is listed here for M25's list and left as it is.
- `rootCpath` and `cpath` copy a name to a buffer to put the zero behind it and look for a zero byte on the way (a bounded loop of at most 4095 bytes, over names that are almost always shorter than 40). Go does the same in `BytePtrFromString`, which calls `IndexByte` first; the existing note of this file (`cpath` becomes `bytealg.IndexByte` if a measurement says so) stands, and the measurement of `cpath` (101 ns natively and 12 ns through C for a name of 15 bytes, beside the 3795 ns of the system call that follows) says it does not.
- `equalParts` compares two lists of strings, a few elements each. `joinParts` joins parts for an error only.
- `Getwd` compares the device and the number of each entry of a directory with one value (a call of `fstatat` for each entry, which is the cost), and `RemoveAll` goes down by names (a call of the system for each). No loop of them has work that vectors would help.

## Tests

On Android a program of `adb shell` may make no hard links and may not read the directories above `/data/local/tmp`: the tests of `Link` and the walk of `Getwd` through `..` ask for that there (`hasLink` and `readsParents`, `system_android_test.vare`), as Go's leave the links out (`testenv.HasLink`). So three tags cannot have a test there, `Link.Linked`, `Root.Link.Linked` and `UserHomeDir.NotDefined`, and the package is tested with `-no-ledger`.

238 tests on Unix and 253 on Windows, including the route and outcome tests. Seven are in the package `os_test` (below). Step 41.10 added 74 tests, of which 53 are Go's (below) and 21 are written for Varemara (below). The 19 tests in `varemara_outcomes_test.vare` are original. Each records, does one thing and asks the tree for the outcome by its route and its values, and three check what grows nothing (a call that fails, of the files and of the processes, and what only reads). Go's tests of this part are ported with their names; the tests of what is left out are not here. Go's tests take a directory from `t.TempDir` and many run in parallel; here each test makes its directory with `MkdirTemp` and removes it with `RemoveAll`. Where Go's tests read a directory of the system (`/etc`, `/usr/bin`) or Go's source, the tests make a directory with known files. The tests of `Permission` need a user that is not root.

In an emulator (`VAREMARA_EMULATOR`, SPEC §23.5) `TestStartProcessTags`, `TestFailedProcessCallsGrowNothing` and the last check of `TestSignalWithoutName` do nothing: it does not say that a program cannot be started, and has its own numbers for the signals above 31. `TestFileNumbers` does nothing where the emulator of Android translates the program (`android-translator`): the shell got the signal SIGBUS in 4 of 6 runs, and never on the processor of the device.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `os_test.go` | 96 | 69 | 27: `TestMain`; `Readdir` and `Readdirnames` (`TestFileReaddirnames`, `TestFileReaddir`, `TestReaddirnamesOneAtATime`, `TestReaddirNValues`, `TestReaddirStatFailures`, `TestReaddirOfFile`, `TestDirSeek`, `TestReaddirSmallSeek`); processes and pipes (`TestKillFindProcess`, `TestPipeThreads`, `TestFileIOCloseRace`, `TestPipeIOCloseRace`, `TestPipeCloseRace`, `TestStatStdin`, `TestLargeWriteToConsole`); `TestFileChdirTestlog` (Go's cache of tests) and `TestProgWideChdir` (threads); `TestSameFile`, `TestStatDirModeExec`, `TestFilePermissions`, `TestRemoveReadOnlyFile` and `TestRenameCaseDifference` (for Windows, or for a file of the system); `TestWriteAtConcurrent`, `TestRemoveAllRace` (threads are a later milestone for this package's tests); `TestRandomLen`, `TestReadFileContents` (they need `/dev/urandom` read in parts and Go's `testing/iotest`) |
| `read_test.go` | 5 | 5 | |
| `tempfile_test.go` | 6 | 6 | |
| `path_test.go` | 4 | 3 | `TestMkdirAllAtSlash` (it needs root) |
| `removeall_test.go` | 12 | 11 | `TestRemoveAllNoFcntl` (it runs the test binary under `strace` to count the calls of `fcntl`) |
| `env_test.go` | 6 | 6 | |
| `env_unix_test.go` | 2 | 2: `TestSetenvUnixEinval` is `TestSetenvInvalid` | |
| `executable_test.go` | 2 | 2: `TestExecutable` looks at the program of the tests without starting it again, and `TestExecutableDeleted` is a part of the program `testdata/run/19.14-leftovers` | |
| `os_unix_test.go` | 10 | 3, the ones of `Chown` as one test | directories that change while they are read, descriptors that do not block, `splitPath`, and the mode of a directory under a mask |
| `exec_test.go`, `exec_unix_test.go` | 6 | 6 | `TestProcessLiteral` sends the signal 0, as there is no `os/signal` |
| `pipe_test.go` | 10 | 2: `TestEPIPE`, `TestPipeEOF` | `TestStdPipe` (Go's rule for 1 and 2), and the ones with a file that two threads use or close at once, and with descriptors that do not block |
| `error_test.go` | 7 | 4 | `TestIsPermission`, `TestPathErrorUnwrap`, `TestErrorIsMethods` (they test Go's error types) |
| `stat_test.go` | 6 | 5 | `TestStatConsole` (the devices `CONIN$` and `CONOUT$` of Windows, which a program without a console does not have). The three with links are `TestSymlinkStats` |
| `getwd_unix_test.go` | 2 | 2 | |
| `root_test.go` | 61 | 42 | 19 are left out, 17 of them as one group: the 17 `TestRootMulti...` (`TestRootMultiOpen`, `Chmod`, `Chtimes`, `Create`, `Link`, `Lstat`, `Mkdir`, `MkdirAllShallow`, `MkdirAllDeep`, `OpenFile`, `ReadFile`, `Readlink`, `Remove`, `RemoveAll`, `Rename`, `Stat`, `WriteFile`: one generator, `runRootMultiTest`, that makes every combination of kinds of file, link and path ending, about 1200 lines of Go that need `iter`, `net` and the comparison of the same operation done with and without a `Root`; `TestRootConsistency...` (ported) ask the same of the 21 shapes of names of Go's table, and `TestRootEscapes` and `TestRootEscapeEveryMethod` of 56 hostile names). `TestRootNoLstat` needs `os.SetStatHook` of Go's `export_test.go`, which has no counterpart here (the hook is Go's way to see that `Lstat` is not called; `lstatat` is the only call that a `Root` makes to stat, and `TestRootDescriptors` and the outcomes show nothing else). `TestRootRaceRenameDir` is replaced by `TestRootSwapDirectory`, which swaps the directory of the path with a link by renames while a thread reads. 42 are ported: the 28 of the table, `TestRootConcurrentClose` and the 13 `TestRootConsistency...` |
| `root_unix_test.go` | 4 | 4 | the two of `Chown` and `Lchown` and their two `TestRootConsistency...` |
| `file_test.go`, `copy_test.go`, `exec_windows_test.go`, `fifo_test.go`, `pidfd_linux_test.go`, `rawconn_test.go`, `readfrom_*_test.go`, `writeto_linux_test.go`, `timeout_*_test.go`, `os_windows_test.go`, `root_windows_test.go` | | | the copies inside the kernel, `SyscallConn`, deadlines: what is left out |
| `example_test.go` | 23 examples | | example tests are not ported; the program `testdata/run/11.15-os`, written for this repository, uses the same functions |

Go's nine benchmarks of `os_test.go` and the ones of `env_test.go` and `removeall_test.go` wait for the benchmarks of the tool.

The tests of links and of `DirFS` are in `dirfs_test.vare`. The ones of `os_test.go` that call `fstest.TestFS` (`TestDirFS`, `TestCopyFS`, `TestCopyFSWithSymlinks`) are of the package `os_test`, since `testing/fstest` imports `os`: they are in `os_x_test.vare`. `TestDirFS` is in two halves with Go's name: the errors of `Open` in `dirfs_test.vare`, the call of `fstest.TestFS` in `os_x_test.vare`.

Added by step 41.10, 21 tests of Varemara's own (the others of the step are Go's, with the changes named above): `root_escape_test.vare` (`TestRootEscapes` of 56 hostile names, each with the tag that its failure must have, `TestRootEscapeEveryMethod`, `TestRootLimits`, `TestRootGoneDirectory`, `TestRootDescriptors`, `TestRootSwapDirectory`), `root_tags_test.vare` (every tag of every method of a `Root`, by its route: `TestRootTags`, `TestRootTagsOpenRoot`, `TestRootTagsGone`, `TestRootTreeTags`), `layer_test.vare` (`TestLayerAt` and `TestLayerAtCwd`: the eleven calls of the layer), `removeall_deep_test.vare` (`TestRemoveAllDeepTree`, `TestRemoveAllDeepCount`, `TestRemoveAllDeepErrorPath`, `TestRemoveAllManyEntries`, `TestRemoveAllFailedAndLink`, `TestGetwdLongPath`), `varemara_outcomes_test.vare` (`TestRootOutcomes`), `removeall_test.vare` (`TestRemoveAllDotDotRaw`) and `root_test.vare` (`TestRootRoutes`). The tests that make a tree of 700 levels or of 2100 take under a second.

Added by step 50.2: `TestReadNames` in `removeall_deep_test.vare` (the names of a directory of 700 files, read in parts of four sizes: each comes once).

Added, 25 tests (before step 41.10): `os_test.vare` has `TestWriteWritten` (a pipe whose reader leaves in the middle of a write) and `TestWriteNothingWritten` (step 53.5); `left_test.vare` has `TestIDs` and `TestLeftTags` (step 19.14); `exec_test.vare` has `TestPipeFails`, `TestFileNumbers`, `TestEnvOfProcess` and `TestStartProcessTags` (step 19.11), and `TestSignalWithoutName` and `TestKeyWithEquals`; `dirfs_test.vare` has `TestCopyFSTags` and `TestLinkTags` (step 19.10), and `TestCopyFSOutside`; `stat_test.vare` has `TestDirEntryInfo` (step 19.10) and `TestModTime` (step 11.17); `tags_test.vare` has eight (`TestClosedFile`, `TestBadDescriptor`, `TestEndOfFile`, `TestReadDirInParts`, `TestInvalidName`, `TestPathErrors`, `TestPermission`, `TestGetwdErrors`), which with the ported tests assert every tag of the package by its route, as `varemara test` asks; `memory_test.vare` has `TestMemory` (what each function allocates and that freeing it leaves nothing) and `TestNoMemory` (the functions that must not allocate, counted with `mem.NewFailing(-1)`; `MkdirAll` is called there on a directory that exists, since it allocates the errors that it handles on the way). The tests run under the tracking allocator: no leak.

Added by the review of the library (M30), 2 tests: `root_test.vare` has `TestRootReadDirWithoutSearch` (a directory that may be read and not searched: the error of the entry, as in Go) and `tags_test.vare` `TestDirEntryNumber` (a file with the number 0 is an entry).

For Windows, `exec_windows_test.vare` (`TestStartProcessWindows`, `TestKillWindows`, `TestExitCodeWindows`, `TestReleaseWindows`, `TestStartProcessFails`, `TestProgramName` and `TestEscapeArg`), `args_windows_test.vare` (`TestCmdArgs`, with the cases of Go's test and of `testCommandLineArgs`, and `TestVariablesWindows`), and `file_windows_test.vare`: `TestChownWindows`, `TestSplitPathWindows` (the cases of Go's `TestSplitPath`), `TestReadDirParts`, `TestPositions`, `TestVolumeRelativeSymlink` (after `TestStatRelativeSymlink`), `TestRemoveReadOnly` and `TestRootQuestionMark`. The tests that count descriptors count the handles of the process there (`GetProcessHandleCount`), and under Wine, which does not say how many they are, look at the number of the next one. Of `os_windows_test.go` the tests of junctions and mount points (they start `mklink`), of long paths by themselves, of the console and of `syscall` are not here.

Two programs: `testdata/run/11.15-os` prints what a session with files gives (create, write, read, seek, stat, rename, a directory with its entries, the errors with their metadata, the environment, the arguments) and is compared with the same program in Go, line by line; `testdata/run/11.15-exit` ends with `os.Exit(3)` after a line of output, and its deferred call does not run.

### iOS

The app's HOME and TMPDIR locate its sandbox. Cache and config follow Darwin under HOME/Library. Without HOME, UserHomeDir falls back to / as in Go. The simulator tests raise their own soft descriptor limit to exercise deep removal. Tests requiring a child process cannot run on iOS even if the simulator exposes /bin/sh.

Starting a process with at most three file descriptors uses fixed
descriptor and shuffle arrays on the stack. Larger tables remain
allocated until ProcessStart returns.
