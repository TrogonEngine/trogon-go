// Compare two links of the same program. Decode the loader's RELR stream
// independently and check each destination and in-place addend against
// the ordinary RELA records, allowing whole sections to move.
package main

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"log"
	"os"
)

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func value(f *elf.File, tag elf.DynTag) uint64 {
	v := must(f.DynValue(tag))
	if len(v) != 1 {
		log.Fatalf("expected one dynamic tag %#x, got %v", int64(tag), v)
	}
	return v[0]
}

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: relr android|linux plain.so packed.so")
	}
	plain := must(elf.Open(os.Args[2]))
	defer plain.Close()
	packed := must(elf.Open(os.Args[3]))
	defer packed.Close()
	table := packed.Section(".relr.dyn")
	var typ elf.SectionType = 19
	var addr, size, ent elf.DynTag = 36, 35, 37
	if os.Args[1] == "android" {
		typ, addr, size, ent = 0x6fffff00, 0x6fffe000, 0x6fffe001, 0x6fffe003
	}
	if plain.Section(".relr.dyn") != nil || table == nil || table.Type != typ ||
		table.Size == 0 || table.Size%8 != 0 || table.Entsize != 8 || table.Addralign != 8 ||
		value(packed, addr) != table.Addr || value(packed, size) != table.Size || value(packed, ent) != 8 {
		log.Fatal("unexpected RELR section or dynamic tags")
	}
	// Translate a plain address by the change in its section base.
	move := func(a uint64) uint64 {
		for _, s := range plain.Sections {
			if s.Flags&elf.SHF_ALLOC != 0 && a >= s.Addr && a-s.Addr < s.Size {
				return packed.Section(s.Name).Addr + (a - s.Addr)
			}
		}
		// End markers may point one byte beyond the last section.
		for _, s := range plain.Sections {
			if s.Flags&elf.SHF_ALLOC != 0 && a == s.Addr+s.Size {
				return packed.Section(s.Name).Addr + s.Size
			}
		}
		log.Fatalf("reference address %#x outside image", a)
		return 0
	}
	word := binary.LittleEndian.Uint64
	want := make(map[uint64]uint64)
	relatives := func(f *elf.File, visit func(uint64, uint64)) {
		data := must(f.Section(".rela").Data())
		for len(data) != 0 {
			if word(data[8:]) == uint64(elf.R_AARCH64_RELATIVE) {
				visit(word(data), word(data[16:]))
			}
			data = data[24:]
		}
	}
	// moduledata.epclntab is a one-past-end pointer. If the next ELF
	// section is adjacent it can start at the same address and move
	// independently during packing. Only disambiguate this specific
	// moduledata field (see runtime/symtab.go and ld/symtab.go).
	module, pcln := plain.Section(".go.module"), plain.Section(".gopclntab")
	const epclntabOffset = 44 * 8 // ARM64 moduledata
	relatives(plain, func(a, v uint64) {
		if module != nil && pcln != nil && a == module.Addr+epclntabOffset && v == pcln.Addr+pcln.Size {
			end := packed.Section(pcln.Name)
			if end == nil || end.Size != pcln.Size {
				log.Fatal("pclntab changed during packing")
			}
			want[move(a)] = end.Addr + end.Size
			return
		}
		want[move(a)] = move(v)
	})
	init := value(packed, elf.DT_INIT_ARRAY)
	if want[init] == 0 {
		log.Fatal("missing constructor")
	}
	check := func(a, v uint64) {
		if target, ok := want[a]; !ok || target != v {
			log.Fatalf("unexpected relocation at %#x to %#x, expected %#x (present %v)", a, v, target, ok)
		}
		delete(want, a)
	}
	relatives(packed, check)
	n := len(want)
	image := must(os.ReadFile(os.Args[3]))
	apply := func(a uint64) {
		for _, s := range packed.Progs {
			if s.Type == elf.PT_LOAD && s.Flags&elf.PF_W != 0 && a >= s.Vaddr && a+8 <= s.Vaddr+s.Filesz && a%8 == 0 {
				check(a, word(image[s.Off+a-s.Vaddr:]))
				return
			}
		}
		log.Fatalf("invalid RELR address %#x", a)
	}
	var next uint64
	for data := must(table.Data()); len(data) > 0; data = data[8:] {
		w := word(data)
		if w&1 == 0 {
			apply(w)
			next = w + 8
			continue
		}
		for bit := 1; bit <= 63; bit++ {
			if w&(1<<bit) != 0 {
				apply(next)
			}
			next += 8
		}
	}
	if len(want) != 0 || table.Size >= uint64(n)*24 {
		log.Fatalf("%d missing relocations, %d records packed into %d bytes", len(want), n, table.Size)
	}
	fmt.Printf("PASS %s: %d RELR sites and addends matched, including constructor. %d -> %d bytes\n", os.Args[1], n, n*24, table.Size)
}
