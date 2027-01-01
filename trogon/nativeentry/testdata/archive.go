// Inspect the actual Mach-O member on any Go host, without Apple tools.
package main

import (
	"debug/macho"
	"fmt"
	"log"
	"os"
)

func main() {
	sdk := os.Args[1]
	platform := map[string]uint32{"iphoneos": 2, "iphonesimulator": 7}[sdk]
	f, err := macho.Open(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if f.Cpu != macho.CpuArm64 || f.Type != macho.TypeObj || f.Symtab == nil {
		log.Fatal("expected ARM64 object with symbols")
	}
	init := f.Section("__mod_init_func")
	if init == nil || init.Size != 8 || len(init.Relocs) != 1 {
		log.Fatal("expected one relocated startup function")
	}
	versions, entries := 0, 0
	for _, l := range f.Loads {
		b := l.Raw()
		word := f.ByteOrder.Uint32
		if word(b) == 0x32 { // LC_BUILD_VERSION
			if len(b) < 24 || word(b[8:]) != platform || word(b[12:]) != 15<<16|2<<8 {
				log.Fatalf("incorrect %s platform or minimum OS version", sdk)
			}
			versions++
		}
	}
	for _, s := range f.Symtab.Syms {
		if s.Name == "_TrogonMain" && s.Type&0xf == 0xf && s.Sect > 0 && f.Sections[s.Sect-1].Name == "__text" {
			entries++
		}
	}
	if entries != 1 || versions != 1 {
		log.Fatalf("found %d exported entries, %d platform commands", entries, versions)
	}
	fmt.Printf("PASS %s/arm64 archive, deployment target, constructor and TrogonMain\n", sdk)
}
