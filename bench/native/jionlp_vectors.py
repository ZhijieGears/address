# Differential reference for parseAddresses in China: parse_location of jionlp 1.5.33
# (https://github.com/dongrixinyu/JioNLP) on the value of every CN case of tests/cases/parseAddresses.json, one vector
# per case in the same order, written to tests/sources/jionlp/parse-addresses.json, which sources_test.go compares
# with the Gear's names of the province, the prefecture and the county and its detail.
# Run from the repository root: uv run --no-project --with jionlp==1.5.33 python -I bench/native/jionlp_vectors.py
# tests/cases/parseAddresses.json > tests/sources/jionlp/parse-addresses.json
import contextlib
import json
import platform
import sys
from importlib.metadata import version

# jionlp 1.5.33 prints a banner on import; the vectors alone go to stdout.
with contextlib.redirect_stdout(sys.stderr):
    import jionlp

cases = [c for c in json.load(open(sys.argv[1], encoding="utf-8"))["cases"] if c["params"].get("country") == "CN"]
vectors = []
for c in cases:
    got = jionlp.parse_location(c["value"])
    vectors.append({"value": c["value"], "params": c["params"],
                    **{k: got.get(k) for k in ("province", "city", "county", "detail")}})
reference = {
    "name": "jionlp", "version": version("jionlp"),
    "runtime": "%s %s" % (platform.python_implementation(), platform.python_version()),
    "settings": "parse_location(value) with its defaults (town_village=False, change2new=True); province, city, "
    "county and detail kept",
}
json.dump({"reference": reference, "vectors": vectors}, sys.stdout, ensure_ascii=False, indent=1)
print()
