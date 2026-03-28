package controller

import (
	"debug/elf"
	"eDBG/config"
	"eDBG/utils"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// var DoneSymbol []*CachedLibInfo

func (this *Process) ExportSymbols(libbase uint64, libpath string, liboffset uint64) error {
	// Detect whether the target file is an APK.
	ext := strings.ToLower(filepath.Ext(libpath))
	isAPK := ext == ".apk"

	// Create the appropriate ReaderAt implementation.
	var readerAt io.ReaderAt
	var closer io.Closer

	if isAPK {
		file, err := os.Open(libpath)
		if err != nil {
			return fmt.Errorf("Cannot read APK: %v", err)
		}
		closer = file
		readerAt = io.NewSectionReader(file, int64(liboffset), 1<<63-1) // Read from the embedded library offset to EOF.
	} else {
		file, err := os.Open(libpath)
		if err != nil {
			return fmt.Errorf("Cannot read library: %v", err)
		}
		closer = file
		readerAt = file
	}
	defer closer.Close()

	// Parse the ELF file.
	f, err := elf.NewFile(readerAt)
	if err != nil {
		return fmt.Errorf("ELF Parse failed: %v", err)
	}

	// Load the dynamic symbol table.
	symbols, err := f.DynamicSymbols()
	if err == nil {
		// Walk all symbols and compute their file offsets.
		for _, sym := range symbols {
			offset, err := findSymbolOffset(f, sym)
			if err != nil {
				// fmt.Printf("Cannot get symbol %s offset: %v\n", sym.Name, err)
				continue
			}
			this.Symbols[libbase+offset] = sym.Name
			// fmt.Printf("%s\t0x%x\n", sym.Name, offset)
		}
	}

	plt := f.Section(".plt")
	gotplt := f.Section(".got.plt")
	dynsym := f.Section(".dynsym")
	if plt == nil || gotplt == nil || dynsym == nil {
		return nil
	}
	symData, err := dynsym.Data()
	// fmt.Println("syms: ", symbol)
	strtab := f.Section(".dynstr")
	if strtab == nil {
		return nil
	}
	strdata, err := strtab.Data()
	if err != nil {
		return nil
	}
	// fmt.Println("strtabs: ", strdata)
	// Parse relocation entries from all .rela sections.
	for _, section := range f.Sections {
		if section.Type != elf.SHT_RELA {
			continue
		}

		// Read relocation data.
		data, err := section.Data()
		if err != nil {
			continue
		}

		// Parse each RELA entry.
		entSize := section.Entsize
		if entSize < 24 {
			continue
		}

		n := len(data) / int(entSize)
		for i := 0; i < n; i++ {
			// Decode the Rela structure.
			entry := data[i*int(entSize):]
			offset := binary.LittleEndian.Uint64(entry[0:8])
			info := binary.LittleEndian.Uint64(entry[8:16])
			symIdx := uint32(info >> 32)
			typ := elf.R_AARCH64(info & 0xffffffff)

			// Only handle JUMP_SLOT relocations.
			if typ != elf.R_AARCH64_JUMP_SLOT {
				continue
			}

			// Load symbol metadata.
			symEntrySize := 24 // Size of an Elf64_Sym entry.
			if int(symIdx)*symEntrySize >= len(symData) {
				continue
			}

			symEntry := symData[symIdx*uint32(symEntrySize):]
			nameOffset := binary.LittleEndian.Uint32(symEntry[0:4])

			if int(nameOffset) >= len(strdata) {
				continue
			}

			// Extract the symbol name.
			var name string
			for j := nameOffset; strdata[j] != 0; j++ {
				name += string(strdata[j])
			}

			// Compute the PLT entry address.
			// GOT index formula: (offset - gotplt.Addr) / 8 - 3
			pltIndex := (offset-gotplt.Addr)/8 - 3

			pltAddr := plt.Addr + 32 + pltIndex*16 // PLT[0] occupies 16 bytes.

			this.Symbols[libbase+pltAddr] = name
			// fmt.Printf("%x: +%x %s\n", libbase+pltAddr, pltIndex, name)
		}
	}

	return nil
}

func findSymbolOffset(f *elf.File, sym elf.Symbol) (uint64, error) {
	for _, prog := range f.Progs {
		if prog.Type == elf.PT_LOAD {
			start := prog.Vaddr
			end := start + prog.Filesz
			if sym.Value >= start && sym.Value < end {
				return sym.Value - start + prog.Off, nil
			}
		}
	}
	return sym.Value, nil
}

func (this *Process) GetSymbol(address uint64) string {
	if sym, ok := this.Symbols[address]; ok {
		return fmt.Sprintf("%s<%s>%s", config.GREEN, sym, config.NC)
	}

	addressInfo, err := this.ParseAddress(address)
	if err != nil {
		return ""
	}

	if addressInfo.IsAnouymous() {
		return ""
	}

	if !addressInfo.LibInfo.SymbolExtracted {
		_ = this.ExportSymbols(address-addressInfo.Offset, addressInfo.LibInfo.RealFilePath, addressInfo.LibInfo.NonElfOffset)
		addressInfo.LibInfo.SymbolExtracted = true

		if sym, ok := this.Symbols[address]; ok {
			return fmt.Sprintf("%s<%s>%s", config.GREEN, sym, config.NC)
		}
	}

	displayOffset := addressInfo.Offset

	if addressInfo.LibInfo.RealFilePath != "" && config.SHOW_VERTUAL {
		convertedOffset, convErr := utils.ConvertFileOffsetToVirtualOffset(addressInfo.LibInfo.RealFilePath, addressInfo.Offset)

		if convErr == nil {
			displayOffset = convertedOffset
		}
	}

	return fmt.Sprintf("%s<%s+0x%x>%s", config.GREEN, addressInfo.LibInfo.LibName, displayOffset, config.NC)
}
