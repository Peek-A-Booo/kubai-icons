// Compare with the public web controller using a DOM without a browser.
import { JSDOM } from 'jsdom';
import fs from 'node:fs';
import { lineMarkup } from '../core/src/line.js';
import { attach } from '../core/src/line-motion.js';

const host = new JSDOM().window.document.body;
const result = {};
for (const name of process.argv.slice(2)) {
  const def = JSON.parse(fs.readFileSync('../../icons-line/' + name + '.json'));
  host.innerHTML = '<svg>' + lineMarkup(def) + '</svg>';
  const svg = host.firstChild;
  const ctl = attach(svg, def.fx);
  const frames = {};
  for (let ms = 0; ms < ctl.length; ms += 17) {
    ctl.at(ms);
    frames[ms] = [...svg.querySelectorAll('[transform]')].map(el => el.getAttribute('stroke-dasharray') ?? el.getAttribute('transform'));
  }
  result[name] = { duration: ctl.length, frames };
}
console.log(JSON.stringify(result));
