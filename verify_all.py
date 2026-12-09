import json
import subprocess
import sys
import tempfile

vectors_path, bin_path = sys.argv[1:]
with open(vectors_path) as f:
    cases = json.load(f)["cases"]

passed = 0
for case in cases:
    n = case["input_len"]
    data = subprocess.check_output(["./make_input", str(n)])

    with tempfile.NamedTemporaryFile() as input_file:
        input_file.write(data)
        input_file.flush()
        actual = subprocess.check_output(
            [bin_path, input_file.name]
        ).decode().split()[0]

    expected = case["hash"][:len(actual)]
    if actual == expected:
        passed += 1
    else:
        print(f"[FAIL] len={n}\n  Actual:   {actual}\n  Expected: {expected}")

print(
    f"Passed {passed}/{len(cases)} test vectors "
    f"(match={str(passed == len(cases)).lower()})"
)
