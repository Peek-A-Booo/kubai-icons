import test from 'node:test';
import assert from 'node:assert/strict';
import { inferBindings } from '../motion.mjs';

const icon = { name: 'test' };
// The same two scalar curves drive different elements. Only perturbation
// reveals which one the output actually uses.
function fixture(output) {
  return (_, progress, active, out, collect, probe) => {
    const values = {};
    for (const name of ['first', 'second']) {
      const value = String(progress + (probe === name + '.cx' ? .125 : 0));
      collect({ getAttribute: () => name, attrs: new Map([['cx', value]]) });
      values[name] = value;
    }
    return '<circle cx="' + output(values, progress, out) + '"/>';
  };
}

test('tracks the actual source even when the first candidate always agrees', () => {
  const report = [];
  const layout = inferBindings(icon, 'test', fixture(values => values.second), item => report.push(item));
  assert.equal(layout, '<circle cx="@second.cx@"/>');
  assert.deepEqual(report[0].candidates, ['@first.cx@', '@second.cx@']);
  assert.equal(report[0].resolved, '@second.cx@');
});

test('rejects indistinguishable origins', () => {
  const report = [];
  const ambiguous = (_, v, a, out, collect) => fixture(values => values.first)(_, v, a, out, collect);
  assert.throws(() => inferBindings(icon, 'test', ambiguous, item => report.push(item)), /ambiguous slot/);
  assert.equal(report[0].resolved, null);
});

test('rejects a dependency that changes between fitting samples', () => {
  const drift = fixture((values, v, out) => out && v > .2 && v < .3 ? '99' : values.first);
  assert.throws(() => inferBindings(icon, 'test', drift), /independent pose mismatch/);
});

test('probes an alternate pose when the identity transform is empty', () => {
  const frame = (_, progress, active, out, collect, probe) => {
    let transform;
    for (const name of ['first', 'second']) {
      transform = progress === .41 ? '' : 'translate(' + (progress + (probe === name + '.transform' ? .125 : 0)) + ')';
      collect({ getAttribute: () => name, attrs: new Map([['transform', transform]]) });
    }
    return '<g transform="' + transform + '"/>';
  };
  assert.equal(inferBindings(icon, 'test', frame), '<g transform="@second.transform@"/>');
});

test('keeps omitted identity transforms distinct from explicit attributes', () => {
  const frame = (_, v, active, out, collect) => {
    const value = 'rotate(' + v + ')';
    collect({ getAttribute: () => 'wing', attrs: new Map(v ? [['transform', value]] : []) });
    return v ? '<path transform="' + value + '" fill="red"/>' : '<path fill="red"/>';
  };
  assert.equal(inferBindings(icon, 'test', frame), '<path@wing.transform:optional@ fill="red"/>');
});

test('recovers short pulses without fitting the independent validation poses', () => {
  const frame = (_, v, active, out, collect) => {
    const value = String(v > .2 && v < .3 ? v : 0);
    collect({ getAttribute: () => 'lamp', attrs: new Map([['opacity', value]]) });
    return '<g opacity="' + value + '"/>';
  };
  // A second moving field ensures the initial template reaches validation.
  const animated = (...args) => frame(...args).replace('/>', ' cx="' + args[1] + '"/>');
  const wrapped = (_, v, a, out, collect) => {
    collect({ getAttribute: () => 'body', attrs: new Map([['cx', String(v)]]) });
    return animated(_, v, a, out, collect);
  };
  assert.equal(inferBindings(icon, 'test', wrapped), '<g opacity="@lamp.opacity@" cx="@body.cx@"/>');
});

test('normalizes H and V inside a native clip while retaining its box', () => {
  const frame = (_, v, active, out, collect) => {
    collect({ getAttribute: () => 'bar', attrs: new Map([['d', 'M1 2H' + v + 'V4Z']]) });
    return '<path d="M0 0H8V8ZM1 2L' + v + ' 2L' + v + ' 4Z"/>';
  };
  assert.equal(inferBindings(icon, 'nsgo', frame), '<path d="M0 0H8V8Z@bar.d:0:0@"/>');
});
