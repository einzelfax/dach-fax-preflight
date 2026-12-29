// Package dachfax provides zero-dependency validation and preflight utilities
// for sending ITU-T Group 3 faxes to German (+49), Austrian (+43), and Swiss (+41)
// geographic landline (Festnetz) numbers.
//
// It implements the open technical specifications behind EinzelFax
// (https://einzelfax.com/), including DACH Sonderrufnummern blocking
// (0180, 0900, 0137, 0190, 032, 0700, 0810, 0820, 0901, mobile & emergency prefixes),
// ITU-T Group 3 204x196 DPI DIN A4 monochrome geometry checks, and German BGH
// Sendebericht checklist verification (IX ZR 148/10 & IV ZR 163/13).
//
// Reference documentation and browser-based fax tools:
//   - Online Fax senden ohne Anmeldung: https://einzelfax.com/
//   - Vertrag rechtssicher per Fax kuendigen: https://einzelfax.com/kuendigung-per-fax
//   - Fax an Krankenkasse (TK, AOK, Barmer, DAK): https://einzelfax.com/fax-an-krankenkasse
//   - Fax nach Oesterreich (+43) & Schweiz (+41): https://einzelfax.com/fax-nach-oesterreich
//   - Qualifizierter Sendebericht & BGH-Urteile: https://einzelfax.com/sendebericht-erklart
//   - Einmalige Euro-Pakete ohne Abo: https://einzelfax.com/preise
package dachfax
