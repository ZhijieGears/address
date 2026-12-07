# Differential reference for lookupDivisions by ISO 3166-2 code: the subdivisions pycountry 26.2.16
# (https://github.com/pycountry/pycountry) lists for China and Spain, with their names, types and parents, written to
# tests/sources/pycountry/subdivisions.json, which sources_test.go compares with the Gear's answer for each code.
# Run from the repository root: uv run --no-project --with pycountry==26.2.16 python -I bench/native/pycountry_vectors.py
# > tests/sources/pycountry/subdivisions.json
import json
import platform
import sys
from importlib.metadata import version

import pycountry

vectors = []
for country in ("CN", "ES"):
    for s in sorted(pycountry.subdivisions.get(country_code=country), key=lambda s: s.code):
        vectors.append({"value": s.code, "params": {"country": country}, "name": s.name, "type": s.type,
                        "parent": s.parent_code})
reference = {
    "name": "pycountry", "version": version("pycountry"),
    "runtime": "%s %s" % (platform.python_implementation(), platform.python_version()),
    "settings": "subdivisions.get(country_code=CN or ES), sorted by code; code, name, type and parent_code kept",
}
json.dump({"reference": reference, "vectors": vectors}, sys.stdout, ensure_ascii=False, indent=1)
print()
