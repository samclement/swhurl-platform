import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import assert from 'node:assert/strict';

function fields(object, keys) {
  for (const key of keys.split(' ')) {
    assert(typeof object[key] === 'string' && object[key].trim(), `Missing ${key}`);
  }
}
function ids(items) {
  assert(Array.isArray(items) && items.length, 'Expected nonempty list');
  const seen = new Set();
  for (const { id } of items) {
    assert.match(id, /^[a-z][a-z0-9-]*$/);
    assert(!seen.has(id), `Duplicate ${id}`);
    seen.add(id);
  }
  return seen;
}

export function render(model, widget = false) {
  assert.equal(model.apiVersion, 'astronaut/v1');
  fields(model, 'title intent');
  ids([model]);
  assert.match(model.revision, /^[a-f0-9]{8,40}$/);
  const git = (...args) => execFileSync('git', args, {encoding:'utf8', maxBuffer: 5000000});
  const commit = git('rev-parse','--verify',`${model.revision}^{commit}`).trim();
  const components = ids(model.components);
  for (const c of model.components) fields(c, 'boundary name');
  ids(model.steps);
  const files = new Map();
  const steps = model.steps.map(step => {
    fields(step, 'stage action detail stop question');
    assert(components.has(step.component), `Unknown component in ${step.id}`);
    assert(Array.isArray(step.evidence) && step.evidence.length, `No evidence for ${step.id}`);
    const evidence = step.evidence.map(({kind, path, anchor}) => {
      assert(['docs','source','test'].includes(kind), 'Unknown evidence kind');
      fields({anchor}, 'anchor');
      assert.match(path, /^(?:[\w.-]+\/)*[\w.-]+$/);
      assert(!path.split('/').some(part => ['.', '..', 'secrets'].includes(part)));
      if (!files.has(path)) files.set(path, git('cat-file','blob',`${commit}:${path}`).split('\n'));
      const hits = files.get(path).flatMap((line,i) => line.includes(anchor) ? [i+1] : []);
      assert.equal(hits.length, 1, `Expected a unique anchor in ${path} for ${step.id}`);
      return {kind, location:`${path}:${hits[0]}`};
    });
    const {id, stage, component, action, detail, stop, question} = step;
    return {id, stage, component, action, detail, stop, question, evidence};
  });
  const {id, title, intent} = model;
  const data = {id, title, intent, revision:commit, steps,
    components:model.components.map(({id,name,boundary}) => ({id,name,boundary}))};
  const template = readFileSync(new URL('viewer.html',import.meta.url),'utf8');
  // Roam supplies its own CSP; its state bridge needs dynamic script evaluation.
  const page = widget ? template.replace(/<meta http-equiv="Content-Security-Policy"[^>]*>/, "") : template;
  return page.replace('/*MODEL*/', () => JSON.stringify(data).replaceAll('<','\\u003c'));
}
if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
  process.stdout.write(render(JSON.parse(readFileSync(process.argv[2], "utf8")), process.argv[3] === "--widget"));
}
