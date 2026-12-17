import test from 'node:test';
import assert from 'node:assert/strict';
import zlib from 'node:zlib';
import { packPrograms } from '../pack.mjs';

test('a shared preamble reconstructs both playback directions and leaves short programs alone', () => {
  const prefix = 'repeatable'.repeat(410);
  const raw = Array.from({ length: 8 }, (_, i) => prefix + i + prefix.slice(5));
  raw.push('standalone');
  const lines = raw.map((data, i) =>
    'const program' + i + ' = "' + zlib.gzipSync(data).toString('base64') + '"');
  const source = [...lines, 'return motion.NewV1(program0, program1, "pose")',
    'return motion.NewV1(program8, "", "pose")'].join('\n');
  const packed = packPrograms(source);
  assert.ok(packed.includes('return motion.NewV1(join(preamble0, program0), join(preamble0, program1), "pose")'));
  assert.ok(packed.includes(lines[8]));
  assert.ok(packed.includes('return motion.NewV1(program8, "", "pose")'));
  const constants = Object.fromEntries([...packed.matchAll(/^const (\w+) = "([^"]+)"$/gm)]
    .map(([, name, data]) => [name, data]));
  for (let i = 0; i < 8; i++) {
    const encoded = constants.preamble0 + constants['program' + i];
    assert.equal(zlib.gunzipSync(Buffer.from(encoded, 'base64')).toString(), raw[i]);
  }
  assert.equal(packPrograms(lines[0]), lines[0]);
});
