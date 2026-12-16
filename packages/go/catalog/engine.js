// Reuse the web controllers with a caller-supplied clock. Only the SVG operations used by
// the controllers are needed. The inputs are bundled library definitions, never user scripts.
import { parse, serialize, renderInner } from '../../core/src/render.js';
import { palette, rgb, hex } from '../../core/src/color.js';
import { DURATION } from '../../core/src/motion.js';
import { lineMarkup } from '../../core/src/line.js';
import { attach } from '../../core/src/line-motion.js';
import { duoMarkup, duoDuration, animateDuotone, DUO_BACK } from '../../core/src/duotone.js';
import { animate } from '../../core/src/runtime.js';

function tree(body) {
  const svg = parse('<svg>' + body + '</svg>').children[0];
  const proto = Object.getPrototypeOf(svg);
  if (!proto.querySelectorAll) {
    Object.assign(proto, {
      querySelectorAll(selector) {
        const m = /^\[([\w-]+)(?:="([^"]*)")?\]$/.exec(selector);
        const results = [];
        const visit = (node) => {
          for (const el of node.children)
            if (typeof el !== 'string') {
              el.parentNode = node;
              if (
                m
                  ? el.attrs.has(m[1]) && (m[2] === undefined || el.getAttribute(m[1]) === m[2])
                  : el.tag === selector
              )
                results.push(el);
              visit(el);
            }
        };
        visit(this);
        return results;
      },
      querySelector(selector) {
        const mask = /^mask\[id="([^"]+)"\] path$/.exec(selector);
        return mask
          ? this.querySelectorAll('mask')
              .find((m) => m.getAttribute('id') === mask[1])
              ?.querySelector('path')
          : this.querySelectorAll(selector)[0];
      },
      closest(tag) {
        for (let p = this; p; p = p.parentNode) if (p.tag === tag) return p;
      },
      appendChild(el) {
        el.parentNode = this;
        this.children.push(el);
      },
      insertBefore(el) {
        el.parentNode = this;
        this.children.unshift(el);
      },
      ownerDocument: {
        createElementNS(_, tag) {
          return parse('<' + tag + '/>').children[0];
        }
      }
    });
  }
  return svg;
}

const mix = (color, bg, weight) => hex(rgb(color).map((v, i) => v * weight + rgb(bg)[i] * (1 - weight)));

globalThis.createIcon = (style, name, data, options) => {
  const def = JSON.parse(data),
    opt = JSON.parse(options);
  const { size, variant, color, background, light, stroke, active } = opt;
  const badge = opt.badge === 'semantic' ? def.tone : opt.badge;
  let svg,
    ctl,
    duration,
    back = 0,
    box,
    still;
  if (style === 'line') {
    box = '0 0 24 24';
    svg = tree(
      lineMarkup(def, {
        s: stroke,
        variant,
        colors: {
          dark: color,
          light: light || mix(color, background, 0.42),
          fill: light || mix(color, background, 0.2),
          badge
        }
      })
    );
    svg.setAttribute('data-variant', variant);
    ctl = attach(svg, def.fx);
    duration = ctl.length;
  } else if (style === 'duotone') {
    box = '0 0 16 16';
    const pale = light || mix(color, background, 0.4);
    const body = duoMarkup(def)
      .replaceAll('var(--ki-b, currentColor)', badge || color)
      .replaceAll('currentColor', color)
      .replace(/(fill|stroke)="#000" style="\1:var\(--kd-b,[^"]+"/g, (_, key) => key + '="' + pale + '"');
    svg = tree(body);
    ctl = animateDuotone(svg, def);
    duration = duoDuration(def);
    back = DUO_BACK;
  } else {
    box = '-2.5 -5.5 36 36';
    const icon = globalThis.layered[name]();
    const paint = palette(color, variant);
    paint.b = badge || color;
    const state = active ? { active: true } : {};
    const draw = (progress) => renderInner(icon, { k: '__K__', paint, state, progress });
    still = draw;
    svg = tree(draw());
    ctl = animate(svg, icon, { state });
    duration = back = DURATION;
  }
  function output(markup = svg.children.map(serialize).join('')) {
    const body = markup.replaceAll('__K__', 'ki-' + name).replace(/kl-clip-[a-z0-9]+/g, 'ki-clip-' + name);
    return (
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="' +
      box +
      '" width="' +
      size +
      '" height="' +
      size +
      '" fill="none">' +
      body +
      '</svg>'
    );
  }
  const rest = output();
  // Each live player owns its scheduled callback. Restore it only for the
  // duration of a step, so another icon may render on the same runtime.
  let pending = null,
    returning = false;
  function update(t, on, reduced) {
    clock.now = t;
    clock.pending = pending;
    clock.tick(t);
    ctl.hover(on, reduced);
    clock.tick(t);
    pending = clock.pending;
    clock.pending = null;
    return { svg: output(), running: !!pending };
  }
  return {
    update,
    duration,
    back,
    toggle: !!def.tap,
    loops: !!ctl.loops,
    rest,
    frame(t, mode) {
      if (mode === 'progress' && still) return output(still(t));
      if (mode === 'progress') t *= duration;
      if (style === 'line') ctl.at(t);
      else {
        // A return may have been sampled mid-flight. Restore its endpoints before seeking.
        clock.now = 0;
        if (returning) ctl.hover(true, true);
        ctl.hover(false, true);
        returning = false;
        if (def.tap) ctl.state({ active }, true);
        if (mode === 'toggle') ctl.state({ active: !active });
        else ctl.hover(true);
        clock.tick(Math.min(duration, t));
        if (t > duration) {
          clock.now = duration;
          ctl.hover(false);
          clock.tick(t);
          returning = true;
        }
        clock.pending = null;
      }
      return output();
    }
  };
};
