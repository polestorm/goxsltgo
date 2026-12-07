# 0001 Zakres i kryteria gotowości

Status: **przyjęta** · 2026-12-07 (propozycja z sesji ksefbridge, poprawiona pomiarem etapu 0
— `docs/results/crd-usage.md`; zakres po pomiarze zaakceptował właściciel 2026-12-07).

## Kontekst

MF publikuje w CRD przy wielu wzorach arkusz `styl.xsl` (XSLT 1.0, wynik HTML) — oficjalną wizualizację pliku
XML. Rodzina go*go nie ma procesora XSLT (`goxmlgo`, `goxsdgo` i `goxadesgo` wprost wyłączają XSLT i XPath ze
swojego zakresu). Faktury FA(3) pokazujemy dziś własnym układem `goksefgo/ksefview`, niezależnym od arkusza MF.

## Decyzja (proponowana)

1. **Moduł `github.com/polestorm/goxsltgo`**, czyste Go, bez cgo; jedyna zależność: `goxmlgo` (drzewo XML) z tej
   samej rodziny.
2. **XSLT 1.0 i XPath 1.0**; XSLT 2.0/3.0 i XPath 2.0+ poza zakresem.
3. **Dwa etapy wydań**: v0.1 — podzbiór wystarczający dla arkuszy CRD (etap A, zakres z pomiaru); v1.0 — pełne
   XSLT 1.0 z testami zgodności (etap B).
4. **API** (szkic): `xsl, err := goxsltgo.Compile(stylesheet, goxsltgo.Options{Resolver: r})`;
   `html, err := xsl.Transform(doc, params)`. Arkusz kompilowany raz, używany wielokrotnie i współbieżnie.
5. **Bez sieci i bez rozszerzeń wykonujących kod**; import/include/document() przez `Resolver` wywołującego.
   Pomiar z 2026-12-07 pokazał, że `document()` jest potrzebne już w v0.1 (słowniki XSD krajów i walut w FA(3)).
6. **Zakres v0.1** według `docs/results/crd-usage.md`: pełna gramatyka XPath 1.0, funkcje, osie i instrukcje
   z listy „musi”; wszystko inne daje błąd kompilacji ze stałym kodem.
7. **Arkusz odniesienia: urzędowy `styl.xsl` faktur KSeF** (decyzja właściciela z 2026-12-07: „na razie bazujmy
   na xslt urzędowym do faktur z KSeF”). Kryterium blokujące v0.1 to FA(3); FA(2) (archiwalne faktury KSeF, te
   same cechy XSLT) idzie razem z nim. Pozostałe wzory korpusu (JPK_V7M(3), PIT-11(29), VAT-UE(5)) zostają jako
   testy dodatkowe, które nie blokują wydania.
8. **Biblioteka samodzielna.** Na razie nie dołączamy jej do xml.pro; ewentualnie trafi do ksefbridge (bez
   przesądzenia). API nie zakłada konkretnego wywołującego.

## Kryteria gotowości v0.1.0 (szkic)

| Kryterium | ROADIE |
|-----------|--------|
| wynik dla FA(3) i FA(2) na wszystkich próbkach równy wynikowi `xsltproc` w trzech warstwach ADR 0002 (drzewo wyniku i zapis HTML co do bajtu, wcięcia po normalizacji); pozostałe wzory korpusu raportowane, nieblokujące | R, D |
| korpus CRD w `testdata/` z manifestem i narzędziem pobierającym | O, R |
| limity: czas, głębokość rekursji, rozmiar wyniku; testy złośliwych arkuszy | E |
| fuzzing parsera XPath i wzorców według reguły rodziny (poza Makiem właściciela) | R |
| README z tabelą porównania (libxslt przez cgo, inne biblioteki Go) i metodologią | O |
| zero cgo, zależność tylko od `goxmlgo` | I |
