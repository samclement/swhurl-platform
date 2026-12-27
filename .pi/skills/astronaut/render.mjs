import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import assert from 'node:assert/strict';

function shape(value, keys) {
  const allowed = new Set(keys.split(" "));
  for(const field of Object.keys(value)) assert(allowed.has(field),`Unsupported field: ${field}`);
}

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

function evidenceReader(commit, git) {
  const files = new Map();
  return refs => {
    assert(Array.isArray(refs) && refs.length, 'Evidence required');
    return refs.map(ref => {
      shape(ref,"kind path anchor");
      const {kind,path,anchor} = ref;
      assert(['docs','source','test'].includes(kind), 'Unknown evidence kind');
      fields({anchor}, 'anchor');
      assert.match(path, /^(?:[\w.-]+\/)*[\w.-]+$/);
      assert(!path.split('/').some(part => ['.', '..', 'secrets'].includes(part)));
      if (!files.has(path)) files.set(path, git('cat-file','blob',`${commit}:${path}`).split('\n'));
      const hits = files.get(path).flatMap((line,i) => line.includes(anchor) ? [i+1] : []);
      assert.equal(hits.length,1,`Expected one matching line in ${path}`);
      return {kind,location:`${path}:${hits[0]}`};
    });
  };
}

// Containment is a forest. Dependency cycles, in contrast, are allowed.
function roots(components) {
  const parents = new Map(components.map(c=>[c.id,c.parent]));
  const resolved = new Map();
  for (const c of components) {
    const path = new Set();
    let id = c.id;
    while (!resolved.has(id) && parents.has(id) && parents.get(id) !== undefined) {
      assert(!path.has(id),`Containment cycle at ${id}`);
      path.add(id);
      id = parents.get(id);
    }
    assert(parents.has(id),`Unknown parent ${id}`);
    const root = resolved.get(id) ?? id;
    resolved.set(id,root);
    for (const member of path) resolved.set(member,root);
  }
  return resolved;
}

export function compile(model, layout) {
  shape(model,"apiVersion id title revision scope components relationships journeys");
  assert.equal(model.apiVersion,'astronaut/v2');
  fields(model,'title scope');
  ids([model]); ids(model.journeys);
  assert.match(model.revision,/^[a-f0-9]{8,40}$/);
  const git = (...args)=>execFileSync('git',args,{encoding:'utf8',maxBuffer:5000000});
  const revision = git('rev-parse','--verify',`${model.revision}^{commit}`).trim();
  const evidence = evidenceReader(revision,git);
  const nodes = ids(model.components);
  const root = roots(model.components);
  const components = model.components.map(c=>{
    shape(c,"id name boundary parent evidence kind");
    if(c.kind!==undefined)fields(c,"kind");
    fields(c,'name boundary');
    return {id:c.id,name:c.name,kind:c.kind,boundary:c.boundary,parent:c.parent,root:root.get(c.id),
      evidence:c.evidence===undefined?[]:evidence(c.evidence)};
  });
  assert(Array.isArray(model.relationships));
  const links = model.relationships.length ? ids(model.relationships) : new Set();
  const relationships = model.relationships.map(r=>{
    shape(r,"id from to label evidence contract");
    if(r.contract!==undefined){
      shape(r.contract,"transfer requires failure");
      const keys=Object.keys(r.contract);
      assert(keys.length,`Empty contract on ${r.id}`);
      fields(r.contract,keys.join(" "));
    }
    fields(r,'label');
    assert(nodes.has(r.from)&&nodes.has(r.to),`Unknown endpoint on ${r.id}`);
    return {id:r.id,from:r.from,to:r.to,label:r.label,contract:r.contract,evidence:evidence(r.evidence)};
  });
  const journeys = model.journeys.map(j=>{
    shape(j,"id title intent steps");
    fields(j,'title intent');
    const occurrences = ids(j.steps);
    const steps = j.steps.map(s=>{
      shape(s,"id stage component action detail stop question links evidence retry");
      fields(s,'stage action detail stop question');
      assert(nodes.has(s.component),`Unknown component on ${s.id}`);
      assert(Array.isArray(s.links) && s.links.every(id=>links.has(id)),`Unknown link on ${s.id}`);
      const {id,stage,component,action,detail,stop,question} = s;
      const step = {id,stage,component,action,detail,stop,question,links:s.links,evidence:evidence(s.evidence)};
      if(s.retry!==undefined){
        shape(s.retry,"label to");
        fields(s.retry,'label to');
        assert(occurrences.has(s.retry.to),`Unknown return on ${s.id}`);
        step.retry={label:s.retry.label,to:s.retry.to};
      }
      return step;
    });
    return {id:j.id,title:j.title,intent:j.intent,steps};
  });
  const top = components.filter(c=>!c.parent).map(c=>c.id);
  const rows = layout ?? Array.from({length:Math.ceil(top.length/3)},(_,i)=>top.slice(i*3,i*3+3));
  assert(Array.isArray(rows)&&rows.every(row=>Array.isArray(row)&&row.length));
  assert.deepEqual(rows.flat().filter(id=>id!==null).sort(),top.sort(),'Layout must show every root exactly once');
  return {id:model.id,title:model.title,scope:model.scope,revision,components,relationships,journeys,rows};
}

export function render(model, widget=false, layout) {
  const data = compile(model,layout);
  const template = readFileSync(new URL('viewer.html',import.meta.url),'utf8');
  // Roam supplies its own CSP; its state bridge needs dynamic script evaluation.
  const page = widget ? template.replace(/<meta http-equiv="Content-Security-Policy"[^>]*>/, '') : template;
  return page.replace('/*MODEL*/', () => JSON.stringify(data).replaceAll('<','\\u003c'));
}
if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
  const read = path=>JSON.parse(readFileSync(path,'utf8'));
  const [model,layout] = process.argv.slice(2).filter(arg=>arg!=='--widget');
  process.stdout.write(render(read(model),process.argv.includes('--widget'),layout && read(layout)));
}
