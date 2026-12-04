"""Exercise the local Compose stack with the synthetic issuer."""
import hashlib
import json
import time
from urllib.request import Request, urlopen

ORIGIN = "http://127.0.0.1:8080"
CIK = "0000000000"
PATH = f"/api/companies/{CIK}"


def request(path, data=None):
    body = None if data is None else json.dumps(data).encode()
    req = Request(ORIGIN + path, data=body, headers={"Content-Type": "application/json"})
    with urlopen(req, timeout=30) as response:
        return json.load(response)


def main():
    job = request("/api/imports", {"cik": CIK})
    for _ in range(90):
        state = request(f"/api/imports/{job['id']}")
        if state["status"] == "succeeded":
            break
        if state["status"] == "failed":
            raise RuntimeError(state["detail"])
        time.sleep(1)
    else:
        raise TimeoutError("Fixture import did not complete")

    cutoff = "?asOf=2025-03-01T23:59:59Z"
    snapshot = request(PATH + cutoff)
    assert snapshot["company"]["source"] == "fixture"
    assert len(snapshot["periods"]) == 6
    revenue = snapshot["periods"][0]["facts"]["revenue"]
    assert revenue["value"] == "280000000"
    with urlopen(ORIGIN + "/api/raw/" + revenue["hash"], timeout=10) as res:
        assert hashlib.sha256(res.read()).hexdigest() == revenue["hash"]
    for month, expected in [(3, "46000000"), (5, "44000000")]:
        history = request(PATH + f"?asOf=2024-{month:02}-01T00:00:00Z")
        assert history["periods"][0]["facts"]["operating_income"]["value"] == expected

    assumptions = dict(years=5, bear=.01, base=.05, bull=.09, margin=.18,
                       tax=.25, reinvestment=.30, wacc=.10, terminal=.02,
                       price=32, shares=10_000_000, debt=42_000_000,
                       excessCash=20_000_000, otherClaims=0)
    value = request(PATH + "/valuation" + cutoff, assumptions)
    prices = [s["perShare"] for s in value["scenarios"]]
    assert [round(price, 2) for price in prices] == [30.13, 36.07, 42.90]
    assert abs(value["sensitivity"][4]["perShare"] - prices[1]) < 1e-8
    print("Fixture import, raw archive, revisions and scenario valuation verified.")


if __name__ == "__main__":
    main()
