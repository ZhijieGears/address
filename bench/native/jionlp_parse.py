"""jionlp 1.5.33 on the CN cases of tests/cases/parseAddresses.json: parse_location, held to the names of the
province, the prefecture and the county and to the detail, as cnParseCheck in compare/address.go holds pupuk/addr
(a municipality's city is the province)."""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import harness  # noqa: E402

jionlp = None


def setup():
    global jionlp
    import jionlp as j
    jionlp = j


def run(case):
    return jionlp.parse_location(case["value"])


def check(got, case):
    want = {d["level"]: d["name"] for d in case["divisions"]}
    city = want.get("prefecture") or (want.get("province") if want.get("county") else None)
    return (got.get("province") or None) == want.get("province") and (got.get("city") or None) == city and \
        (got.get("county") or None) == want.get("county") and (got.get("detail") or "") == case.get("detail", "")


if __name__ == "__main__":
    harness.main("parseAddresses.json", "CN", run, check, setup)
