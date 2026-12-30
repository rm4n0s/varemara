package cgen

import (
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// Stable suffixes keep unrelated arrays and function pointers out of an
// edit's dependency set. Preserve the checked and legacy naming contracts.
func (g *generator) typeID(prefix, key string, index int) string {
	if g.readable() {
		return g.global.add(prefix + hex.EncodeToString(shortID(key)))
	}
	return g.global.add0("vr_" + prefix + strconv.Itoa(index))
}

// Place a literal next to its sole user. Lowering interns string headers
// and their backing arrays separately. Decide header ownership first,
// then account for every direct and indirect user of the bytes.
func (p *Project) placeLiterals() {
	g := p.g
	soleUser := func(data bool) map[any]string {
		users := map[any]string{}
		for from, refs := range g.names {
			for _, ref := range refs {
				switch ref.(type) {
				case *lower.Data:
					if !data {
						continue
					}
				case *lower.Global:
					if data {
						continue
					}
				default:
					continue
				}
				file := p.owners[from]
				if previous, ok := users[ref]; ok && previous != file {
					file = metadataUnit
				}
				users[ref] = file
			}
		}
		return users
	}
	place := func(sym any, users map[any]string, prefix string, value []byte) {
		g.symbols[sym] = g.global.add(prefix + hex.EncodeToString(shortID(string(value))))
		if file := users[sym]; file != "" {
			p.owners[sym] = file
		}
	}
	headers := soleUser(false)
	for _, v := range g.prog.Globals {
		if !v.ReadOnly || v.Type != g.words.StringType || p.owners[v] != metadataUnit || !strings.HasPrefix(v.Symbol, "str_") {
			continue
		}
		var value []byte
		if v.Init != nil {
			list, ok := v.Init.(*lower.StaticList)
			if !ok || len(list.Elems) != 2 {
				continue
			}
			addr, ok := list.Elems[0].(*lower.DataAddr)
			if !ok {
				continue
			}
			value = addr.Data.Bytes
		}
		place(v, headers, "text_", value)
	}
	data := soleUser(true)
	for _, d := range g.prog.Data {
		if strings.HasPrefix(d.Symbol, "str_") && strings.HasSuffix(d.Symbol, "_data") {
			place(d, data, "bytes_", d.Bytes)
		}
	}
}
