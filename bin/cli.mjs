#!/usr/bin/env node
// Zero-dependency DACH (+49/+43/+41) Festnetz & Sonderrufnummern fax preflight CLI
// Companion open-source utility for https://einzelfax.com/

export const BLOCKED_PREFIXES = {
  DE: ['110', '112', '115', '116', '137', '180', '190', '32', '700', '800', '900', '15', '16', '17'],
  AT: ['112', '122', '133', '144', '650', '660', '664', '670', '676', '680', '681', '688', '699', '800', '810', '820', '900', '901', '930', '931'],
  CH: ['112', '117', '118', '144', '74', '75', '76', '77', '78', '79', '800', '840', '842', '844', '848', '900', '901', '906'],
};

const CITIES = {
  DE: { '30': 'Berlin', '40': 'Hamburg', '69': 'Frankfurt am Main', '89': 'Muenchen', '211': 'Duesseldorf', '221': 'Koeln', '711': 'Stuttgart' },
  AT: { '1': 'Wien', '316': 'Graz', '512': 'Innsbruck', '662': 'Salzburg', '732': 'Linz' },
  CH: { '21': 'Lausanne', '22': 'Genf', '31': 'Bern', '44': 'Zuerich', '61': 'Basel' },
};

export function validateDachNumber(raw) {
  let s = String(raw ?? '').trim().replace(/^00/, '+').replace(/[^+\d]/g, '');
  if (!s) return { valid: false, reason: 'Leere Rufnummer.' };
  if (s.startsWith('0') && !s.startsWith('00')) s = `+49${s.slice(1)}`;
  let country = null;
  let national = '';
  if (s.startsWith('+49')) { country = 'DE'; national = s.slice(3); }
  else if (s.startsWith('+43')) { country = 'AT'; national = s.slice(3); }
  else if (s.startsWith('+41')) { country = 'CH'; national = s.slice(3); }
  else return { valid: false, blockedRule: 'non_dach', reason: 'Nur Festnetznummern in DE (+49), AT (+43) und CH (+41).' };

  if (national.length < 6 || national.length > 13) {
    return { valid: false, country, blockedRule: 'invalid_length', reason: `Ungueltige Laenge (${national.length} Ziffern).` };
  }
  for (const bad of BLOCKED_PREFIXES[country]) {
    if (national.startsWith(bad)) {
      return { valid: false, country, blockedRule: `0${bad}`, reason: `Sonder-, Mobilfunk- oder Notrufnummer (0${bad}...) gesperrt.` };
    }
  }
  let cityHint = '';
  for (const len of [3, 2, 1]) {
    const p = national.slice(0, len);
    if (CITIES[country][p]) { cityHint = CITIES[country][p]; break; }
  }
  return { valid: true, country, e164: `${s.slice(0, 3)}${national}`, cityHint, reason: 'Gueltige DACH-Festnetz-Faxnummer.' };
}

export function estimateGroup3Budget(pages = 1) {
  const n = Math.max(1, Math.floor(Number(pages) || 1));
  const pack = n <= 5 ? 'Einzel-Fax (1-5 Seiten, 2,99 EUR)' : n <= 15 ? '3er-Paket (bis 15 Seiten, 7,99 EUR)' : 'Buero-Paket (bis 50 Seiten, 19,99 EUR)';
  return { pages: n, dpi: '204x196', dinA4Px: '1728x2292', estSeconds14k4: n * 28, recommendedPack: pack, url: 'https://einzelfax.com/preise' };
}

import { realpathSync } from "node:fs";
import { pathToFileURL } from "node:url";
if (process.argv[1] && import.meta.url === pathToFileURL(realpathSync(process.argv[1])).href) {
  const [cmd, arg] = process.argv.slice(2);
  if (cmd === 'check' && arg) console.log(JSON.stringify(validateDachNumber(arg), null, 2));
  else if (cmd === 'budget') console.log(JSON.stringify(estimateGroup3Budget(arg || 1), null, 2));
  else console.log('Usage: dach-fax-preflight check "+49 30 901820" | budget 3');
}
