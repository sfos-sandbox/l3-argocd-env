# SFOS L3 live check

A sandbox repository for `sfos-livecheck` (docs/replays/l3-setup.md). The
check resets this branch to a known base whose test fails, lets SFOS fix it
with a deterministic agent ($0 model spend), waits for CI on the exact
commit and merges through the code host. Do not keep other work here.
