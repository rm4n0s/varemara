# What the library records

A program that reads a file of settings, asks a server over HTTP on the loopback address for the path that the settings name, and writes the answer to a file. The program records nothing and calls no function of `destiny`. The library does: behind every call that reaches the file system or the network it grows a leaf on the tree of the context (SPEC §17.5), when the context has one.

`main_test.vare` gives `fetch` a tree and then asks the tree what the program did to the outside, in place of a fake of the files and of the server:

- `TestFetchRecords` asks for three routes: the settings were opened, the request went out, the answer was written. It then prints the tree without the reads and the writes, which are many in a program that moves much data.
- `TestFetchWithoutAPath` gives it settings without a path. `fetch` fails, with the route of the error, and the tree shows what did not happen: no request went out and no file was made.

```
varemara run examples/recording
varemara test examples/recording
varemara test -v examples/recording      # prints the tree of the first test
varemara grows examples/recording os.WriteFile   # what a call of WriteFile may grow: 7 lines
```

`varemara grows examples/recording fetch` draws about five thousand lines, since a call of `http.Get` may reach much of the library, behind every reader and writer that it is given. Each function is drawn once, and named again as `(drawn above)`.

One run of the first test prints (the name of the directory and the port differ from run to run):

```
record
└── fetch
    ├── ReadFile
    │   ├── Open
    │   │   └── OpenFile
    │   │       └── [Opened] flag=0 name=/tmp/recording1359158570/settings
    │   └── ReadFile.func1
    │       └── File.Close
    │           └── [Shut] name=/tmp/recording1359158570/settings
    ├── Get
    │   └── Client.Get
    │       └── Client.Do
    │           └── Client.send
    │               └── Transport.RoundTrip
    │                   ├── Transport.getConn
    │                   │   └── Transport.dialConn
    │                   │       └── defaultDial
    │                   │           └── Dialer.Dial
    │                   │               └── [Dialed] address=127.0.0.1:40585 network=tcp
    │                   ├── [Sent] host=127.0.0.1:40585 method=GET path=/motd
    │                   └── [Received] bytes=23 status=200
    └── WriteFile
        ├── OpenFile
        │   └── [Opened] flag=577 name=/tmp/recording1359158570/motd
        └── File.Close
            └── [Shut] name=/tmp/recording1359158570/motd
```

Three things in the test are rules of `docs/AI_GUIDE.md` (section 6):

- The tree is made first and freed last. The server is shut down before the tree goes, so that nothing can grow on a freed tree (L6).
- The recording starts at the call of `fetch` and ends behind it, with `context.fate = nil`: what the test does to make the scene and to take it down is not of interest (L7).
- The values of a leaf say which file, which address and how many bytes, and never what was read or written (L4): what the settings and the answer say is not in the tree.
