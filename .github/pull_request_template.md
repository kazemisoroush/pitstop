## What?

<!-- One sentence. -->

## Why?

<!-- One sentence. -->

## References

<!-- Links to issues, decisions, or prior pull requests. -->

## Review Checklist

- [ ] Unit tests cover the new behaviour, and the ones they replace are gone
- [ ] `make check` passes locally
- [ ] Any change to a Ceph pool or the cluster topology passes `make guard`
- [ ] Any change to the feature set updates `testdata/feature_contract.json` on both sides
- [ ] Metrics, alerts and the runbook were updated if the failure modes changed
- [ ] No secret, credential, or customer identifier is in the diff
