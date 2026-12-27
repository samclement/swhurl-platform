import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { render } from './render.mjs';

const example = () => JSON.parse(readFileSync(new URL('promotion.json', import.meta.url)));
test('promotion distinguishes proposing, merging and applying; evidence resolves', () => {
  const model = example();
  assert.deepEqual(model.steps.slice(-3).map(s => s.id), ['propose','merge','apply']);
  assert.match(model.steps[1].stop, /stale_review/);
  const html = render(model);
  assert.equal(html, render(example()));
  assert.match(html, /steps.go:462/);
  model.title = '</script><img src=x>';
  assert.ok(!render(model).includes(model.title));
});
for (const [name, mutate] of Object.entries({
  duplicate: m => m.steps.push(m.steps[0]),
  dangling: m => m.steps[0].component = 'absent',
  unsupported: m => m.steps[0].evidence = [],
  drift: m => m.steps[0].evidence[0].anchor = 'missing anchor!',
  traversal: m => m.steps[0].evidence[0].path = '../outside',
  revision: m => m.revision = 'HEAD'
})) test(`reject ${name}`, () => {
  const model = example(); mutate(model); assert.throws(() => render(model));
});
test('standalone locks down scripts; widget uses the host policy for its state bridge', () => {
  assert.match(render(example()), /Content-Security-Policy/);
  assert.doesNotMatch(render(example(), true), /Content-Security-Policy/);
});
test('system context maps real handoffs and a return path', () => {
  const model = example();
  const html = render(model);
  assert.match(html, /PR checks/);
  assert.match(html, /Production workload/);
  assert.equal(model.steps[1].retry.to, 'review');
  model.steps[1].retry.to = 'unknown';
  assert.throws(() => render(model));
  const other = example();
  other.steps[0].context.direction = 'unknown';
  assert.throws(() => render(other));
});
