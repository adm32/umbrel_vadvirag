package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// Minden ételfotó, amire a menu.json hivatkozik ("img"), megvan nagyban és kicsiben is,
// és nincs olyan kép az img/etel mappában, amit egy étel sem használ.
func TestEtelFotok(t *testing.T) {
	b, err := os.ReadFile("../rendelesek/menu.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Sections []struct {
			Items []struct {
				ID  string `json:"id"`
				Img string `json:"img"`
			} `json:"items"`
		} `json:"sections"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, s := range m.Sections {
		for _, it := range s.Items {
			if it.Img == "" {
				continue
			}
			for _, f := range []string{it.Img + ".webp", it.Img + "-s.webp"} {
				if _, err := os.Stat("site/img/etel/" + f); err != nil {
					t.Errorf("%s: hiányzik a kép: img/etel/%s", it.ID, f)
				}
				used[f] = true
			}
		}
	}
	files, _ := fs.Glob(os.DirFS("site/img/etel"), "*")
	for _, f := range files {
		if !used[f] && !strings.HasPrefix(f, ".") {
			t.Errorf("img/etel/%s: egy étel sem használja", f)
		}
	}
}
