// Capture the independent Web controller on the same source tree. Restrict
// only the inventory so the full 3,166-icon SVG stream need not be stored.
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { selected } from '../motion.mjs';

const root = fileURLToPath(new URL('../../../', import.meta.url));
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'kubai-web-'));
const dir = app => path.join(root, 'packages', app);
const mod = JSON.parse(execFileSync('go', ['mod', 'download', '-json', 'github.com/SoaringLabs/movo'], { cwd: dir('mygo') }));
if (mod.Version !== 'v0.2.2') throw Error('unexpected reference capture version');
function append(file, args) {
  const fd = fs.openSync(file, 'a');
  try {
    execFileSync(process.execPath, args, { cwd: root, stdio: ['ignore', fd, 'inherit'] });
  } finally { fs.closeSync(fd); }
}
try {
  const script = fs.readFileSync(path.join(mod.Dir, 'scripts/capture-web.mjs'), 'utf8');
  const marker = 'const icon = icons[i];';
  if (!script.includes(marker)) throw Error('unexpected reference capture loop');
  const capture = path.join(tmp, 'capture.mjs');
  fs.writeFileSync(capture, script.replace(marker, marker + '\n  if (!' + JSON.stringify([...selected]) + '.includes(icon.name)) continue;'));
  for (const [hz, count] of [['interruptions', selected.size * 3 * 80], [30, 1180], [47, 1817]]) {
    const raw = path.join(tmp, hz + '.jsonl');
    if (hz === 'interruptions') append(raw, ['packages/go/motion/interruptions.mjs']);
    else for (let i = 0; i < 6; i++) append(raw, [capture, root, hz, i, '--svg']);
    for (const app of ['mygo', 'nsgo']) {
      const trace = path.join(tmp, app + hz + '.jsonl');
      append(trace, ['packages/go/generate.mjs', '--target', app, '--motion-web', raw]);
      if (fs.readFileSync(trace, 'utf8').trim().split('\n').length !== count) throw Error('incomplete trace ' + trace);
      execFileSync('go', ['test', '-mod=readonly', '-count=1', '-v', '-run', '^TestLayeredWeb$', './kubai'],
        { cwd: dir(app), env: { ...process.env, MOVO_TRACE: trace }, stdio: 'inherit' });
    }
  }
} finally { fs.rmSync(tmp, { recursive: true, force: true }); }
