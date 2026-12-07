# Differential reference for lookupPostalCodes in Spain: query_postal_code of pgeocode 0.5.0
# (https://github.com/symerio/pgeocode) on the ES values of tests/cases/lookupPostalCodes.json and the codes 28013,
# 08002 and 07001, written to tests/sources/pgeocode/postal-codes.json, which sources_test.go compares with the Gear's
# answers. pgeocode reads the GeoNames file the Gear builds from (data/postcodes/sources/ES.zip, put where pgeocode
# caches its download), so both answer from the same data. pgeocode does not cover CN.
# Run from the repository root: uv run --no-project --with pgeocode==0.5.0 python -I bench/native/pgeocode_vectors.py
# > tests/sources/pgeocode/postal-codes.json
import json
import math
import os
import platform
import sys
import tempfile
import zipfile
from importlib.metadata import version

os.environ["PGEOCODE_DATA_DIR"] = tempfile.mkdtemp()

import pandas as pd  # noqa: E402
import pgeocode  # noqa: E402  (reads PGEOCODE_DATA_DIR on import)

# The cache file as pgeocode 0.5.0 writes it after a download (Nominatim._get_data): the GeoNames columns as CSV.
with zipfile.ZipFile(os.path.join("data", "postcodes", "sources", "ES.zip")) as z, z.open("ES.txt") as f:
    pd.read_csv(f, sep="\t", header=None, names=pgeocode.DATA_FIELDS, dtype={"postal_code": str}).to_csv(
        os.path.join(pgeocode.STORAGE_DIR, "ES.txt"), index=None)

cases = json.load(open(os.path.join("tests", "cases", "lookupPostalCodes.json"), encoding="utf-8"))["cases"]
values = [c["value"] for c in cases if c["params"].get("country") == "ES"] + ["28013", "08002", "07001"]
nomi = pgeocode.Nominatim("es")
vectors = []
for v in values:
    row = nomi.query_postal_code(v)
    if isinstance(row["place_name"], float) and math.isnan(row["place_name"]):
        vectors.append({"value": v, "params": {"country": "ES"}, "found": False})
        continue
    vectors.append({"value": v, "params": {"country": "ES"}, "found": True,
                    "places": row["place_name"].split(", "), "state_code": row["state_code"],
                    "county_code": row["county_code"],
                    # pgeocode 0.5.0 reads the INE municipality code as a number; INE writes it with five digits.
                    "community_code": "%05d" % row["community_code"]})
reference = {
    "name": "pgeocode", "version": version("pgeocode"),
    "runtime": "%s %s" % (platform.python_implementation(), platform.python_version()),
    "settings": "Nominatim('es').query_postal_code(value) on GeoNames ES.zip retrieved 2026-12-05 "
    "(data/postcodes/sources); place_name split at ', ', state, county and community codes kept",
}
json.dump({"reference": reference, "vectors": vectors}, sys.stdout, ensure_ascii=False, indent=1)
print()
