package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

const plist = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>ag-ui</string>
<key>CFBundleIdentifier</key><string>local.agui.manager</string>
<key>CFBundleName</key><string>Antigravity UI Manager</string>
<key>CFBundleVersion</key><string>2</string>
<key>CFBundleShortVersionString</key><string>1.1.0</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>LSUIElement</key><true/>
</dict></plist>`

func main() {
	check(os.MkdirAll("dist", 0755))
	for _, sys := range []string{"windows-amd64", "darwin-arm64", "darwin-amd64"} {
		parts := strings.Split(sys, "-")
		file := "dist/AG-UI-" + sys + ".exe"
		ld := "-s -w"
		if parts[0] == "windows" {
			ld += " -H=windowsgui"
		} else {
			file = "dist/AG-UI-" + sys
		}
		c := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-ldflags", ld, "-o", file, ".")
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		c.Env = append(os.Environ(), "GOOS="+parts[0], "GOARCH="+parts[1], "CGO_ENABLED=0")
		check(c.Run())
		if parts[0] == "windows" {
			fmt.Println(file)
			continue
		}
		name := filepath.Join("dist", "AG-UI-macOS-"+parts[1]+".zip")
		out, e := os.Create(name)
		check(e)
		w := zip.NewWriter(out)
		add := func(path string, mode os.FileMode, body io.Reader) {
			h := zip.FileHeader{Name: "Antigravity UI Manager.app/Contents/" + path, Method: zip.Deflate}
			h.SetMode(mode)
			d, e := w.CreateHeader(&h)
			check(e)
			_, e = io.Copy(d, body)
			check(e)
		}
		add("Info.plist", 0644, strings.NewReader(plist))
		f, e := os.Open(file)
		check(e)
		add("MacOS/ag-ui", 0755, f)
		check(f.Close())
		check(w.Close())
		check(out.Close())
		check(os.Remove(file))
		fmt.Println(name)
	}
}
