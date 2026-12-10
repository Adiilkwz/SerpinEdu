// Checks that en.json and ru.json contain the same translation keys and no empty texts,
// so that every interface text exists in both languages (FR-UI-01, NFR-USE-01).
import { readFileSync } from "node:fs";

const locales = ["en", "ru"];

function load(locale) {
  const url = new URL(`../messages/${locale}.json`, import.meta.url);
  return JSON.parse(readFileSync(url, "utf8"));
}

// Returns "Group.key" paths of all texts in a translation file.
function collect(node, prefix, out) {
  for (const [key, value] of Object.entries(node)) {
    const path = prefix ? `${prefix}.${key}` : key;
    if (value !== null && typeof value === "object") {
      collect(value, path, out);
    } else {
      out.set(path, value);
    }
  }
  return out;
}

const files = Object.fromEntries(locales.map((locale) => [locale, collect(load(locale), "", new Map())]));
const problems = [];

for (const locale of locales) {
  for (const other of locales) {
    if (other === locale) continue;
    for (const key of files[other].keys()) {
      if (!files[locale].has(key)) problems.push(`${locale}.json: missing "${key}"`);
    }
  }
  for (const [key, value] of files[locale]) {
    if (typeof value !== "string" || value.trim() === "") problems.push(`${locale}.json: empty "${key}"`);
  }
}

if (problems.length > 0) {
  for (const problem of problems) console.error(problem);
  process.exit(1);
}

console.log(`Translations OK: ${files.en.size} texts in each of ${locales.join(", ")}`);
