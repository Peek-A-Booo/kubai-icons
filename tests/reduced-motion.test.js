// @vitest-environment jsdom
// The reduced-motion setting is followed as it changes, without a reload: a stand-in for
// matchMedia is installed before the runtime loads, and flipped while the page is open.
import { describe, expect, it, vi } from 'vitest';
// Both style indexes re-export this API. Load only the two icons under test.
import { animate, toSvg } from '../packages/core/dist/api.js';
import folder from 'kubai-icons/icons/folder';
import duoFolder from 'kubai-icons/duotone/icons/folder';

const query = vi.hoisted(() => {
  const query = { matches: false, media: '(prefers-reduced-motion: reduce)', addEventListener() {}, removeEventListener() {} };
  window.matchMedia = globalThis.matchMedia = () => query;
  // Frames never run here, so an animated change leaves the markup as it was.
  globalThis.requestAnimationFrame = () => 0;
  globalThis.cancelAnimationFrame = () => {};
  return query;
});

const mount = (icon) => {
  const host = document.body.appendChild(document.createElement('div'));
  host.innerHTML = toSvg(icon);
  const svg = host.querySelector('svg');
  return { svg, ctl: animate(svg, icon) };
};

describe('reduced motion', () => {
  for (const [style, icon] of [['layered', folder], ['two-tone', duoFolder]]) {
    it(`switches ${style} icons to instant poses when the setting turns on, and back when it turns off`, () => {
      query.matches = false;
      const { svg, ctl } = mount(icon);
      const rest = svg.innerHTML;
      ctl.hover(true);
      expect(svg.innerHTML).toBe(rest);

      query.matches = true;
      ctl.hover(false);
      ctl.hover(true);
      const held = svg.innerHTML;
      expect(held).not.toBe(rest);
      ctl.hover(false);
      expect(svg.innerHTML).not.toBe(held);

      query.matches = false;
      const before = svg.innerHTML;
      ctl.hover(true);
      expect(svg.innerHTML).toBe(before);
      ctl.destroy();
    });
  }
});
