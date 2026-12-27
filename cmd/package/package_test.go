package main

import (
	"archive/zip"
	"bytes"
	"debug/macho"
	"debug/pe"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackages(t *testing.T) {
	dist := filepath.Join("..", "..", "dist")
	exe := filepath.Join(dist, "AG-UI-windows-amd64.exe")
	if _, err := os.Stat(exe); os.IsNotExist(err) {
		t.Skip("Build artifacts first")
	}
	w, e := pe.Open(exe)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	if w.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || w.OptionalHeader.(*pe.OptionalHeader64).Subsystem != 2 {
		t.Fatal("unexpected Windows binary")
	}
	for arch, cpu := range map[string]macho.Cpu{"arm64": macho.CpuArm64, "amd64": macho.CpuAmd64} {
		z, e := zip.OpenReader(filepath.Join(dist, "AG-UI-macOS-"+arch+".zip"))
		if e != nil {
			t.Fatal(e)
		}
		defer z.Close()
		var plist, executable bool
		for _, f := range z.File {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			b, e := io.ReadAll(r)
			r.Close()
			if e != nil {
				t.Fatal(e)
			}
			if strings.HasSuffix(f.Name, "Contents/Info.plist") {
				plist = bytes.Contains(b, []byte("<string>ag-ui</string>"))
			}
			if strings.HasSuffix(f.Name, "Contents/MacOS/ag-ui") {
				m, e := macho.NewFile(bytes.NewReader(b))
				if e != nil {
					t.Fatal(e)
				}
				executable = m.Cpu == cpu && f.Mode().Perm()&0111 == 0111 && bytes.Contains(b, []byte("/* ag-ui:managed-v1 */"))
			}
		}
		if !plist || !executable {
			t.Fatal(arch, "invalid application bundle")
		}
	}
}
