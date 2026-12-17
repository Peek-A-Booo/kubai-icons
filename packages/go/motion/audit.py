"""Audit native bindings without modifying the toolkit modules."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
GEN = ROOT / "packages/go/generate.mjs"
APPS = ("mygo", "nsgo")


def generate(app, directory):
    with (directory / f"{app}.jsonl").open("w") as stream:
        subprocess.run(["node", GEN, "--target", app, "--audit-motion"], stdout=stream, check=True)


def verify(app, directory):
    module = ROOT / "packages" / app
    source = module / "internal/motiondata/icons_gen.go"
    symbols = re.findall(r'^// (\w+) creates a pose for ([\w-]+)\.$', source.read_text(), re.M)
    if not symbols:
        raise ValueError(len(symbols))
    raw = directory / f"{app}.jsonl"
    with raw.open() as stream:
        records = [json.loads(line) for line in stream]
    ids = {r["icon"] for r in records}
    if len(records) != len(ids) or ids != {name for _, name in symbols}:
        raise ValueError("catalog mismatch")
    # Only tests are overlaid. Exercise the actual generated constructors and resources.
    original = (module / "kubai/icons_gen.go").read_text()
    constructors = {name: fn for fn, name in re.findall(
        r'func (\w+)\(\) \*Icon \{\s+return \w+\.icon\(\w+, "([^"]+)"\)\.bindMotion', original)}
    if constructors.keys() != ids:
        raise ValueError("constructor mismatch")
    registry = directory / f"{app}_registry_test.go"
    parser = 'parseLayers(markup)' if app == "mygo" else '''
    defs, parts := splitLayers(markup)
    for _, layer := range parts {
        core.MustParseSVG(layerDocument(defs, layer.body))
    }'''
    extra = '' if app == "mygo" else 'import "github.com/nsgo-dev/nsgo/core"\n'
    registry.write_text('package kubai\n' + extra +
                        'var auditFactories = map[string]func()*Icon{\n' +
                        ''.join(f'"{name}":{fn},\n' for name, fn in constructors.items()) +
                        '}\nfunc auditParse(markup string){' + parser + '}\n')
    overlay = directory / f"{app}-overlay.json"
    overlay.write_text(json.dumps({"Replace": {
        str(module / "kubai/audit_test.go"): str(HERE / "testdata/audit_test.go"),
        str(module / "kubai/audit_registry_test.go"): str(registry),
    }}))
    subprocess.run(["go", "test", "-mod=readonly", "-count=1", "-overlay", overlay,
                    "-run", "^TestMotionCatalog$", "./kubai"], cwd=module, check=True,
                   env=dict(os.environ, AUDIT_INPUT=str(raw), GOWORK="off"))
    return ids


def replay(app, directory, ids):
    module = ROOT / "packages" / app
    trace = directory / f"{app}.trace"
    with trace.open() as stream:
        if sum(1 for _ in stream) != len(ids) * 240:
            raise ValueError("incomplete interruption trace")
    overlay = directory / f"{app}-overlay.json"
    subprocess.run(["go", "test", "-mod=readonly", "-count=1", "-overlay", overlay,
                    "-v", "-run", "^TestCatalogWeb$", "./kubai"], cwd=module, check=True,
                   env=dict(os.environ, MOVO_TRACE=str(trace), AUDIT_IDS=",".join(ids), GOWORK="off"))


def interruptions(directory):
    ids = (HERE / "testdata/regressions.txt").read_text().splitlines()
    raw = directory / "raw"
    with raw.open("w") as stream:
        subprocess.run(["node", HERE / "interruptions.mjs", ",".join(ids)], stdout=stream, check=True)
    for app in APPS:
        with (directory / f"{app}.trace").open("w") as stream:
            subprocess.run(["node", GEN, "--target", app, "--only", ",".join(ids), "--motion-web", raw],
                           stdout=stream, check=True)
        replay(app, directory, ids)


def run(app, directory):
    generate(app, directory)
    return verify(app, directory)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--interruptions", action="store_true", help="also replay the original 135 exceptions")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as tmp, ThreadPoolExecutor(2) as pool:
        catalogs = dict(zip(APPS, pool.map(lambda app: run(app, Path(tmp)), APPS)))
        if args.interruptions:
            interruptions(Path(tmp))
    if catalogs["mygo"] != catalogs["nsgo"]:
        raise SystemExit("Toolkit inventories differ")
    print("Passed on both toolkits:", len(catalogs["mygo"]))
