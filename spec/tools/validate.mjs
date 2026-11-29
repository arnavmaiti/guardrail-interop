// Validates the GIP JSON Schemas.
//
// 1. Every file in spec/examples/<version>/valid/ must validate.
// 2. Every file in spec/examples/<version>/invalid/ must fail validation.
// 3. Every JSON code block in the whitepaper's protocol sketch (section 7)
//    must validate, so the paper and the schemas cannot drift apart.
//
// The schema used for a file is chosen by its name prefix (discovery,
// request, verdict) or, for whitepaper blocks, by its keys.
import Ajv2020 from "ajv/dist/2020.js";
import addFormats from "ajv-formats";
import { readFileSync, readdirSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
const version = "v0.1";
const schemaDir = join(root, "spec", "schema", version);
const exampleDir = join(root, "spec", "examples", version);
const sketch = join(root, "whitepaper", "sections", "07-protocol-sketch.md");

// strictRequired is off: a "required" inside if/then that refers to a property
// defined at the top level is valid JSON Schema, which Ajv flags by default.
const ajv = new Ajv2020({ allErrors: true, strict: true, strictRequired: false });
addFormats(ajv);
for (const f of readdirSync(schemaDir).filter((n) => n.endsWith(".schema.json"))) {
  ajv.addSchema(JSON.parse(readFileSync(join(schemaDir, f), "utf8")));
}
const base = `https://raw.githubusercontent.com/arnavmaiti/guardrail-interop/main/spec/schema/${version}/`;
const validators = {
  discovery: ajv.getSchema(base + "discovery.schema.json"),
  request: ajv.getSchema(base + "check-request.schema.json"),
  verdict: ajv.getSchema(base + "verdict.schema.json"),
};

let failures = 0;
const check = (label, kind, doc, expectValid) => {
  const validate = validators[kind];
  if (!validate) {
    console.error(`FAIL ${label}: no schema for kind "${kind}"`);
    failures++;
    return;
  }
  const ok = validate(doc);
  if (ok === expectValid) {
    console.log(`ok   ${label} (${kind}, ${expectValid ? "valid" : "invalid as expected"})`);
  } else {
    failures++;
    console.error(`FAIL ${label} (${kind}): expected ${expectValid ? "valid" : "invalid"}`);
    if (!ok) console.error(ajv.errorsText(validate.errors, { separator: "\n     " }));
  }
};

const kindFromName = (name) => name.split(".")[0];
for (const [sub, expectValid] of [["valid", true], ["invalid", false]]) {
  for (const f of readdirSync(join(exampleDir, sub)).filter((n) => n.endsWith(".json")).sort()) {
    const doc = JSON.parse(readFileSync(join(exampleDir, sub, f), "utf8"));
    check(`${sub}/${f}`, kindFromName(f), doc, expectValid);
  }
}

const kindFromKeys = (doc) =>
  "gip_versions" in doc ? "discovery" : "phase" in doc ? "request" : "decision" in doc ? "verdict" : null;
const md = readFileSync(sketch, "utf8");
const blocks = [...md.matchAll(/```json\n([\s\S]*?)```/g)].map((m) => m[1]);
if (blocks.length === 0) {
  console.error("FAIL whitepaper: no JSON blocks found in section 7");
  failures++;
}
blocks.forEach((text, i) => {
  let doc;
  try {
    doc = JSON.parse(text);
  } catch (e) {
    console.error(`FAIL section 7 block ${i + 1}: not valid JSON (${e.message})`);
    failures++;
    return;
  }
  check(`section 7 block ${i + 1}`, kindFromKeys(doc), doc, true);
});

if (failures > 0) {
  console.error(`\n${failures} check(s) failed`);
  process.exit(1);
}
console.log("\nall checks passed");
