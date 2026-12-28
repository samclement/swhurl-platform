import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {compile, render} from './render.mjs';
const example=()=>JSON.parse(readFileSync(new URL('system.json',import.meta.url)));
test('one system, two journeys: moving main is not applying it',()=>{
  const m=example(), [promotion,staging]=m.journeys;
  assert.deepEqual(promotion.steps.slice(-3).map(s=>s.id), ['propose','merge','apply']);
  assert.match(promotion.steps[1].stop,/stale_review/);
  for(const journey of [promotion,staging]) assert(journey.steps.at(-1).links.includes('notify-flux'));
  const html=render(m);
  assert.equal(html,render(example()));
  assert.match(html,/steps.go:462/);
  assert.match(html,/Content-Security-Policy/);
  assert.doesNotMatch(render(m,true),/Content-Security-Policy/);
  m.title='</script><img src=x>';
  assert(!render(m).includes(m.title));
});
test('one function needs no infrastructure or edges; revisits have distinct step IDs',()=>{
  const m=example();m.components=m.components.slice(0,1);m.relationships=[];
  const s={...m.journeys[0].steps[0],component:m.components[0].id,links:[]};
  m.journeys=[{...m.journeys[0],steps:[s,{...s,id:'again'}]}];
  assert.equal(compile(m).journeys[0].steps.length,2);
});
test('deep containment does not require recursion or a fixed number of levels',()=>{
  const m=example();let parent=m.components[0].id;
  for(let i=0;i<5000;i++){
    const id=`unit-${i}`;m.components.push({id,name:id,boundary:'Code',parent});parent=id;
  }
  assert(compile(m).components.length>5000);
});
for(const [name,change] of Object.entries({
  duplicate:m=>m.components.push(m.components[0]),
  cycle:m=>m.components[0].parent=m.components[0].id,
  endpoint:m=>m.relationships[0].from='missing',
  link:(_,s)=>s.links=['missing'],
  occurrence:(_,s)=>s.component='missing',
  branch:(_,s)=>s.retry={to:'missing',label:'Lost'},
  evidence:(_,s)=>s.evidence=[],
  drift:(_,s)=>s.evidence[0].anchor='missing anchor!',
  traversal:(_,s)=>s.evidence[0].path='../outside',
  revision:m=>m.revision='HEAD'
}))test(`reject ${name}`,()=>{const m=example();change(m,m.journeys[0].steps[0]);assert.throws(()=>compile(m))});
test('reject silent loss of unsupported semantics or incomplete layouts',()=>{
  const m=example();
  assert.throws(()=>compile(m,[['flux']]));
  m.journeys[0].steps[1].alternative='silent';
  assert.throws(()=>compile(m));
});
test('bundled overview covers every top-level component',()=>{
  const layout=JSON.parse(readFileSync(new URL('overview.json',import.meta.url)));
  const data=compile(example(),layout);
  assert.deepEqual(data.rows,layout.rows);
  assert.equal(data.groups.length,6);
  assert.throws(()=>compile(example(),{...layout,groups:[...layout.groups,layout.groups[0]]}));
  layout.groups[1].members.push("missing");
  assert.throws(()=>compile(example(),layout));
});

test('connection consent and request authentication are different handoffs',()=>{
  const model=compile(example());
  const journey=model.journeys.find(j=>j.id==='connect');
  const edge=id=>model.relationships.find(r=>r.id===id);
  assert(journey.steps.some(s=>s.links.includes('consent')));
  assert(journey.steps.at(-1).links.includes('request'));
  assert.match(edge('consent').contract.failure,/pending/i);
  assert.match(edge('request').contract.failure,/401/);
  assert.match(edge('request').contract.requires,/audience/);
  assert(edge('consent').evidence.some(e=>e.kind==='source'));
  assert.equal(edge('review').contract,undefined);
});
for(const contract of [{}, {failure:' '},{unknown:'not checked'},null]){
  test(`reject malformed handoff ${JSON.stringify(contract)}`,()=>{
    const model=example();model.relationships[0].contract=contract;
    assert.throws(()=>compile(model));
  });
}

test('components carry architectural profiles independent of any one journey',()=>{
  const model=compile(example());
  const roots=model.components.filter(c=>!c.parent);
  for(const c of roots){
    assert(c.summary && c.technology, `Expected summary and technology on ${c.id}`);
    assert(c.responsibilities.length>=1, `Expected responsibilities on ${c.id}`);
  }
  const consoleUnit=model.components.find(c=>c.id==='console');
  assert(consoleUnit.interfaces.length>=1);
  assert(consoleUnit.evidence.length>=1);
});
for(const [name,patch] of Object.entries({
  emptySummary: c => c.summary = '  ',
  emptyTech: c => c.technology = '',
  emptyResponsibilities: c => c.responsibilities = [],
  badResponsibility: c => c.responsibilities = ['ok', ''],
  badInterfaces: c => c.interfaces = 'not-a-list'
})) test(`reject component profile ${name}`,()=>{
  const model=example(); patch(model.components[0]); assert.throws(()=>compile(model));
});
