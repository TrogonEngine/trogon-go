// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"debug/elf"
	"internal/buildcfg"
	"slices"
)

// Android 28 and 29 use private tag numbers for the same ELF64 RELR
// encoding that later loaders accept with the generic ABI tags.
const (
	shtAndroidRELR   = 0x6fffff00
	dtAndroidRELR    = 0x6fffe000
	dtAndroidRELRSZ  = 0x6fffe001
	dtAndroidRELRENT = 0x6fffe003

	shtRELR   = 19
	dtRELRSZ  = 35
	dtRELR    = 36
	dtRELRENT = 37
)

type relrTable struct {
	sym         loader.Sym
	sectionType uint32
	sites       []relrSite
}

type relrSite struct {
	sym loader.Sym
	off int32
}

func (ctxt *Link) initRELR(dynamic *loader.SymbolBuilder) {
	r := ctxt.loader.CreateSymForUpdate(".relr.dyn", 0)
	r.SetType(sym.SELFROSECT)
	r.SetAlign(8)
	ctxt.loader.SetAttrReachable(r.Sym(), true)
	ctxt.relr = &relrTable{sym: r.Sym(), sectionType: shtRELR}
	var addr, size, ent elf.DynTag = dtRELR, dtRELRSZ, dtRELRENT
	if buildcfg.GOOS == "android" {
		ctxt.relr.sectionType = shtAndroidRELR
		addr, size, ent = dtAndroidRELR, dtAndroidRELRSZ, dtAndroidRELRENT
	}
	elfWriteDynEntSym(ctxt, dynamic, addr, r.Sym())
	elfwritedynentsymsize(ctxt, dynamic, size, r.Sym())
	Elfwritedynent(ctxt.Arch, dynamic, ent, 8)
}

// PackRelative records an address that would otherwise need a relative
// RELA record. Unaligned fields stay in the ordinary relocation table.
func (syms *ArchSyms) PackRelative(s loader.Sym, off int32) bool {
	if syms.relr == nil || off&7 != 0 {
		return false
	}
	syms.relr.sites = append(syms.relr.sites, relrSite{s, off})
	return true
}

// finishRELR runs once section-relative symbol offsets are known. Packing
// each section independently means the table's size cannot depend on its
// own effect on the addresses of later segments. Only each run's initial
// address needs a linker fixup. The other words are constant bitmaps.
func (ctxt *Link) finishRELR() {
	ldr := ctxt.loader
	type group struct {
		anchor  loader.Sym
		offsets []uint64
	}
	groups := make(map[*sym.Section]*group)
	for _, site := range ctxt.relr.sites {
		sect := ldr.SymSect(site.sym)
		off := ldr.SymValue(site.sym) + int64(site.off)
		if sect == nil || sect.Rwx&2 == 0 || off < 0 || uint64(off)+8 > sect.Length || off&7 != 0 {
			ctxt.Errorf(site.sym, "invalid RELR location at offset %d", site.off)
			continue
		}
		g := groups[sect]
		if g == nil {
			g = &group{anchor: site.sym}
			groups[sect] = g
		}
		g.offsets = append(g.offsets, uint64(off))
	}
	ctxt.relr.sites = nil
	table := ldr.MakeSymbolUpdater(ctxt.relr.sym)
	for _, seg := range []*sym.Segment{&Segrelrodata, &Segdata} {
		for _, sect := range seg.Sections {
			g := groups[sect]
			if g == nil {
				continue
			}
			delete(groups, sect)
			slices.Sort(g.offsets)
			base := ldr.SymValue(g.anchor)
			encodeRELR(g.offsets, func(word uint64) {
				if word&1 == 0 {
					table.AddAddrPlus(ctxt.Arch, g.anchor, int64(word)-base)
				} else {
					table.AddUint64(ctxt.Arch, word)
				}
			})
		}
	}
	if len(groups) != 0 || table.Size() == 0 {
		Exitf("incomplete RELR section layout")
	}
	ldr.SymSect(table.Sym()).Length = uint64(table.Size())
}

// encodeRELR expects sorted, word-aligned offsets. An even word denotes
// one address. Each odd word selects from the next 63 pointer slots.
func encodeRELR(offsets []uint64, emit func(uint64)) {
	for len(offsets) != 0 {
		emit(offsets[0])
		next := offsets[0] + 8
		offsets = offsets[1:]
		for len(offsets) != 0 && offsets[0] < next+63*8 {
			bits := uint64(1)
			for len(offsets) != 0 && offsets[0] < next+63*8 {
				off := offsets[0]
				bit := uint64(2) << ((off - next) / 8)
				if off < next || bits&bit != 0 {
					Exitf("duplicate RELR offset %#x", off)
				}
				bits |= bit
				offsets = offsets[1:]
			}
			emit(bits)
			next += 63 * 8
		}
	}
}
