package kozos

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// A kódok beolvashatóságát egy külső dekóderrel ellenőriztük (QR_OUT=mappa go test -run TestQR):
// az 1–10. verzió mind olvasható. Itt az alapokat nézzük.
func TestQR(t *testing.T) {
	q, err := qrEncode("https://vadviragetterem.com/advent?kod=ADV-7K3QM")
	if err != nil || q.size != 33 { // 4. verzió
		t.Fatalf("méret: %v %v", err, q)
	}
	for _, c := range [][2]int{{0, 0}, {6, 6}, {q.size - 1, 0}, {0, q.size - 1}, {8, q.size - 8}} {
		if !q.mod[c[1]][c[0]] {
			t.Errorf("a(z) %v modulnak sötétnek kell lennie", c)
		}
	}
	if _, err := qrEncode(strings.Repeat("x", 300)); err == nil {
		t.Error("a túl hosszú szöveget el kell utasítani")
	}
	dir := os.Getenv("QR_OUT")
	for _, n := range []int{5, 42, 62, 84, 106, 122, 152, 180, 213} {
		s := "https://vadviragetterem.com/" + strings.Repeat("Ab3_k9Zq-", 30)[:max(0, n-28)]
		b, err := QRPNG(s, 6)
		if err != nil {
			t.Fatal(n, err)
		}
		if dir != "" {
			os.WriteFile(fmt.Sprintf("%s/%03d.png", dir, len(s)), b, 0644)
			os.WriteFile(fmt.Sprintf("%s/%03d.txt", dir, len(s)), []byte(s), 0644)
		}
	}
}
