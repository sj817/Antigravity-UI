package manager

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	path := asar(root)
	if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		t.Fatal(e)
	}
	p := []byte(`{"name":"antigravity","version":"2.44.0","main":"dist/main.js"}`)
	code := []byte("const isRemoteWindow=false; electron_1.contextBridge.exposeInMainWorld('electronNative',{revealInFilePicker:0,openExternal:0,showContextMenu:0})")
	index, _ := json.Marshal(obj{"files": obj{"package.json": obj{"offset": "0", "size": len(p)}, "dist": obj{"files": obj{"main.js": obj{"offset": "0", "size": len(p), "integrity": obj{"algorithm": "SHA256", "hash": hash(p), "blockSize": 4096}}, "preload.js": obj{"offset": len(p), "size": len(code), "integrity": obj{"algorithm": "SHA256", "hash": hash(code), "blockSize": 4096}}}}}})
	head := make([]byte, 16+4*((len(index)+3)/4))
	for i, v := range []int{4, len(head) - 8, len(head) - 12, len(index)} {
		binary.LittleEndian.PutUint32(head[4*i:], uint32(v))
	}
	copy(head[16:], index)
	if e := os.WriteFile(path, append(append(head, p...), code...), 0644); e != nil {
		t.Fatal(e)
	}
	return root
}
func TestCycle(t *testing.T) {
	if mac {
		t.Skip("Windows archive workflow")
	}
	root := fixture(t)
	first := inspect(root)
	if !first.Install || first.Remove {
		t.Fatal(first.Detail)
	}
	for i := 0; i < 2; i++ {
		if e := applyArchive(first, "install"); e != nil {
			t.Fatal(e)
		}
		patched := inspect(root)
		if !patched.Remove || patched.Install {
			t.Fatal(patched.Detail)
		}
		if e := applyArchive(patched, "remove"); e != nil {
			t.Fatal(e)
		}
		b, _ := readFile(asar(root))
		if !bytes.Equal(b, first.original) {
			t.Fatal("restore mismatch")
		}
	}
}
func TestSafety(t *testing.T) {
	if mac {
		t.Skip("Windows archive workflow")
	}
	root := fixture(t)
	first := inspect(root)
	p := asar(root)
	if e := applyArchive(first, "install"); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p+".ag-ui-"+first.before+".bak", []byte("wrong"), 0600); e != nil {
		t.Fatal(e)
	}
	if inspect(root).Remove {
		t.Fatal("bad backup accepted")
	}
	if e := save(p, []byte("changed"), first.before); e == nil {
		t.Fatal("stale replacement")
	}
	b, _ := os.ReadFile(p)
	b[len(b)-1] ^= 1
	if _, e := parse(b); e == nil {
		t.Fatal("corrupt main script accepted")
	}
	if _, e := parse([]byte("bad")); e == nil {
		t.Fatal("invalid archive accepted")
	}
}
func TestOrigin(t *testing.T) {
	m := manager{origin: "http://127.0.0.1:10777", key: "key"}
	for _, origin := range []string{"", "http://example.com", m.origin} {
		req := httptest.NewRequest("POST", m.origin+"/api", bytes.NewBufferString(`{"action":"license"}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-AG-UI", "key")
		w := httptest.NewRecorder()
		m.ServeHTTP(w, req)
		if (w.Code == 200) != (origin == m.origin) {
			t.Fatal(origin, w.Code)
		}
	}
}
