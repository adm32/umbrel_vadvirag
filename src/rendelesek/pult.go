// Vadvirág Rendelések – Pult (/pult): italeladás a bulikon és a pultnál. A böngésző magában is
// működik (net nélkül is), ide csak elmenti a blokkokat, hogy a két gép egy listát lásson.
// Nem pénztárgép és nem számlázó: a blokk belső összesítő, nem adóügyi bizonylat.

package main

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type pultLine struct {
	N string `json:"n"`
	P int    `json:"p"`
	Q int    `json:"q"`
	U string `json:"u,omitempty"`
}

type pultSale struct {
	ID  string     `json:"id"`
	No  string     `json:"no"` // a blokk száma, pl. K-012 (naponta újraindul, pultonként)
	Bar string     `json:"b"`
	T   int64      `json:"t"` // unix ezredmásodperc
	L   []pultLine `json:"l"`
	Sum int        `json:"s"`
	Pay string     `json:"p"`           // kp | kartya
	Got int        `json:"g,omitempty"` // kapott készpénz
	V   int        `json:"v,omitempty"` // 1 = sztornó, 2 = törölt (a listán visszaállítható)
	R   int        `json:"r,omitempty"` // hányszor módosult: a két gép közül a frissebb változat nyer
}

// pultItem: a gyári listától (web/pult.html) eltérő vagy új ital; Off = levették a listáról.
type pultItem struct {
	N   string `json:"n"`
	P   int    `json:"p"`
	C   string `json:"c"`
	U   string `json:"u,omitempty"`
	Off int    `json:"off,omitempty"`
}

type pultData struct {
	Sales map[string]pultSale `json:"blokkok"`
	Items map[string]pultItem `json:"italok"`
	Lista int                 `json:"lista"` // melyik gyári listához készültek az Items módosításai
}

// pultLista: ha a web/pult.html gyári listája teljesen lecserélődik, növeld (ott is): a régi, kézzel
// felvett italok ekkor törlődnek. Az eladásokhoz nem nyúl.
const pultLista = 2

var (
	pultMu sync.Mutex
	pultID = regexp.MustCompile(`^[a-z0-9]{8,40}$`)
)

func (a *App) pultPath() string { return filepath.Join(a.dataDir, "pult.json") }

// loadPult: hibás fájlnál hibát ad, nehogy egy üres listával felülírjuk az eladásokat.
func (a *App) loadPult() (pultData, error) {
	d := pultData{Sales: map[string]pultSale{}, Items: map[string]pultItem{}}
	b, err := os.ReadFile(a.pultPath())
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &d)
	}
	if d.Sales == nil {
		d.Sales = map[string]pultSale{}
	}
	if d.Items == nil {
		d.Items = map[string]pultItem{}
	}
	if d.Lista < pultLista {
		d.Items, d.Lista = map[string]pultItem{}, pultLista
	}
	return d, err
}

func (a *App) savePult(d pultData) error {
	b, err := json.Marshal(d)
	if err != nil {
		return err
	}
	tmp := a.pultPath() + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync() // áramszünet után is meglegyen
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, a.pultPath())
}

// changePult: beolvas, módosít, ment – egyszerre csak egy kérés.
func (a *App) changePult(w http.ResponseWriter, f func(d *pultData)) {
	pultMu.Lock()
	defer pultMu.Unlock()
	d, err := a.loadPult()
	if err == nil {
		f(&d)
		err = a.savePult(d)
	}
	if err != nil {
		log.Printf("Pult: nem sikerült menteni: %v", err)
		writeJSON(w, 500, map[string]string{"error": "nem sikerült menteni"})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) servePult(w http.ResponseWriter, r *http.Request) {
	if a.needsSetup() || !a.authed(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	a.gate.Renew(w, r)
	data, _ := webFS.ReadFile("web/pult.html")
	sendStatic(w, r, "web/pult.html", data, "text/html; charset=utf-8", "no-cache")
}

// GET /api/pult – az utolsó 40 nap blokkjai és a módosított italok.
func (a *App) handlePult(w http.ResponseWriter, r *http.Request) {
	pultMu.Lock()
	d, err := a.loadPult()
	pultMu.Unlock()
	if err != nil {
		log.Printf("Pult: nem olvasható a pult.json: %v", err)
		writeJSON(w, 500, map[string]string{"error": "nem olvasható az adatfájl"})
		return
	}
	since := time.Now().AddDate(0, 0, -40).UnixMilli()
	out := make([]pultSale, 0, len(d.Sales))
	for _, s := range d.Sales {
		if s.T >= since {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].T < out[j].T })
	writeJSON(w, 200, map[string]any{"blokkok": out, "italok": d.Items})
}

// POST /api/pult/blokk – egy blokk mentése; ugyanaz az azonosító kétszer se számít duplán.
func (a *App) handlePultSale(w http.ResponseWriter, r *http.Request) {
	var s pultSale
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&s); err != nil || !pultID.MatchString(s.ID) || len(s.L) == 0 || len(s.L) > 200 {
		writeJSON(w, 400, map[string]string{"error": "hibás blokk"})
		return
	}
	s.No, s.Bar, s.Sum = clip(s.No, 20), clip(s.Bar, 40), 0
	s.V, s.R = min(max(s.V, 0), 2), min(max(s.R, 0), 1<<20)
	if s.Pay != "kartya" {
		s.Pay = "kp"
	}
	for i := range s.L {
		l := &s.L[i]
		l.N, l.U = clip(strings.TrimSpace(l.N), 80), clip(l.U, 20)
		if l.N == "" || l.P < 0 || l.P > 9_999_999 || l.Q < 1 || l.Q > 9999 {
			writeJSON(w, 400, map[string]string{"error": "hibás tétel"})
			return
		}
		s.Sum += l.P * l.Q
	}
	a.changePult(w, func(d *pultData) {
		if old, ok := d.Sales[s.ID]; ok {
			if old.R > s.R {
				return // későn érkező régi példány
			}
			if old.R == s.R {
				s.V = max(s.V, old.V)
			}
		}
		d.Sales[s.ID] = s
	})
}

// POST /api/pult/italok – csak a megváltozott italok jönnek, a többi marad (két gép se írja felül egymást).
func (a *App) handlePultItems(w http.ResponseWriter, r *http.Request) {
	in := map[string]pultItem{}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(&in); err != nil || len(in) > 500 {
		writeJSON(w, 400, map[string]string{"error": "hibás lista"})
		return
	}
	for id, it := range in {
		it.N, it.C, it.U = clip(strings.TrimSpace(it.N), 80), clip(it.C, 40), clip(it.U, 20)
		if id == "" || len(id) > 200 || it.N == "" || it.P < 0 || it.P > 9_999_999 {
			writeJSON(w, 400, map[string]string{"error": "hibás ital"})
			return
		}
		in[id] = it
	}
	a.changePult(w, func(d *pultData) {
		for id, it := range in {
			d.Items[id] = it
		}
	})
}
