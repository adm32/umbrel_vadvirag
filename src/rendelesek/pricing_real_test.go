package main

import (
	"testing"
	"time"
)

// Valódi szabadon leírt / Wix-es / napi ajánlatos rendelések (2026. okt.–nov.), kézzel kiszámolt
// helyes árral: az étlap ára a rendelés napján, a napi ajánlat 2 400 / 3 100 Ft, a hétvégi
// ajánlat a hétvége ára. unknown = van benne olyan, ami nincs az étlapon (a személyzetnek jelezzük).
func TestPriceRealOrders(t *testing.T) {
	day := func(s string) time.Time { d, _ := time.ParseInLocation("2006-01-02 15:04", s, budapest()); return d }
	cases := []struct {
		id         int
		at         string
		text       string
		food, pack int
		exact      bool
		unknown    bool
	}{
		{2, "2026-10-14 10:45", "2 adag húsleves\n2 adag rakott burgonya", 2 * 1550, 2 * 150, false, true},
		{4, "2026-10-14 17:03", "1x pizza maffia 2x gulash suppe. Kérjük, 19:00 körül szállítsa ki.", 3100 + 2*2190, 200 + 2*200, false, false},
		{5, "2026-10-14 17:19", "CamemBurger Box", 3890, 200, false, false},
		{6, "2026-10-14 18:16", "Pizza Vadvirág 32cm, 1 db\nPizza Songoku 32cm, 1 db\nPizza Bolognese 32 cm, 1 db", 2800 + 2650 + 2900, 600, false, false},
		{7, "2026-10-15 10:36", "Pizza", 0, 0, false, true},
		{8, "2026-10-15 11:59", "1X B menü Bolognai spagetti Húslevessel\n1X Cigánypecsenye fűszeres steak burgonyával", 2400 + 3590 + 950, 350 + 200, false, false},
		{9, "2026-10-15 18:00", "1x Vaslapon sült csirkemell baconbe tekerve füstölt sajttal\n1x Édesburgonyahasáb\n1x Lassan párolt, omlós marhapofa barna mártással, lilahagymalekvárral\n1x Hasábburgonya", 3590 + 1500 + 4490 + 950, 400, false, false},
		{10, "2026-10-15 18:23", "Pizza Mais 1 db\nPizza Udvarnok 1db", 2500 + 2800, 400, false, false},
		{11, "2026-10-15 19:24", "Pizza Songoku, 50 cm", 4850, 450, false, false},
		{12, "2026-10-15 19:25", "Pikáns csülökszeletek tejföllel, sajttal besütve\nKöret: Rizs", 3990 + 950, 200, false, false},
		{15, "2026-10-16 14:10", "Pizza Maffia (50 cm, családi) - 1db", 5300, 450, false, false},
		{16, "2026-10-16 14:40", "Pizza Udvarnok 32cm", 2800, 200, false, false},
		{17, "2026-10-16 17:59", "Camemburger jalapeno nélkül.", 3890, 200, false, false},
		{18, "2026-10-16 19:20", "1db 32 cm Pizza Maffia sajt nelkul\n1db 32 cm Pizza Maffia (normal mindennel)", 2 * 3100, 400, false, false},
		{19, "2026-10-16 20:20", "Pizza Ungherese (32 cm) 1db\nFokhagyma krémleves 1db", 2750 + 1650, 200 + 150, false, false},
		{20, "2026-10-17 11:29", "Pizza Vadvirág (50 cm)\nTonhalsaláta", 5000 + 2690, 450 + 200, false, false},
		{21, "2026-10-18 15:29", "2 személyes Vadviràg tàl", 12500, 450, false, false},
		{22, "2026-10-18 17:02", "Maffia 50cm pizza csípős nélkül 1db\nHúsimádó 32cm 1db", 5300 + 3100, 450 + 200, false, false},
		{41, "2026-10-24 14:25", "A facebookon hirdetett hétvégi menüt szeretném megrendelni: 1 adag sajtkrémleves, Dijoni töltött karaj bundában petrezselymes párolt rizzsal, 1 adag desszert almás kelt palacsinta", 3990 + 1290, 550, false, false},
		{49, "2026-10-26 13:21", "Szabadon leírt rendelés:\n2 db Heti menüt kérek szépen!! – hétfő (okt. 26.), kétfogásos (2 400 Ft)\nLeves: Sajtkrémleves zsemlekockával\nFőétel: A) Rántottas tál (rántott karaj és rántott cukkini), karottás párolt rizs", 2 * 2400, 2 * 350, true, false},
		{51, "2026-10-27 10:05", "Szabadon leírt rendelés:\n2 db menüt kérek:\n1. húsleves + rántottas tál\n2. húsleves + rántottas tál + desszert", 2400 + 3100, 350 + 550, false, false},
		{53, "2026-10-27 12:52", "Szabadon leírt rendelés:\nHeti menü – kedd (okt. 27.), háromfogásos (3 100 Ft)\nLeves: Tárkonyos zöldségleves\nFőétel: A) Rántottas tál (rántott csirkecomb és rántott gomba), petrezselymes burgonya\nDesszert: a háromfogásos menü desszertje", 3100, 550, true, false},
		{57, "2026-10-28 09:49", "Szabadon leírt rendelés:\nNapi ajánlat – szerda (okt. 28.), kétfogásos (2 400 Ft)\nLeves: Húsleves finommetélttel\nFőétel: B) Bolognai spagetti, reszelt sajt", 2400, 350, true, false},
		{58, "2026-10-28 09:54", "Szabadon leírt rendelés:\nNapi ajánlat – szerda (okt. 28.), kétfogásos (2 400 Ft)\nLeves: Húsleves finommetélttel\nFőétel: A) Rántottas tál (rántott csirkemell és karfiol), párolt rizs, majonézes kukoricasaláta", 2400, 350, true, false},
		{60, "2026-10-29 12:03", "Szabadon leírt rendelés:\nNapi ajánlat – csütörtök (okt. 29.), kétfogásos (2 400 Ft)\nLeves: Magyaros bableves csipetkével\nFőétel: A) Rántottas tál (Cordon Bleu és rántott burgonyaszeletek), coleslaw saláta", 2400, 350, true, false},
		{61, "2026-10-29 12:11", "Szabadon leírt rendelés:\nNapi ajánlat – csütörtök (okt. 29.), háromfogásos (3 100 Ft)\nLeves: Magyaros bableves csipetkével\nFőétel: A) Rántottas tál (Cordon Bleu és rántott burgonyaszeletek), coleslaw saláta\nDesszert: a háromfogásos menü desszertje", 3100, 550, true, false},
		{65, "2026-10-30 09:35", "Szabadon leírt rendelés:\nNapi ajánlat – péntek (okt. 30.), kétfogásos (2 400 Ft)\nLeves: Paradicsomleves betűtésztával\nFőétel: C) Császármorzsa, sárgabaracklekvár\nNapi ajánlat - péntek (okt.30.), kétfogásos\n(2 400 Ft)\nLeves: Húsleves finommetélttel\nFőétel: A) Rántottas tál (rántott csirkemell és rántott sajt), rizi-bizi", 2 * 2400, 2 * 350, true, false},
		{66, "2026-10-30 11:41", "Szabadon leírt rendelés:\nNapi ajánlat – péntek (okt. 30.), kétfogásos (2 400 Ft)\nLeves: Paradicsomleves betűtésztával\nFőétel: A) Rántottas tál (rántott csirkemell és rántott sajt), rizi-bizi -", 2400, 350, true, false},
		{76, "2026-11-02 09:43", "Szabadon leírt rendelés:\nNapi ajánlat – hétfő (nov. 2.), kétfogásos (2 400 Ft)\nLeves: Frankfurti leves\nFőétel: A) Betyár batyu (töltött karaj savanyú káposztával, sült baconnel), házi fűszeres héjas steakburgonya", 2400, 350, true, false},
		{79, "2026-11-03 09:47", "Szabadon leírt rendelés:\nJó napot!Szeretnék kérni rántott csirkemellet rizzsel,uborkasalátát tejfölmentesen.Pizza 32cm,tejfölös alap,sonka sajt kukorica lilahagyma.Köszönöm szépen🙂", 3290 + 950 + 900 + 3350, 200 + 200 + 200, false, false},
		{80, "2026-11-03 10:22", "Szabadon leírt rendelés:\nNapi ajánlat – kedd (nov. 3.)\nLeves: Gyömbéres sütőtök-krémleves, levesgyöngy\nFőétel: A) Rántott csirkemell sonkával-sajttal besütve, francia saláta, párolt rizs\n+ desszert\n2 menüt kérek", 2 * 3100, 2 * 550, false, false},
		{81, "2026-11-03 13:30", "Szabadon leírt rendelés:\nNapi ajánlat – kedd (nov. 3.), háromfogásos (3 100 Ft)\nLeves: Húsleves csigatésztával\nFőétel: A) Rántott csirkemell sonkával-sajttal besütve, francia saláta, párolt rizs\nDesszert: Aranygaluska, vaníliasodó", 3100, 550, true, false},
		{85, "2026-11-04 11:14", "Szabadon leírt rendelés:\nNapi ajánlat – szerda (nov. 4.), kétfogásos (2 400 Ft)\nLeves: Tárkonyos szárnyasragu-leves\nFőétel: A) Rántott csirkecomb és rántott gomba, tartár, rizi-bizi\n2 adag menüt kérek", 2 * 2400, 2 * 350, true, false},
		{89, "2026-11-05 08:22", "Szabadon leírt rendelés:\nSziasztok. Menüt szeretnék: húsleves csigatésztával és aranygaluska. Köszönöm.", 2400, 350, false, false},
		{90, "2026-11-05 12:59", "Szabadon leírt rendelés:\nNapi ajánlat – csütörtök (nov. 5.), háromfogásos (3 100 Ft)\nLeves: Magyaros gombaleves csipetkével\nFőétel: B) Székelykáposzta, tejföl\nDesszert: Aranygaluska, vaníliasodó", 3100, 550, true, false},
		{97, "2026-11-07 15:56", "Szabadon leírt rendelés:\nSziasztok! Szeretnék kérni egy 2 személyes Udvarnok tálat, cigány pecsenye helyett szezámmagos csirkemell csíkokkal szeretném. Illetve ha van rántott karfiolotok akkor azt is szeretnék plusszban kérni rá és 2db Tartárt. Köszönöm szépen!", 11900 + 2*400, 450, false, true},
		{103, "2026-11-09 10:19", "Szabadon leírt rendelés:\nNapi ajánlat – hétfő (nov. 9.), háromfogásos (3 100 Ft)\nLeves: Fokhagymakrémleves zsemlekockával\nFőétel: B) Ázsiai csirkés-zöldséges tészta szezámmaggal (enyhén csípős)\nDesszert: Mákos guba, vaníliasodó", 3100, 550, true, false},
		{104, "2026-11-09 13:07", "Szabadon leírt rendelés:\nNapi ajánlat – hétfő (nov. 9.), kétfogásos (2 400 Ft)\nLeves: Húsleves finommetélttel\nFőétel: A) Tanyasi töltött szelet bundában (kolbászos-lecsós), párolt rizs", 2400, 350, true, false},
		{109, "2026-11-10 12:48", "Szabadon leírt rendelés:\nNapi ajánlat – kedd (nov. 10.), háromfogásos (3 100 Ft)\nLeves: Minestrone (olasz zöldségleves spagettivel)\nFőétel: B) Rakott karfiol cserépben sütve (darált hússal)\nDesszert: Almás kelt palacsinta, fahéjas cukorral", 3100, 550, true, false},
		{110, "2026-11-10 13:48", "Szabadon leírt rendelés:\nNapi ajánlat – kedd (nov. 10.), háromfogásos (3 100 Ft)\nLeves: Minestrone (olasz zöldségleves spagettivel)\nFőétel: A) Majorannás csirkemájjal töltött karaj rántva, rizi-bizi\nDesszert: Almás kelt palacsinta, fahéjas cukorral\nNapi ajánlat – kedd (nov. 10.), háromfogásos (3 100 Ft)\nLeves: Húsleves finommetélttel\nFőétel: B) Rakott karfiol cserépben sütve (darált hússal)\nDesszert: Almás kelt palacsinta, fahéjas cukorral", 2 * 3100, 2 * 550, true, false},
		{112, "2026-11-11 12:29", "Szabadon leírt rendelés:\nNapi ajánlat – szerda (nov. 11.), háromfogásos (3 100 Ft)\nLeves: Francia hagymaleves zsemlekockával\nFőétel: A) Cornflakes-es rántott csirkemell, burgonyapüré\nDesszert: Vaníliás tejberizs, fahéjas szilvaraguval", 3100, 550, true, false},
		{116, "2026-11-13 18:39", "Szabadon leírt rendelés:\nSziasztok, szeretnék egy Konyhafőnök kedvence Burgert és egy Vadvirág burgert. A Vadvirág burgerbe nem szeretnék Coleslaw salátát, illetve ha nem jár hozzá sült krumpli akkor azt is szeretnék 2 adagot. Nagyon szépen köszönöm!", 4590 + 3690, 400, false, false},
		// ugyanez az új burgerárakkal (nov. 17-től): Konyhafőnök Dupla marha box + Vadvirág Crispy box
		{1116, "2026-11-20 18:00", "szeretnék egy Konyhafőnök Dupla Burgert és egy Vadvirág burgert", 4590 + 3790, 400, false, false},
		{153, "2026-11-26 09:37", "Szabadon leírt rendelés:\nNapi ajánlat – csütörtök (nov. 26.), kétfogásos (2 400 Ft)\n\n2 adag menüt kérek, az alábbiak szerint:\n\n1. Leves: Húsleves finommetélttel\n   Főétel: A) Majoránnás csirkemájjal töltött csirkemell rántva, rizi-bizivel \n\n2. Leves: Baconös sütőtökkrémleves, zsemlekocka\n    Főétel: A) Majoránnás csirkemájjal töltött csirkemell rántva, rizi-bizivel", 2 * 2400, 2 * 350, true, false},
		{164, "2026-11-30 09:45", "Szabadon leírt rendelés:\nNapi ajánlat – hétfő (nov. 30.), háromfogásos (3 100 Ft)\nLeves: Édesburgonya-krémleves, szalámichips\nFőétel: A) Mátrai borzas szelet, fokhagymás tejföl, párolt rizs\n+ desszert", 3100, 550, true, false},
		{168, "2026-12-01 09:37", "Szabadon leírt rendelés:\nNapi ajánlat – kedd (dec. 1.), kétfogásos (2 400 Ft)\nmenü 1.:\nLeves: Húsleves finommetélttel\nFőétel: A) Őrségi csirkemell (gombával, sajttal töltve, rántva), házi steakburgonya\n\nmenü 2.:\nLeves: Frankfurti leves\nFőétel: A) Őrségi csirkemell (gombával, sajttal töltve, rántva), házi steakburgonya", 2 * 2400, 2 * 350, true, false},
		{130, "2026-11-18 16:12", "2 személyes udvarnok tàl", 11900, 450, false, false},
		// a mostani napi ajánlat, a weboldal szövegével
		{1200, "2026-12-01 10:00", "Szabadon leírt rendelés:\nNapi ajánlat – kedd (dec. 1.), kétfogásos (2 400 Ft)\nLeves: Frankfurti leves\nFőétel: A) Őrségi csirkemell (gombával, sajttal töltve, rántva), házi steakburgonya", 2400, 350, true, false},
	}
	for _, c := range cases {
		r := priceItems(c.text, day(c.at))
		if r.Food != c.food || r.Pack != c.pack || r.Exact != c.exact || (len(r.Unknown) > 0) != c.unknown {
			t.Errorf("#%d: étel %d, doboz %d, pontos %v, ismeretlen %q\n   kellene: %d, %d, %v, ismeretlen=%v\n   számolás: %q", c.id, r.Food, r.Pack, r.Exact, r.Unknown, c.food, c.pack, c.exact, c.unknown, r.Lines)
		}
	}
}
