// Command gen makes and reads recordings with the Go package
// github.com/rm4n0s/destiny, the one under reference/destiny, for the
// tests that say that Varemara and that package read each other's
// recordings (docs/IMPLEMENTATION.md, step 10.7).
//
//	gen make <dir>   writes the three recordings of testdata/vtest/10.7-compat into dir
//	gen read <file>  loads a recording and prints what its tree answers
//
// It is a module of its own, so that the compiler does not depend on
// the package: internal/destinycompat runs it when reference/destiny is
// there.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rm4n0s/destiny"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "make" && os.Args[1] != "read" {
		fmt.Fprintln(os.Stderr, "usage: gen make <dir> | gen read <file>")
		os.Exit(2)
	}
	var err error
	if os.Args[1] == "make" {
		err = makeAll(os.Args[2])
	} else {
		err = read(os.Args[2])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// The game of the tests of the Go package (destiny_test.go).

type game struct {
	fate  *destiny.Tree
	enemy enemyAI
	loot  loot
}

type enemyAI struct {
	fate *destiny.Tree
	hp   int
}

type loot struct {
	fate *destiny.Tree
	rare bool
}

func newGame(fate *destiny.Tree, hp int, rare bool) *game {
	return &game{fate: fate, enemy: enemyAI{fate: fate, hp: hp}, loot: loot{fate: fate, rare: rare}}
}

func (g *game) Tick() {
	fate := g.fate.Here()
	g.enemy.fate, g.loot.fate = fate, fate
	g.enemy.decide()
	g.loot.roll()
	g.fate.Tick()
}

func (ai *enemyAI) decide() {
	if ai.hp < 20 {
		ai.flee()
		return
	}
	ai.attack()
}

func (ai *enemyAI) flee()   { ai.fate.Grow("LowHealth", "hp", ai.hp) }
func (ai *enemyAI) attack() { ai.fate.Grow("Attacked") }

func (l *loot) roll() {
	if l.rare {
		l.fate.Grow("RareDrop", "item", "sword")
		return
	}
	l.fate.Grow("CommonDrop")
}

// makeGame is a game of five frames, dumped after the second and at the
// end: two lines.
func makeGame(out *bytes.Buffer) error {
	tree := destiny.NewTree()
	g := newGame(tree, 50, false)
	g.Tick()
	g.enemy.hp = 12
	g.Tick()
	if err := tree.Dump(out); err != nil {
		return err
	}
	g.loot.rare = true
	g.Tick()
	g.enemy.hp = 7
	g.Tick()
	g.Tick()
	return tree.Dump(out)
}

// A zoo, with what a recording can hold besides: names that Branch
// gave, a function literal, and metadata of every kind.

type zoo struct{ fate *destiny.Tree }

type place struct{ Col, Row int }

func (z *zoo) night(n int) {
	fate := z.fate.Here()
	cage := fate.Branch("North").Branch("Lions & <Tigers>")
	cage.Grow("Counted", "animals", 3+n, "fed", n%2 == 0)
	func() {
		fate.Grow("Startled", "by", "a \"keeper\"", "loud", 2.5*float64(n), "at", place{9, n})
	}()
	if n == 1 {
		fate.Branch("South").Grow("Escaped", "species", "ostrich\tй", "weight", float32(0.1), "far", 1e21, "seen", nil,
			"ids", []int{4, 5}, "big", int64(1)<<60, "small", 1e-7, "none", 0.0)
	}
	z.fate.Tick()
}

func makeZoo(out *bytes.Buffer) error {
	tree := destiny.NewTree()
	z := &zoo{fate: tree}
	for n := 0; n < 3; n++ {
		z.night(n)
	}
	return tree.Dump(out)
}

// A walk, recorded with a tape (step 10.8): two rounds, each begun with
// Start, and the input of every tick.

type pad struct {
	Move  float64
	Jump  bool `json:",omitempty"`
	Seats []int
}

type round struct {
	Level string
	Seed  uint64
	Slip  float64
}

type walk struct {
	fate  *destiny.Tree
	here  *destiny.Tree
	round round
	at    float64
	jumps int
}

func (w *walk) begin(r round) {
	w.fate.Start(r)
	*w = walk{fate: w.fate, round: r}
}

func (w *walk) Step(in pad) {
	w.here = w.fate.Here()
	w.fate.Input(in)
	w.move(in)
	if in.Jump {
		w.jump()
	}
	w.fate.Tick()
}

func (w *walk) move(in pad) {
	before := int(w.at)
	w.at += in.Move + w.round.Slip
	if int(w.at) != before {
		w.here.Grow("Crossed", "at", int(w.at))
	}
}

func (w *walk) jump() {
	w.jumps++
	w.here.Grow("Jumped", "jumps", w.jumps)
}

// makeWalk is a round of twelve ticks and one of eight, dumped in the
// middle of the first and at the end: two lines, each with a part of
// the tape. The ticks before the first round have an input and no
// start, the pads that follow each other are often equal, and one has a
// list.
func makeWalk(out *bytes.Buffer) error {
	tree := destiny.NewTree()
	w := &walk{fate: tree}
	w.Step(pad{Move: 0.5})
	w.Step(pad{Move: 0.5})
	w.begin(round{Level: "pier", Seed: 7, Slip: 0.25})
	for tick := 0; tick < 12; tick++ {
		in := pad{Move: 0.5, Jump: tick == 3 || tick == 9}
		if tick >= 6 && tick < 8 {
			in.Seats = []int{1, 2}
		}
		w.Step(in)
		if tick == 4 {
			if err := tree.Dump(out); err != nil {
				return err
			}
		}
	}
	w.begin(round{Level: "dune \"north\" <2>", Seed: 1 << 60})
	for tick := 0; tick < 8; tick++ {
		w.Step(pad{Move: 0.75, Jump: tick == 7})
	}
	return tree.Dump(out)
}

// makeAll writes the recordings into dir, each as a file and all of
// them as constants of a file of Varemara: a test in Varemara has no
// file to open yet.
func makeAll(dir string) error {
	var consts bytes.Buffer
	consts.WriteString("// Code generated by internal/destinycompat/gen (gen make); DO NOT EDIT.\n\n")
	consts.WriteString("package compat\n\n")
	consts.WriteString("// The recordings of the Go package github.com/rm4n0s/destiny that lie\n")
	consts.WriteString("// beside this file, as constants.\n")
	for _, r := range []struct {
		file, name string
		make       func(*bytes.Buffer) error
	}{{"go-game.destiny", "goGame", makeGame}, {"go-zoo.destiny", "goZoo", makeZoo}, {"go-walk.destiny", "goWalk", makeWalk}} {
		var out bytes.Buffer
		if err := r.make(&out); err != nil {
			return err
		}
		if bytes.ContainsRune(out.Bytes(), '`') {
			return fmt.Errorf("the recording %s has a backquote, and cannot be a raw string", r.file)
		}
		if err := os.WriteFile(filepath.Join(dir, r.file), out.Bytes(), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(&consts, "\nconst %s = `%s`\n", r.name, out.Bytes())
	}
	return os.WriteFile(filepath.Join(dir, "recordings_test.vare"), consts.Bytes(), 0o644)
}

// read prints what the tree of a recording answers: the questions that
// the tests ask of the same recording in Varemara.
func read(name string) error {
	file, err := os.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }() // it was only read
	tree, err := destiny.Load(file)
	if err != nil {
		return err
	}
	fmt.Printf("leaves: %d\n", tree.Len())
	fmt.Printf("next tick: %d\n", tree.Tick())
	counts := tree.Counts()
	for _, route := range tree.Routes() {
		fmt.Printf("route: %d %s\n", counts[route], route)
	}
	printCounts("tag", tree.TagCounts())
	keys := map[string]bool{}
	for _, l := range tree.Leaves() {
		for key := range l.Metadata {
			keys[key] = true
		}
	}
	names := make([]string, 0, len(keys))
	for key := range keys {
		names = append(names, key)
	}
	sort.Strings(names)
	for _, key := range names {
		printCounts("by "+key, tree.CountsBy(key))
	}
	for i, l := range tree.Leaves() {
		fmt.Printf("leaf %d: tick %d %s\n", i, l.Tick, l.Route())
	}
	fmt.Println(strings.TrimRight(tree.String(), "\n"))
	// The tape, when the recording has one: every take with its start
	// value, and the input of each of its ticks.
	for i, k := range tree.Takes() {
		var start json.RawMessage
		ok, err := k.ReadStart(&start)
		if err != nil {
			return err
		}
		if !ok {
			start = json.RawMessage("none")
		}
		fmt.Printf("take %d: ticks %d to %d, start %s\n", i, k.First, k.Last, start)
		for tick := k.First; tick <= k.Last; tick++ {
			var in json.RawMessage
			ok, err := k.ReadInput(tick, &in)
			if err != nil {
				return err
			}
			if ok {
				fmt.Printf("input %d: %s\n", tick, in)
			}
		}
	}
	return nil
}

func printCounts(what string, counts map[string]int) {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Printf("%s: %d %s\n", what, counts[key], key)
	}
}
