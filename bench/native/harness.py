"""Native benchmark loop for devkit v0.12.5 gearbench (bench/native.yaml): prints "value <ns> <cpu-ns> <B>" per
sample, "mem <bytes>" when GEARBENCH_MEM=1 and "cases <passed>/<total>". Allocations come from tracemalloc. A case
passes when check(result, case) holds, as the part's Check in compare does for the Go candidates."""
import gc
import json
import os
import time
import tracemalloc


def load(name, country):
    with open(os.path.join("..", "tests", "cases", name), encoding="utf-8") as f:
        return [c for c in json.load(f)["cases"] if c["params"].get("country") == country]


def safe(run, case):
    try:
        return run(case)
    except Exception:  # noqa: BLE001
        return None


def main(name, country, run, check, setup=lambda: None):
    mem = os.environ.get("GEARBENCH_MEM") == "1"
    if mem:
        tracemalloc.start()
        before = tracemalloc.get_traced_memory()[0]
    setup()
    cases = load(name, country)
    if mem:
        for _ in range(100):
            for c in cases:
                safe(run, c)
        del cases
        gc.collect()
        print(f"mem {tracemalloc.get_traced_memory()[0] - before}")
        tracemalloc.stop()
        cases = load(name, country)
    passed = 0
    for c in cases:
        got = safe(run, c)
        passed += got is not None and check(got, c)
    print(f"cases {passed}/{len(cases)}")
    tracemalloc.start()
    allocated = 0
    for c in cases:
        start = tracemalloc.get_traced_memory()[0]
        tracemalloc.reset_peak()
        safe(run, c)
        allocated += tracemalloc.get_traced_memory()[1] - start
    tracemalloc.stop()
    count = int(os.environ.get("GEARBENCH_COUNT", "5"))
    for _ in range(count):
        n, wall0, cpu0 = 0, time.perf_counter_ns(), time.process_time_ns()
        while time.perf_counter_ns() - wall0 < 1_000_000_000:
            for c in cases:
                safe(run, c)
            n += len(cases)
        wall, cpu = time.perf_counter_ns() - wall0, time.process_time_ns() - cpu0
        print(f"value {wall / n:.0f} {cpu / n:.0f} {allocated / len(cases):.0f}")
