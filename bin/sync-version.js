#!/usr/bin/env node

// Pone la versión de package.json en el frontmatter de cada SKILL.md (corre en `npm version`).
const fs = require('node:fs');
const path = require('node:path');

const { version } = require('../package.json');
const skillsDir = path.join(__dirname, '..', 'skills');
for (const name of fs.readdirSync(skillsDir)) {
  const skillPath = path.join(skillsDir, name, 'SKILL.md');
  const text = fs.readFileSync(skillPath, 'utf8');
  const next = text.replace(/^([ \t]*version:[ \t]*)"?[\d.]+"?/m, `$1${version}`);
  if (next !== text) fs.writeFileSync(skillPath, next);
  console.log(`${name}: ${version}`);
}
