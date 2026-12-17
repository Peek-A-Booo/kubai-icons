// Drive the real Web controller with repeatable, irregular display intervals.
// Each event arrives immediately after the frame whose state it interrupts.
import { JSDOM } from 'jsdom';
import { loadIcons } from '../../../tools/registry.mjs';
import { renderInner } from '../../core/src/render.js';
import { selected } from '../motion.mjs';

const inventory = process.argv[2] ? new Set(process.argv[2].split(',')) : selected;
const { document } = new JSDOM().window;
let now = 0, id = 0;
const pending = new Map();
globalThis.performance = { now: () => now };
globalThis.cancelAnimationFrame = key => pending.delete(key);
globalThis.requestAnimationFrame = draw => {
  pending.set(++id, draw);
  return id;
};
const { animate } = await import('../../core/src/runtime.js');
const { icons } = await loadIcons({ strict: true });
for (const icon of icons.filter(i => inventory.has(i.name))) {
  for (const seed of [17, 359, 2026]) {
    let state = seed;
    const random = () => (state = (Math.imul(1664525, state) + 1013904223) >>> 0) / 2 ** 32;
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.innerHTML = renderInner(icon, { names: true, paint: 'template', k: '__K__' });
    now = 0;
    const player = animate(svg, icon);
    let nextEvent = 0;
    for (let k = 0; k < 80; k++) {
      if (k) now += k === 79 ? 500 : 5 + Math.floor(40 * random());
      const batch = [...pending.values()];
      pending.clear();
      for (const tick of batch) tick(now);
      const row = { n: icon.name, s: 'seed-' + seed, k, t: now, svg: svg.innerHTML };
      if (k === nextEvent && k < 79) {
        const toggle = icon.tap && k > 0 && random() < .4;
        row.kind = toggle ? 'state' : 'hover';
        row.on = toggle ? !player.active : !player.hovered;
        if (toggle) player.state({ active: row.on });
        else player.hover(row.on);
        nextEvent += 1 + Math.floor(8 * random());
      }
      console.log(JSON.stringify(row));
    }
    player.destroy();
    if (pending.size) throw Error('leftover display callbacks');
  }
}
