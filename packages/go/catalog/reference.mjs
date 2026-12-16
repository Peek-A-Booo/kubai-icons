// Use jsdom and the unbundled controllers as an independent check of the
// adapter, including mask copies, easing, stroke draws and return motion.
import fs from 'node:fs';
import { JSDOM } from 'jsdom';
import { loadIcons } from '../../../tools/registry.mjs';
import { renderInner } from '../../core/src/render.js';
import { lineMarkup } from '../../core/src/line.js';
import { attach } from '../../core/src/line-motion.js';
import { duoMarkup, duoDuration } from '../../core/src/duotone.js';

let now = 0, pending;
globalThis.performance = { now: () => now };
globalThis.requestAnimationFrame = fn => { pending = fn; return 1; };
globalThis.cancelAnimationFrame = () => { pending = null; };
const { animate } = await import('../../core/src/runtime.js');
const host = new JSDOM().window.document.body;
const { icons } = await loadIcons();
const results = [];
for (const [style, names] of Object.entries({
  line: ['copy', 'scan-text', 'check', 'globe', 'wifi', 'settings', 'eye'],
  duotone: ['folder', 'heart', 'camera'],
  layered: ['folder', 'folder-plus', 'wifi-off', 'skull', 'bookmark']
})) {
  for (const name of names) {
    const layered = style === 'layered', line = style === 'line';
    const def = layered ? icons.find(i => i.name === name)
      : JSON.parse(fs.readFileSync('../../../icons-' + style + '/' + name + '.json'));
    const body = layered ? renderInner(def) : line ? lineMarkup(def) : duoMarkup(def);
    host.innerHTML = '<svg>' + body + '</svg>';
    const svg = host.firstChild;
    const ctl = line ? attach(svg, def.fx) : animate(svg, layered ? def : { ...def, style });
    const duration = layered ? 460 : line ? ctl.length : duoDuration(def);
    now = 0;
    if (!line) ctl.hover(true);
    for (const t of [17, 85, 171, 289, ...(line ? [] : [duration, duration + 119])]) {
      if (line) ctl.at(t);
      else {
        now = t;
        pending(t);
        if (t === duration) ctl.hover(false);
      }
      const values = [];
      for (const el of svg.querySelectorAll('*')) {
        for (const key of ['transform', 'opacity', 'stroke-dasharray', 'stroke-opacity']) {
          if (el.hasAttribute(key)) values.push(key + '=' + el.getAttribute(key));
        }
      }
      results.push({ style, name, t, values });
    }
  }
}
console.log(JSON.stringify(results));
