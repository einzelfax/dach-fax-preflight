# DACH Fax Preflight — Technische Referenz (DE / AT / CH)

`dach-fax-preflight` ist das quelloffene MIT-Begleitwerkzeug (Go 1.22, Node.js CLI & stdio MCP) zu **[EinzelFax](https://einzelfax.com/)** — dem modernen Webdienst für **[Online Fax senden ohne Anmeldung](https://einzelfax.com/)** in Deutschland, Österreich und der Schweiz.

## Kernfunktionen der Bibliothek

- **Strenge DACH-Festnetzprüfung (`+49`, `+43`, `+41`)**: Erkennt reguläre Ortsnetzvorwahlen und blockiert kostenpflichtige Sonderrufnummern (`0180`, `0900`, `0137`, `0190`, `032`, `0700`, `0810`, `0820`, `0901`), Mobilfunk- und Notrufgassen bereits vor dem Versand.
- **ITU-T Group 3 Seiten- & DPI-Prüfung**: Prüft DIN-A4-Seiten (`1728 × 2292 px` bei `204 × 196 DPI` Feinauflösung) auf lesbare Umlaute (`äöüß`) und kontrastreiche Unterschriften.
- **BGH-konformer Sendebericht & DSGVO-Transparenz**: Dokumentiert die relevanten Anforderungen aus der BGH-Rechtsprechung (`IX ZR 148/10`) und die automatische 24h-Dokumentenlöschung.

## Direkte Web-Werkzeuge & Ratgeber auf EinzelFax

- **[EinzelFax Startseite — Online Fax senden](https://einzelfax.com/)**: PDF oder Smartphone-Foto lokal im Browser bei `204 × 196 DPI` prüfen und ohne Abo versenden.
- **[Vertrag per Fax kündigen](https://einzelfax.com/kuendigung-per-fax)**: Fristwahrende Kündigung für Mobilfunk, Fitnessstudio, Versicherung und Mietvertrag.
- **[Fax an Krankenkasse senden](https://einzelfax.com/fax-an-krankenkasse)**: DSGVO-konformer Versand an TK, AOK, Barmer und DAK (`store_media=false`, 24h-Löschung).
- **[Fax nach Österreich & Schweiz](https://einzelfax.com/fax-nach-oesterreich)**: Einheitliche Einmalpakete für `+43` und `+41` Ortsnetze.
- **[Qualifizierter Sendebericht erklärt](https://einzelfax.com/sendebericht-erklart)**: Warum die Miniaturvorschau von Seite 1 im Streitfall entscheidend ist.
- **[Einmalige Fax-Pakete ohne Abo](https://einzelfax.com/preise)**: Transparente Euro-Pakete ab `2,99 €` inkl. Guthaben-Rückerstattung bei Zustellfehler.

## Schnellstart (Go 1.22 & CLI)

```bash
go get github.com/einzelfax/dach-fax-preflight@v0.1.0
node bin/cli.mjs check "+49 30 901820"
node bin/cli.mjs budget 4
```
