// Called from the main build so generated packages share the same registry and badge rules.
import fs from 'node:fs';
import path from 'node:path';
import { gzipSync } from 'node:zlib';
import { build } from 'esbuild';

export async function writeGo({ root, icons, badges, duo, line, version }) {
  const dir = path.join(root, 'packages/go/catalog');
  const write = (name, bytes) => fs.writeFileSync(path.join(dir, name + '.gz'), gzipSync(bytes, { level: 9 }));
  const bundle = async (name, contents) => {
    const result = await build({
      stdin: { contents, resolveDir: root },
      bundle: true,
      format: 'iife',
      minify: true,
      target: 'es2018',
      write: false,
      charset: 'ascii'
    });
    write(name, result.outputFiles[0].contents);
  };
  const files = new Map();
  function ref(file) {
    if (!files.has(file)) files.set(file, 'd' + files.size);
    return files.get(file);
  }
  const entries = icons.map((ic) => {
    const base = ref(ic.file);
    const value = !ic.base
      ? base
      : ic.badge === 'off'
        ? `withSlash(${base},${ref('badges/_slash.js')})`
        : `withBadge(${base},${ref(badges.get(ic.badge).file)})`;
    return JSON.stringify(ic.name) + ':()=>' + value;
  });
  await bundle(
    'layered.js',
    `
    import { withBadge, withSlash } from './packages/core/src/compose.js';
    ${[...files].map(([file, id]) => 'import ' + id + ' from "./' + file + '";').join('\n')}
    globalThis.layered = {${entries.join(',')}};
  `
  );
  await bundle('engine.js', "import './packages/go/catalog/engine.js'");
  const entriesOf = (list, select) => Object.fromEntries(list.map((x) => [x.def.name, select(x)]));
  write(
    'data.json',
    JSON.stringify({
      version,
      layered: Object.fromEntries(icons.map((ic) => [ic.name, { tap: !!ic.tap, tone: ic.tone }])),
      duotone: entriesOf(duo, ({ def: { key, layers, moves, ms }, tone }) => ({ key, layers, moves, ms, tone })),
      line: entriesOf(line, (x) => x.def)
    })
  );
}
