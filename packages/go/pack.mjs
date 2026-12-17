// Keep each program independently linkable. Programs share long identical
// compiler preambles, so store the first DEFLATE block only once per group.
import zlib from 'node:zlib';
import { createHash } from 'node:crypto';

export function packPrograms(code) {
  const pattern = /^const (program\d+) = "([^"]+)"$/gm;
  const programs = new Map();
  const groups = new Map();
  for (const [, name, encoded] of code.matchAll(pattern)) {
    const gzip = Buffer.from(encoded, 'base64');
    const raw = zlib.gunzipSync(gzip);
    const keys = [];
    for (let n = 4096; n < raw.length; n += 2048) {
      const prefix = raw.subarray(0, n);
      const key = createHash('sha256').update(prefix).digest('hex');
      if (!groups.has(key)) groups.set(key, { prefix, count: 0 });
      const group = groups.get(key);
      group.count++;
      keys.push(group);
    }
    programs.set(name, { raw, gzip, keys });
  }
  const shared = new Map(), calls = new Map();
  code = code.replace(pattern, (line, name) => {
    const { raw, gzip, keys } = programs.get(name);
    const group = keys.findLast(g => g.count >= 8);
    if (!group) return line;
    const { prefix } = group;
    if (!shared.has(group)) {
      // Z_SYNC_FLUSH ends on a byte boundary. The next block may still
      // reference the previous 32 KiB through its preset dictionary.
      const block = zlib.deflateRawSync(prefix, { level: 9, finishFlush: zlib.constants.Z_SYNC_FLUSH });
      const head = Buffer.concat([Buffer.from('1f8b08000000000000ff', 'hex'), block]);
      shared.set(group, { id: 'preamble' + shared.size, head });
    }
    const { id, head } = shared.get(group);
    const tail = zlib.deflateRawSync(raw.subarray(prefix.length), { level: 9, dictionary: prefix });
    const packed = Buffer.concat([head, tail, gzip.subarray(-8)]);
    if (!zlib.gunzipSync(packed).equals(raw)) throw Error('Invalid motion program ' + name);
    const cut = head.length - head.length % 3;
    calls.set(name, 'join(' + id + ', ' + name + ')');
    return 'const ' + name + ' = "' + packed.subarray(cut).toString('base64') + '"';
  });
  if (!shared.size) return code;
  code = code.replace(/return motion\.NewV1\(.+/g, line =>
    line.replace(/\bprogram\d+\b/g, name => calls.get(name) ?? name));
  for (const { id, head } of shared.values()) {
    code += '\nconst ' + id + ' = "' + head.subarray(0, head.length - head.length % 3).toString('base64') + '"\n';
  }
  return code + '\n// Keep shared blocks separate in the binary.\n//\n//go:noinline\nfunc join(head, tail string) string { return head + tail }\n';
}
