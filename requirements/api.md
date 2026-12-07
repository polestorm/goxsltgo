# Wymagania: API i błędy

Status: przyjęte

| Id | Wymaganie |
|---|---|
| API-001 | Każde wymaganie przyjęte ma test (`TestRequirementsCovered`). |
| API-002 | Błędy biblioteki to `*Error` ze stałym kodem z `docs/errors.md`; test sprawdza, że każda stała `Code*` jest w katalogu i odwrotnie. Komunikaty po angielsku nie są częścią kontraktu. |
| API-003 | Moduł buduje się z `CGO_ENABLED=0`; zależności to wyłącznie `goxpathgo` i (przez niego) `goxmlgo` tej samej rodziny (ADR 0004). |
| API-004 | Każdy eksportowany identyfikator ma komentarz dokumentacyjny po angielsku; główna droga użycia ma `Example`. |
