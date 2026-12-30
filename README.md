# DACH Fax Preflight (`@einzelfax/dach-fax-preflight`)

Zero-dependency **Go 1.22 library**, **Node.js CLI**, and **stdio MCP server** for validating German (`+49`), Austrian (`+43`), and Swiss (`+41`) geographic landline (`Festnetz`) fax numbers, blocking expensive `Sonderrufnummern` (`0180`, `0900`, `0137`, `0190`, `032`, `0700`, `0810`, `0820`, `0901`, mobile & emergency ranges), calculating ITU-T Group 3 `204×196 DPI` DIN A4 monochrome geometry, and auditing German BGH `Sendebericht` requirements (`IX ZR 148/10`, `IV ZR 163/13`).

Built as the open-source companion toolkit for **[EinzelFax](https://einzelfax.com/)** — *einmalig online Fax senden ohne Anmeldung oder Abo (DE/AT/CH)*.

## Live Web Tools & German Guides

- **[Online Fax senden ohne Anmeldung (EinzelFax)](https://einzelfax.com/)** — Upload PDF/photos, check live `204×196 DPI` B&W clarity, and send one-time DACH faxes without a subscription.
- **[Vertrag per Fax kündigen](https://einzelfax.com/kuendigung-per-fax)** — Fristwahrende Kündigung für Mobilfunk, Fitnessstudio, Mietvertrag & Versicherung.
- **[Fax an Krankenkasse (TK, AOK, Barmer, DAK)](https://einzelfax.com/fax-an-krankenkasse)** — DSGVO-konformer Versand mit `store_media=false` und 24h-Löschung.
- **[Fax nach Österreich (+43) & Schweiz (+41)](https://einzelfax.com/fax-nach-oesterreich)** — DACH-Vorwahlen und automatische Sonderrufnummern-Sperre.
- **[Qualifizierter Sendebericht erklärt](https://einzelfax.com/sendebericht-erklart)** — BGH-Rechtsprechung (`Indizwirkung` & `sekundäre Darlegungslast`) mit Miniaturvorschau von Seite 1.
- **[Einmalige Euro-Pakete ohne Abo](https://einzelfax.com/preise)** — Transparente Pakete ab `2,99 €` mit automatischer Guthaben-Rückerstattung bei Zustellfehler.

## Quick Start

### Go 1.22

```bash
go get github.com/einzelfax/dach-fax-preflight@v0.1.0
```

```go
res := dachfax.ValidateDACHNumber("+49 30 901820")
// res.Valid == true, res.Country == "DE", res.CityHint == "Berlin"

blocked := dachfax.ValidateDACHNumber("0180 5 123456")
// blocked.Valid == false, blocked.BlockedRule == "0180"
```

### Node CLI & MCP Server

```bash
node bin/cli.mjs check "+49 30 901820"
node bin/cli.mjs check "+43 1 531150"
node bin/cli.mjs budget 3
node mcp-server.mjs
```

## Reference Mirrors & Verification

- **GitHub Pages (DACH Fax Reference)**: https://einzelfax.github.io/dach-fax-preflight/
- **Go Package Docs (`pkg.go.dev`)**: https://pkg.go.dev/github.com/einzelfax/dach-fax-preflight
- **Supply-Chain Security (`socket.dev`)**: https://socket.dev/go/package/github.com/einzelfax/dach-fax-preflight

## License

MIT License — see [LICENSE](./LICENSE).

- **Telegraph Technical Reference (DE)**: https://telegra.ph/DACH-Fax-Preflight-Sonderrufnummern-204x196-DPI--BGH-Sendebericht-12-29
- **Mataroa Engineering Post (DE, Dofollow)**: https://einzelfaxde.mataroa.blog/blog/dach-online-fax-architektur-sonderrufnummern-schutz-204x196-dpi-bgh-sendebericht/

## Dokumentation & Spiegel (Live Mirrors)

- **Read the Docs (DE)**: https://dach-fax-preflight.readthedocs.io/de/latest/
- **Technik-Notizen (Blogger)**: https://einzelfax-notes.blogspot.com/2026/12/qualifizierter-sendebericht-0180.html
- **Glama MCP Verzeichnis**: https://glama.ai/mcp/servers/einzelfax/dach-fax-preflight
- **WebsiteLaunches Profil**: https://websitelaunches.com/site/einzelfax.com
