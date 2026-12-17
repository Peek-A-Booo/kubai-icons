// Generates the icon data of the Go packages, packages/mygo and packages/nsgo, from the icons in this repository.
//
//   node packages/go/generate.mjs [--target mygo|nsgo] [--only folder,abacus] [--check]
//
// Written by houko (小莫) for Kubai Icons for MyGo (github.com/yldm-tech/mygo-kubai-icons, MIT) and moved here with the package.
//
// Layered uses compressed family layouts and individually linked Movo programs.
// NSGo does not draw masks either: for NSGo the masks become clip paths (masks.mjs).
//
// Neither MyGo nor NSGo draws SVG filters, so the markup leaves them out. The inner highlight becomes bands of white under masks (highlight.mjs). The drop shadow the Go side casts itself: the markup is split into layers at the parts that cast it (layers.mjs), and the runtime draws them in order with each shadowed layer's shadow under it, in MyGo from the layer's pixels and in NSGo with the canvas's shadow. MyGo does not draw SVG text either, so for MyGo each <text> becomes glyph outlines from glyphs.json; NSGo draws text with the platform's text engine and keeps it.
//
// The framework-free part of the runtime, packages/go/shared, is copied into each package as *_gen.go files.

import { inferBindings, programs, selected, geometry } from './motion.mjs';
import { flatFiles } from './flat.mjs';
import { createHash } from 'node:crypto';
import { createInterface } from "node:readline";
import fs from 'node:fs';
import zlib from 'node:zlib';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
import { masksToClips } from './masks.mjs';
import { highlightsToMasks } from './highlight.mjs';
import { layerMarkup } from './layers.mjs';

const PHASE = Symbol.for('kubai-icons.phase');

const args = process.argv.slice(2);
const opt = (name, fallback) => {
  const i = args.indexOf(`--${name}`);
  return i >= 0 ? args[i + 1] : fallback;
};
const here = path.dirname(new URL(import.meta.url).pathname);
const upstream = path.resolve(opt('upstream', path.join(here, '../..')));
const only = opt('only') ? new Set(opt('only').split(',')) : null;
const check = args.includes('--check');

// The packages generated into: each a Go module in packages/, and how it draws text.
const TARGETS = {
  mygo: { dir: path.join(upstream, 'packages/mygo'), module: 'github.com/kubai087/kubai-icons/packages/mygo', glyphText: true, clipMasks: false },
  nsgo: { dir: path.join(upstream, 'packages/nsgo'), module: 'github.com/kubai087/kubai-icons/packages/nsgo', glyphText: false, clipMasks: true }
};
const targetNames = opt('target') ? [opt('target')] : Object.keys(TARGETS);
for (const t of targetNames) if (!TARGETS[t]) throw new Error(`unknown --target ${t}: ${Object.keys(TARGETS).join(' or ')}`);

const load = async (rel) => (await import(pathToFileURL(path.join(upstream, rel)).href));
const { lineMarkup, LINE_VARIANTS } = await load('packages/core/src/line.js');
const { duoMarkup } = await load('packages/core/src/duotone.js');
const { interp } = await load('packages/core/src/motion.js');
const { renderInner, parse, serialize } = await load('packages/core/src/render.js');
const { withBadge, withSlash, BADGE_TONE } = await load('packages/core/src/compose.js');
const pkg = JSON.parse(fs.readFileSync(path.join(upstream, 'packages/core/package.json'), 'utf8'));
const categories = JSON.parse(fs.readFileSync(path.join(upstream, 'icons/categories.json'), 'utf8'));

// ---------- The icon list: bases, then each base's badged and slashed composites ----------
const list = (dir) => fs.readdirSync(path.join(upstream, dir)).filter((n) => n.endsWith('.js') && !n.startsWith('_')).sort();
const bases = [];
for (const n of list('icons')) bases.push((await load(`icons/${n}`)).default);
const badges = new Map();
for (const n of list('badges')) {
  const b = (await load(`badges/${n}`)).default;
  badges.set(b.name, b);
}
const slash = (await load('badges/_slash.js')).default;
const icons = [];
for (const base of bases) {
  icons.push({ def: base, base });
  for (const v of base.variants || []) {
    const badge = badges.get(v);
    if (!badge) throw new Error(`${base.name}: unknown badge "${v}"`);
    icons.push({ def: withBadge(base, badge), base, badge });
  }
  if (base.off) icons.push({ def: withSlash(base, slash), base, badge: slash });
}

// ---------- Markup for one moment of the motion ----------
const walk = (node, fn) => {
  for (const c of node.children) if (typeof c !== 'string') { fn(c); walk(c, fn); }
};
// MyGo does not draw SVG text: each <text> becomes a path of glyph outlines from glyphs.json, in its place and with its other attributes.
const glyphs = JSON.parse(fs.readFileSync(new URL('./glyphs.json', import.meta.url), 'utf8'));
const TEXT_ONLY = new Set(['x', 'y', 'text-anchor', 'font-size', 'font-weight', 'font-family']);
function textToPath(node, glyph) {
  node.children = node.children.map((el) => {
    if (typeof el === 'string') return el;
    if (el.tag !== 'text') { textToPath(el, glyph); return el; }
    const str = el.children.filter((c) => typeof c === 'string').join('');
    const size = +(el.getAttribute('font-size') || 16), k = size / 1000;
    const chars = [...str].map((ch) => {
      const g = glyphs[ch];
      if (!g) throw new Error(`no glyph for "${ch}" in packages/go/glyphs.json: add it to packages/mygo/gen/glyphs`);
      return g;
    });
    const width = chars.reduce((s, g) => s + g.advance * k, 0);
    const anchor = el.getAttribute('text-anchor');
    let pen = +(el.getAttribute('x') || 0) - (anchor === 'middle' ? width / 2 : anchor === 'end' ? width : 0);
    const y = +(el.getAttribute('y') || 0);
    let d = '', template = '';
    const name = el.getAttribute('data-n');
    for (const g of chars) {
      const x0 = pen;
      // Retain the unrounded glyph offsets when the baseline is animated.
      if (glyph && name) template += g.d.replace(/(-?[\d.]+) (-?[\d.]+)/g,
        (_, gx, gy) => `${f3(x0 + gx * k)} @${name}.y:glyph:${gy * k}@`);
      d += g.d.replace(/(-?[\d.]+) (-?[\d.]+)/g, (_, gx, gy) => `${f3(x0 + gx * k)} ${f3(y + gy * k)}`);
      pen += g.advance * k;
    }
    if (template) glyph(name + '.y', template);
    el.tag = 'path';
    el.children = [];
    for (const a of TEXT_ONLY) el.removeAttribute(a);
    el.attrs = new Map([['d', d], ...el.attrs]);
    return el;
  });
}
const f3 = (n) => +n.toFixed(3);

// glyphText says whether text becomes glyph outlines (MyGo) or stays text (NSGo), and clipMasks whether masks become clip paths (NSGo); they are set for each target before its icons are built. unmasked collects the icons whose masks have no clip path.
let glyphText = true, clipMasks = false;
const unmasked = new Set();
const make = (tag, attrs, children) => {
  const el = parse(`<${tag}${Object.entries(attrs).map(([k, v]) => ` ${k}="${v}"`).join('')}/>`).children[0];
  el.children = children;
  return el;
};

// Marks the groups that cast the drop shadow, for layerMarkup.
const SHADOWED = 'data-shadow';

// Perturb after closeSeams establishes the topology. Propagate the same
// dependencies as the Web controller before applying toolkit transforms.
function probeField(tree, key) {
  const [name, attr] = key.split('.');
  const nodes = [];
  walk(tree, el => nodes.push(el));
  const el = nodes.find(node => node.getAttribute('data-n') === name);
  const before = el?.getAttribute(attr);
  if (!before) throw Error('cannot probe ' + key);
  const perturb = x => String(+(+x + .125).toFixed(3));
  const changed = attr === 'd' ? before.replace(/M(-?[\d.]+)/g, (_, x) => 'M' + perturb(x))
    : before.replace(/-?\d+(?:\.\d+)?/, perturb);
  el.setAttribute(attr, changed);
  const over = el.getAttribute('data-over');
  if (over && (attr === 'd' || attr === 'transform')) {
    for (const node of nodes) if (node.getAttribute('data-under') === over) node.setAttribute(attr, changed);
  }
  const id = el.getAttribute('mask')?.slice(5, -1);
  if (attr === 'd' && id) {
    const mask = nodes.find(node => node.tag === 'mask' && node.getAttribute('id') === id);
    const path = mask?.children.find(node => node.tag === 'path');
    if (path?.getAttribute('d') === before) path.setAttribute('d', changed);
  }
}

function frame(def, v, active, out, fields, probe, glyph) {
  globalThis[PHASE] = out ? { out: true, e: 1 - v } : { out: false, e: v };
  try {
    const rendered = parse(renderInner(def, { k: 'K', progress: v, state: active ? { active: true } : {}, paint: 'template', names: Boolean(fields) }));
    if (probe) probeField(rendered, probe);
    if (fields) walk(rendered, fields);
    highlightsToMasks(rendered, make, 'K');
    if (glyphText) textToPath(rendered, glyph);
    if (clipMasks && masksToClips(rendered, make).length) unmasked.add(def.name);
    walk(rendered, (el) => {
      if (fields) {
        for (const key of ['data-n', 'data-under', 'data-over']) el.removeAttribute(key);
      }
      if (/^url\(#sh-/.test(el.getAttribute('filter') || '')) el.setAttribute(SHADOWED, '');
      el.removeAttribute('filter');
      if (glyphText) el.removeAttribute('font-family');
      if (el.tag === 'defs') el.children = el.children.filter((d) => typeof d === 'string' || d.tag !== 'filter');
    });
    return layerMarkup(rendered, SHADOWED, serialize);
  } finally {
    globalThis[PHASE] = undefined;
  }
}

// ---------- Go source ----------
const INITIALISMS = new Set(['api', 'ascii', 'cpu', 'css', 'dns', 'eof', 'faq', 'gps', 'gpu', 'html', 'http', 'https', 'id', 'ip', 'json', 'pdf', 'qr', 'ram', 'rss', 'sql', 'ssh', 'tcp', 'tv', 'ui', 'uri', 'url', 'usb', 'vpn', 'xml', 'ai', 'nfc', 'sms']);
function goName(name) {
  const parts = name.split('-');
  let s = '';
  for (let i = 0; i < parts.length; i++) {
    const p = parts[i];
    if (i && /^\d/.test(p) && /\d$/.test(parts[i - 1])) s += '_';
    s += INITIALISMS.has(p) ? p.toUpperCase() : p.charAt(0).toUpperCase() + p.slice(1);
  }
  return /^\d/.test(s) ? 'Icon' + s : s;
}
// Go source has no binary literals; base64 in a raw string is the most compact text form.
const goBlob = (buf) => {
  const b = buf.toString('base64');
  const lines = [];
  for (let i = 0; i < b.length; i += 120) lines.push(b.slice(i, i + 120));
  return '`\n' + lines.join('\n') + '`';
};

// zlib builds differ in the bytes they compress the same data to, from one machine to another. A blob whose data is unchanged keeps the bytes the file already holds, so that generating on any machine changes only the data that changed, and --check compares data, not bytes.
const BLOB = /^(.*)`\n([A-Za-z0-9+/=\n]+)`/gm;
// Share common SVG syntax across families without linking a complete icon.
function layoutDictionary(families) {
  const counts = new Map();
  for (const { members } of families.values()) for (const { data } of members) {
    for (const [tag] of data.matchAll(/<[^>]+>/g)) {
      const fragment = tag.replace(/ d="[^"]+"/g, ' d=""');
      counts.set(fragment, (counts.get(fragment) ?? 0) + 1);
    }
  }
  const tags = [...counts].filter(([, n]) => n >= 32).sort((a, b) => b[1] - a[1]);
  const bytes = Buffer.from(tags.map(([tag]) => JSON.stringify(tag).slice(1, -1)).join('')).subarray(0, 4096);
  return Buffer.from(bytes.toString());
}

const inflate = (b64, dictionary) => zlib.inflateRawSync(Buffer.from(b64.replace(/\n/g, ''), 'base64'), { dictionary });
function keepBlobs(file, src, dictionary) {
  if (!fs.existsSync(file)) return src;
  const old = new Map();
  const previous = fs.readFileSync(file, 'utf8');
  if (dictionary && !previous.includes('const layoutDictionary = ' + JSON.stringify(dictionary.toString()))) return src;
  for (const m of previous.matchAll(BLOB)) old.set(m[1], m[2]);
  return src.replace(BLOB, (all, key, b64) => {
    const prev = old.get(key);
    return prev && prev !== b64 && inflate(prev, dictionary).equals(inflate(b64, dictionary)) ? `${key}\`\n${prev}\`` : all;
  });
}

function generate(target) {
  const { dir: outDir, module } = TARGETS[target];
  ({ glyphText, clipMasks } = TARGETS[target]);
  unmasked.clear();
  // ---------- Families: a base icon and its composites share one compressed blob ----------
  const families = new Map();
  const names = new Map();
  const index = [];
  let raw = 0, packed = 0;
  const started = Date.now();
  for (const ic of icons) {
    const { def, base } = ic;
    if (only && !only.has(def.name) && !only.has(base.name)) continue;
    const go = goName(def.name);
    if (names.has(go)) throw new Error(`Go name ${go} of ${def.name} collides with ${names.get(go)}`);
    names.set(go, def.name);
    renderInner(def);
    const data = inferBindings(def, target, frame);
    if (!families.has(base.name)) families.set(base.name, { base, members: [] });
    families.get(base.name).members.push({ ic, go, data });
    const zh = ic.badge ? `${base.zh}·${ic.badge.zh}` : base.zh;
    index.push({ name: def.name, go, zh: zh || '', base: base.name, category: base.category });
  }

  // The package goes in kubai/: every icon function in icons_gen.go, the release and categories in version_gen.go. The registry goes in all/.
  const pkgDir = path.join(outDir, 'kubai');
  const header = `// Code generated by packages/go/generate.mjs from kubai-icons ${pkg.version}; DO NOT EDIT.\n\npackage kubai\n\n`;
  const native = programs(outDir, upstream, here, index.map(entry => entry.name));
  const dictionary = layoutDictionary(families);
  const chunks = [];
  for (const [name, fam] of families) {
    const fv = 'f' + goName(name);
    const json = JSON.stringify(Object.fromEntries(fam.members.map(({ ic, data }) => [ic.def.name, { tone: ic.def.tone || '', tap: Boolean(ic.base.tap), layout: data }])));
    const blob = zlib.deflateRawSync(Buffer.from(json), { level: 9, dictionary });
    raw += json.length;
    packed += blob.length;
    let src = '';
    for (const { ic, go } of fam.members) {
      const label = ic.badge ? `${name} icon with ${ic.badge === slash ? 'a slash across it' : `the ${ic.badge.name} badge`}` : `${name} icon`;
      const ref = `${fv}.icon(${fv}Data, ${JSON.stringify(ic.def.name)})`;
      const call = `${ref}.bindMotion(movo.${native.symbols.get(ic.def.name)})`;
      src += `// ${go} is the ${label}: "${ic.def.name}", in the ${fam.base.category} category.${fam.base.tap ? ' A click toggles it; see Options.Active.' : ''}\nfunc ${go}() *Icon {\n\treturn ${call}\n}\n\n`;
    }
    src += `var ${fv} family\n\nconst ${fv}Data = ${goBlob(blob)}\n`;
    chunks.push(src);
  }

  const want = new Map();
  want.set(path.join(outDir, "internal/motiondata/icons_gen.go"), native.code);
  want.set(path.join(pkgDir, 'icons_gen.go'), header + (chunks.some(c => c.includes('.bindMotion(')) ? 'import movo "' + module + '/internal/motiondata"\n\n' : '') + 'const layoutDictionary = ' + JSON.stringify(dictionary.toString()) + '\n\n' + chunks.join('\n'));
  const cats = Array.isArray(categories) ? categories : Object.keys(categories);
  const catalog = header + `// Version is the kubai-icons release the icons were generated from.\nconst Version = ${JSON.stringify(pkg.version)}\n\n// Count is the number of icons, composites included.\nconst Count = ${index.length}\n\n// Categories lists the categories icons belong to, in upstream's order.\nvar Categories = []string{${cats.map((c) => JSON.stringify(typeof c === 'string' ? c : c.id)).join(', ')}}\n`;
  if (!only) want.set(path.join(pkgDir, 'version_gen.go'), catalog);
  const registry = `// Code generated by packages/go/generate.mjs from kubai-icons ${pkg.version}; DO NOT EDIT.\n\n// Package all lists every icon, for galleries and pickers that look icons up by name. Importing it keeps every icon in the executable; a program that names its icons should call their functions in package kubai instead.\npackage all\n\nimport "${module}/kubai"\n\n// An Entry is one icon: its upstream name, the name of its function in package kubai, upstream's Simplified Chinese name, the base icon it composes (its own name for a base icon), its category and the function.\ntype Entry struct {\n\tName     string\n\tGoName   string\n\tZh       string\n\tBase     string\n\tCategory string\n\tIcon     func() *kubai.Icon\n}\n\n// A Category is a group of icons: its id, as Entry.Category holds it, and its name in English and Simplified Chinese.\ntype Category struct {\n\tID string\n\tEn string\n\tZh string\n}\n\n// Categories lists the categories in upstream's order.\nvar Categories = []Category{\n${cats.map((c) => `\t{${JSON.stringify(c.id)}, ${JSON.stringify(c.en)}, ${JSON.stringify(c.zh)}},\n`).join('')}}\n\n// Entries lists every icon, bases in name order, each followed by its composites.\nvar Entries = []Entry{\n${index.map((e) => `\t{${JSON.stringify(e.name)}, ${JSON.stringify(e.go)}, ${JSON.stringify(e.zh)}, ${JSON.stringify(e.base)}, ${JSON.stringify(e.category)}, kubai.${e.go}},\n`).join('')}}\n`;
  if (!only) want.set(path.join(outDir, 'all', 'all_gen.go'), registry);
  // The framework-free runtime, copied in so that each module stands alone.
  for (const f of fs.readdirSync(path.join(here, 'shared')).filter((n) => n.endsWith('.go')).sort()) {
    const src = fs.readFileSync(path.join(here, 'shared', f), 'utf8');
    want.set(path.join(pkgDir, f.replace(/\.go$/, '_gen.go')), `// Code generated by packages/go/generate.mjs from packages/go/shared/${f}; DO NOT EDIT.\n\n${src}`);
  }

  if (!only) {
    const flat = flatFiles(TARGETS[target], {
      upstream, lineMarkup, LINE_VARIANTS, duoMarkup, parse, serialize, goName, goBlob,
      header: header.split('\n')[0] + '\n', shared: path.join(here, 'flat')
    });
    for (const [file, src] of flat) want.set(file, src);
  }
  for (const [file, src] of want) want.set(file, keepBlobs(file, src, file === path.join(pkgDir, 'icons_gen.go') ? dictionary : undefined));
  if (check) {
    const stale = [];
    for (const [file, src] of want) if (!fs.existsSync(file) || fs.readFileSync(file, 'utf8') !== src) stale.push(path.relative(upstream, file));
    if (stale.length) { console.error(`Generated files are stale; run node packages/go/generate.mjs:\n  ${stale.join('\n  ')}`); process.exitCode = 1; return; }
    console.log(`${target}: ${want.size} generated files are up to date.`);
  } else {
    for (const [file, src] of want) { fs.mkdirSync(path.dirname(file), { recursive: true }); fs.writeFileSync(file, src); }
    if (unmasked.size) console.log(`${target}: drawn without their masks, which have no clip path: ${[...unmasked].join(', ')}`);
    console.log(`${target}: ${index.length} icons in ${families.size} families, ${(raw / 1e6).toFixed(1)} MB of data packed into ${(packed / 1e6).toFixed(2)} MB, in ${((Date.now() - started) / 1000).toFixed(1)}s.`);
  }
}

// Rebuild native layers independently from captured Web attributes, without
// consulting the generated layout or any Movo motion program.
async function projectWeb(file) {
  const defs = new Map(icons.map(({def}) => [def.name, def]));
  for await (const line of createInterface({ input: fs.createReadStream(file) })) {
    const { svg, ...row } = JSON.parse(line);
    if (!(only ?? selected).has(row.n)) continue;
    const fields = new Map();
    walk(parse(svg), el => fields.set(el.getAttribute('data-n'), el.attrs));
    const source = defs.get(row.n);
    let captured = true;
    const def = { ...source, draw(p, elements, inst) {
      // Subsequent calls are the renderer's own outline classification probes.
      if (!captured) return source.draw(p, elements, inst);
      captured = false;
      globalThis[PHASE] = undefined;
      source.draw(p, elements, inst);
      for (const [id, el] of Object.entries(elements)) {
        const attrs = fields.get(id);
        if (!attrs) throw Error(row.n + ': missing Web element ' + id);
        for (const key of geometry) {
          if (!el.attrs.has(key) && key !== 'transform') continue;
          if (attrs.has(key)) el.setAttribute(key, attrs.get(key));
          else el.removeAttribute(key);
        }
      }
    }};
    console.log(JSON.stringify({ ...row, markup: frame(def, 0, false, false) }));
  }
}

for (const t of targetNames) {
  if (args.includes('--audit-motion')) {
    ({ glyphText, clipMasks } = TARGETS[t]);
    for (const {def} of icons) {
      if (only && !only.has(def.name)) continue;
      // Classify outlines once without an animation phase, like Web initialization.
      renderInner(def);
      const layout = inferBindings(def, t, frame);
      // Reproduce the controller's interpolation order, including reversal.
      // Interpolating rest -> hover at 1-u can round differently at half steps.
      const poses = [];
      let current = def.target(false, {});
      const segment = (hover, active, points) => {
        const from = current, to = def.target(hover, active === undefined ? {} : { active });
        for (const u of points) {
          current = interp(from, to, u);
          let initial = true;
          const source = { ...def, draw(p, elements, inst) {
            // Only override the live pose. Leave outline probes alone.
            if (!initial) return def.draw(p, elements, inst);
            initial = false;
            globalThis[PHASE] = { out: !hover, e: u };
            try { return def.draw(current, elements, inst); }
            finally { globalThis[PHASE] = undefined; }
          }};
          const markup = frame(source, hover ? u : 1 - u, !!active, !hover);
          poses.push({ hover, active, u, hash: createHash('sha256').update(markup).digest('hex') });
        }
      };
      const sweep = [0, .187, .463, .715, 1];
      segment(true, undefined, sweep);
      segment(false, undefined, sweep);
      segment(true, undefined, [.358]);
      segment(false, def.tap || undefined, [.213]);
      segment(true, def.tap ? false : undefined, [.631, 1]);
      console.log(JSON.stringify({ icon: def.name, layout, poses }));
    }
  } else if (args.includes('--motion-web')) {
    if (targetNames.length !== 1) throw Error('Select one --target for Web projection');
    ({ glyphText, clipMasks } = TARGETS[t]);
    await projectWeb(opt('motion-web'));
  } else generate(t);
}
