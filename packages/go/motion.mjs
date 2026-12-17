import { packPrograms } from './pack.mjs';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { subpaths, write, area } from './masks.mjs';
import { shiftDown, BANDS } from './highlight.mjs';

export const selected = new Set('search bell bell-plus heart copy bookmark wifi wifi-off camera folder shuffle'.split(' '));

// Use the compiler shipped with the same Go module as the runtime. The
// temporary copy resolves its JS dependencies from this checkout.
export function programs(dir, root, here, ids) {
  const module = JSON.parse(execFileSync('go', ['mod', 'download', '-json', 'github.com/SoaringLabs/movo'], { cwd: dir }));
  if (module.Version !== 'v0.2.2' || !module.Dir) throw Error('Expected Movo v0.2.2');
  const tmp = fs.mkdtempSync(path.join(here, '.motion-'));
  try {
    const compiler = path.join(tmp, 'generate.mjs'), names = path.join(tmp, 'names'), output = path.join(tmp, 'icons.go');
    fs.copyFileSync(path.join(module.Dir, 'kubai/generate.mjs'), compiler);
    fs.writeFileSync(names, [...ids].join('\n'));
    execFileSync(process.execPath, [compiler, root, '--motion', output, names]);
    const code = fs.readFileSync(output, 'utf8');
    const symbols = new Map([...code.matchAll(/^\/\/ (\w+) creates a pose for ([\w-]+)\.$/gm)].map(([, go, id]) => [id, go]));
    for (const id of ids) if (!symbols.has(id)) throw Error('Missing pose for ' + id);
    return { code: packPrograms(code), symbols };
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
}

const attrs = /([:\w-]+)="([^"]*)"/g;
export const geometry = new Set('d transform r cx cy opacity stroke-dashoffset stroke-dasharray y stroke-width'.split(' '));

// Reserve independent poses for validation. Do not fit bindings to these.
const fit = [0, .13, .41, .5, .79, 1];
const holdout = [.037, .257, .499, .501, .673, .941];

function sample(def, frame, progress, active, out, probe) {
  const fields = new Map(), glyphs = new Map();
  const markup = frame(def, progress, active, out, el => {
    const name = el.getAttribute('data-n');
    if (!name) return;
    for (const [key, value] of el.attrs) {
      if (geometry.has(key)) fields.set(name + '.' + key, value);
    }
  }, probe, (key, template) => glyphs.set(key, template));
  return { progress, active, out, fields, glyphs, markup, values: [...markup.matchAll(attrs)].map(m => m[2]) };
}

function expand(template, fields) {
  return template.replace(/@([^@]+)@/g, (_, token) => {
    const [key, dy, part, region] = token.split(':');
    if (dy === 'glyph') return String(+(+fields.get(key) + Number(part)).toFixed(3));
    if (dy === 'optional') return fields.has(key) ? ' transform="' + fields.get(key) + '"' : '';
    if (part !== undefined) return clip(fields.get(key), +dy, +part, region);
    if (key === 'kbK.left' || key === 'kbK.right') {
      const sign = key === 'kbK.left' ? -1 : 1;
      return String(+(+fields.get('kbK.cx') + sign * fields.get('kbK.r')).toFixed(3));
    }
    const value = fields.get(key);
    if (value === undefined) throw Error('missing field ' + key);
    return dy ? shiftDown(value, +dy) : value;
  });
}

function clip(d, dy, index, region) {
  const sp = subpaths(dy ? shiftDown(d, dy) : d)[index];
  if (!sp) return region === 'icon' ? 'M0 -3H31V28H0Z' : '';
  const box = region === 'icon' ? 'M0 -3V28H31V-3Z' : region ? (area(sp) < 0 ? 'M-40 -40H71V69H-40Z' : 'M-40 -40V69H71V-40Z') : '';
  return box + write(sp);
}

export function inferBindings(def, target, frame, report = () => {}) {
  const dense = () => [...fit, ...Array.from({ length: 31 }, (_, i) => (i + 1) / 32)];
  const conflicts = [];
  try {
    return infer(def, target, frame, item => conflicts.push(item), fit);
  } catch (err) {
    if (err.message.endsWith(': changing template structure')) {
      // A disappearing filled path removes its highlight and corresponding mask.
      const poses = dense().map(v => sample(def, frame, v, false, false));
      const counts = new Set(poses.map(s => s.markup.match(/<(?:mask|clipPath) /g)?.length ?? 0));
      if (counts.size !== 2) throw err;
      for (const key of poses[0].fields.keys()) {
        if (!key.endsWith('.d')) continue;
        const groups = [false, true].map(on => poses.filter(s => Boolean(s.fields.get(key)) === on));
        if (!groups.every(g => g.length && g.every(s => s.markup.split('<').length === g[0].markup.split('<').length))) continue;
        conflicts.length = 0;
        const layouts = [false, true].map(on => infer(def, target, frame, item => conflicts.push(item),
          dense(), s => Boolean(s.fields.get(key)) === on));
        return '?' + key + '|' + layouts.join('|');
      }
    }
    if (!err.message.endsWith(': independent pose mismatch')) throw err;
    // Short pulses can fall entirely between the original fitting points.
    conflicts.length = 0;
    try {
      return infer(def, target, frame, item => conflicts.push(item),
        dense());
    } catch (retry) {
      if (retry.message.includes(': unbound ')) throw err;
      throw retry;
    }
  } finally {
    conflicts.forEach(report);
  }
}

function infer(def, target, frame, report, points, accept) {
  const collect = points => (def.tap ? [false, true] : [false]).flatMap(active =>
    [false, true].flatMap(out => points.map(v => sample(def, frame, v, active, out)))).filter(s => !accept || accept(s));
  const samples = collect(points), probes = new Map();
  const first = samples[0], fail = msg => { throw Error(target + '/' + def.name + ': ' + msg); };
  const shape = s => s.markup.replace(attrs, '$1=""');
  // Align omitted identity transforms by tag and attribute position.
  const optional = new Set();
  let align = s => s;
  if (samples.some(s => shape(s) !== shape(first))) {
    const tags = /<[^>]+>/g, positions = new Map();
    for (const s of samples) {
      let i = 0;
      for (const [tag] of s.markup.matchAll(tags)) {
        const pos = tag.indexOf(' transform="');
        if (pos >= 0) positions.set(i, [...tag.slice(0, pos).matchAll(attrs)].length);
        i++;
      }
    }
    align = s => {
      let i = 0, slot = 0;
      const markup = s.markup.replace(tags, tag => {
        const pos = positions.get(i++);
        if (pos !== undefined && !tag.includes(' transform="')) {
          const offset = pos ? [...tag.matchAll(attrs)][pos-1] : null;
          const at = offset ? offset.index + offset[0].length : tag.match(/^<[^ />]+/)?.[0].length;
          optional.add(slot + pos);
          tag = tag.slice(0, at) + ' transform="~"' + tag.slice(at);
        }
        slot += [...tag.matchAll(attrs)].length;
        return tag;
      });
      return { ...s, markup, values: [...markup.matchAll(attrs)].map(m => m[2]) };
    };
    for (let i = 0; i < samples.length; i++) Object.assign(samples[i], align(samples[i]));
  }
  const structure = shape(first);
  if (samples.some(s => shape(s) !== structure)) fail('changing template structure');
  const keys = new Set(samples.flatMap(s => [...s.fields.keys()]));
  let index = 0;
  const layout = first.markup.replace(/ ([:\w-]+)="[^"]*"/g, (whole, attr) => {
    const i = index++, values = samples.map(s => s.values[i]);
    if (values.every(v => v === values[0])) return whole;
    const candidates = new Map();
    for (const key of keys) {
      if (!key.endsWith('.' + attr)) continue;
      const raw = samples.map(s => s.fields.get(key));
      if (optional.has(i)) {
        if (raw.every((v, j) => (v ?? '~') === values[j])) candidates.set('@' + key + ':optional@', key);
        continue;
      }
      if (raw.some(v => v === undefined)) continue;
      if (raw.every((v, j) => v === values[j])) candidates.set('@' + key + '@', key);
      if (attr !== 'd') continue;
      // Native clip paths prepend the oppositely wound mask rectangle.
      for (const dy of [0, ...BANDS.map(b => b[0])]) {
        const paths = dy ? raw.map(d => shiftDown(d, dy)) : raw;
        const prefix = values[0].slice(0, values[0].length - paths[0].length);
        if (paths.every((d, j) => prefix + d === values[j]))
          candidates.set(prefix + '@' + key + (dy ? ':' + dy : '') + '@', key);
      }
    }
    if (attr === 'd') {
      for (const [key, template] of first.glyphs) {
        if (samples.every((s, j) => expand(template, s.fields) === values[j])) candidates.set(template, key);
      }
    }
    if (!candidates.size && attr === 'd' && target === 'nsgo') {
      for (const key of keys) {
        if (!key.endsWith('.d') || samples.some(s => !s.fields.has(key))) continue;
        const d = first.fields.get(key);
        for (const dy of [0, ...BANDS.map(b => b[0])]) {
          subpaths(d).forEach((sp, part) => {
            const path = clip(d, dy, part);
            if (!values[0].endsWith(path)) return;
            for (const region of ['', 'band', 'icon']) {
              const prefix = region ? '' : values[0].slice(0, -path.length);
              if (samples.every((s, j) => prefix + clip(s.fields.get(key), dy, part, region) === values[j])) {
                candidates.set(prefix + '@' + key + ':' + dy + ':' + part + (region ? ':' + region : '') + '@', key);
                break;
              }
            }
          });
        }
      }
    }
    if (attr === 'd' && first.fields.has('kbK.r')) {
      const prefix = values[0].match(/^M[^Z]+Z/)?.[0];
      const cut = s => {
        const x = +s.fields.get('kbK.cx'), y = s.fields.get('kbK.cy'), r = +s.fields.get('kbK.r');
        const left = +(x-r).toFixed(3), right = +(x+r).toFixed(3);
        return `M${left} ${y}A${r} ${r} 0 1 0 ${right} ${y}A${r} ${r} 0 1 0 ${left} ${y}Z`;
      };
      if (samples.every((s, j) => prefix + cut(s) === values[j]))
        candidates.set(prefix + 'M@kbK.left@ @kbK.cy@A@kbK.r@ @kbK.r@ 0 1 0 @kbK.right@ @kbK.cy@A@kbK.r@ @kbK.r@ 0 1 0 @kbK.left@ @kbK.cy@Z', 'kbK.r');
    }
    let choices = [...candidates.keys()];
    if (!choices.length) fail('unbound ' + attr + ' ' + values[0].slice(0, 90));
    if (choices.length > 1) {
      for (const key of new Set(candidates.values())) {
        if (!probes.has(key)) {
          // An identity transform or collapsed path can be empty at .41.
          const pose = samples.find(s => s.progress === .41 && s.fields.get(key))
            ?? samples.find(s => s.fields.get(key));
          if (!pose) fail('cannot probe ' + key);
          probes.set(key, align(sample(def, frame, pose.progress, pose.active, pose.out, key)));
        }
        const probe = probes.get(key);
        if (probe.markup.replace(attrs, '$1=""') !== structure) fail('probe changed structure ' + key);
        const expected = optional.has(i) ? (probe.values[i] === '~' ? '' : ' transform="' + probe.values[i] + '"') : probe.values[i];
        choices = choices.filter(choice => expand(choice, probe.fields) === expected);
      }
      report({ slot: i, attr, candidates: [...candidates.keys()], resolved: choices.length === 1 ? choices[0] : null });
      if (choices.length !== 1) fail('ambiguous slot ' + i + ': ' + [...candidates.keys()].join(', '));
    }
    return optional.has(i) ? choices[0] : ' ' + attr + '="' + choices[0] + '"';
  });
  if (!accept && !layout.includes('@')) fail('no moving attributes');
  for (const test of collect(holdout)) {
    if (expand(layout, test.fields) !== test.markup) fail('independent pose mismatch');
  }
  return layout;
}
