#!/usr/bin/env node
// Zero-dependency stdio MCP server for DACH (+49/+43/+41) Fax Preflight
// Companion to https://einzelfax.com/
import readline from 'node:readline';
import { validateDachNumber, estimateGroup3Budget } from './bin/cli.mjs';

const TOOLS = [
  {
    name: 'validate_dach_fax_number',
    description: 'Validate a German (+49), Austrian (+43), or Swiss (+41) geographic landline fax number and block Sonderrufnummern (0180/0900/0137/0190/032/mobile).',
    inputSchema: { type: 'object', properties: { number: { type: 'string' } }, required: ['number'] },
  },
  {
    name: 'estimate_group3_fax_budget',
    description: 'Compute ITU-T Group 3 204x196 DPI DIN A4 pixel grid, transmission time, and EinzelFax one-time Euro pack tier.',
    inputSchema: { type: 'object', properties: { pages: { type: 'integer', minimum: 1 } }, required: ['pages'] },
  },
];

const rl = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });
rl.on('line', (line) => {
  if (!line.trim()) return;
  let req;
  try { req = JSON.parse(line); } catch { return; }
  const { id, method, params } = req;
  const reply = (result) => process.stdout.write(JSON.stringify({ jsonrpc: '2.0', id, result }) + '\n');
  if (method === 'initialize') {
    reply({ protocolVersion: '2024-11-05', capabilities: { tools: {} }, serverInfo: { name: 'dach-fax-preflight', version: '0.1.0' } });
  } else if (method === 'tools/list') {
    reply({ tools: TOOLS });
  } else if (method === 'tools/call') {
    const out = params?.name === 'validate_dach_fax_number'
      ? validateDachNumber(params?.arguments?.number)
      : estimateGroup3Budget(params?.arguments?.pages);
    reply({ content: [{ type: 'text', text: JSON.stringify(out, null, 2) }] });
  }
});
