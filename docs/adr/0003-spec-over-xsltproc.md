# 0003 Rekomendacja W3C przed `xsltproc` tam, gdzie się różnią; zakres instrukcji etapu A

Status: **proponowana** · 2026-12-07 (do decyzji właściciela; do tego czasu kod działa według punktów niżej).

## Kontekst

ADR 0002 przyjmuje `xsltproc` (libxml 2.9.13, libxslt 1.1.35) jako wyrocznię. Przypadki syntetyczne etapu A
(`testdata/cases`, czarna skrzynka, kodu libxslt nie czytamy) pokazały cztery miejsca, w których `xsltproc`
odbiega od tekstu rekomendacji XSLT 1.0 / XPath 1.0. Żadne z nich nie występuje w arkuszach CRD z korpusu:
FA(3), FA(2) i VAT-UE(5) dają wynik równy wyroczni we wszystkich trzech warstwach.

| Konstrukcja | Rekomendacja | `xsltproc` | goxsltgo |
|---|---|---|---|
| `$rtf = '12'`, gdzie `$rtf` to fragment drzewa wyniku o wartości tekstowej `12` | XSLT 11.1: fragment zachowuje się jak zbiór węzłów z jednym korzeniem, więc porównanie jak dla zbioru: `true` | `false` (przy tym `$rtf = 12` i `string($rtf) = '12'` dają `true`) | `true` |
| `xsl:copy` elementu, który dziedziczy deklarację przestrzeni nazw po przodku | XSLT 7.5: kopiowane są węzły przestrzeni nazw elementu, także dziedziczone | kopiuje tylko deklaracje z samego elementu | kopiuje wszystkie; zapis dokłada `xmlns:p` |
| liczba `123456789012` zamieniana na napis | XPath 4.2: zapis dziesiętny bez wykładnika | `1.23456789012e+11` | `123456789012` |
| `1 div 3` zamieniane na napis | XPath 4.2: tyle cyfr, ile trzeba do jednoznacznego odróżnienia od sąsiednich liczb IEEE 754 | 15 cyfr: `0.333333333333333` | `0.3333333333333333` |

Dodatkowo goxsltgo jest surowszy w jednym miejscu: nieznany element w przestrzeni nazw XSLT w treści szablonu
(`<xsl:frobnicate/>`) to błąd kompilacji `xslt-stylesheet`, a `xsltproc` wypisuje komunikat i kończy z kodem 0
(XSLT 1.0 §2.1 pozwala na to tylko w trybie zgodności w przód, `version` różne od `1.0`; ten tryb v0.1 nie
obsługuje).

## Decyzja (proponowana)

1. W tych miejscach goxsltgo trzyma się rekomendacji; przypadki syntetyczne porównywane z wyrocznią ich nie
   używają, a zachowanie według rekomendacji sprawdza `TestSpecWhereXsltprocDiffers` (wymaganie XSL-009).
   Nową różnicę dopisujemy do tabeli wyżej, zanim zmienimy przypadek testowy.
2. Tam, gdzie rekomendacja pozwala wybrać między błędem a naprawą (atrybut po dzieciach, `--` w komentarzu,
   `?>` w instrukcji przetwarzania, §7.1.3, §7.4, §7.3), wybieramy błąd `xslt-result-tree`, jak `xsltproc`.
   Tak samo przesłonięcie zmiennej lokalnej (§11.5) jest błędem przy kompilacji.
3. Etap A ma więcej niż 19 elementów z pomiaru, bo dodatkowe są tanie i wspólne z obsługą tamtych:
   `xsl:element`, `xsl:copy`, `xsl:comment`, `xsl:processing-instruction`, `xsl:message`, `xsl:fallback`,
   `xsl:include`, tryby i atrybut `priority`. Pełny XPath 1.0 (27 funkcji, 13 osi) zamiast 17 funkcji z pomiaru.
   Pozostałe elementy i funkcje (lista: `requirements/xslt.md`, XSL-007) dają `xslt-unsupported` i czekają na
   etap B.

## Skutki

- Wynik goxsltgo może się różnić od `xsltproc` dla arkuszy spoza korpusu, które używają powyższych konstrukcji;
  różnice są udokumentowane i mają test.
- Gdy właściciel zdecyduje inaczej (np. „zawsze jak `xsltproc`”), zmiana dotyczy `internal/xpath`
  (porównanie fragmentu, zapis liczby) i `xslt/exec.go` (`xsl:copy`), a przypadki z `TestSpecWhereXsltprocDiffers`
  przejdą do `testdata/cases`.
