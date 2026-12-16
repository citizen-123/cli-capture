# About retry backoff in `beacon`

Why does `beacon` wait longer between failed health checks instead of polling on a fixed schedule, and why does it stop without retrying when a TLS handshake fails? This topic examines the network mechanics and failure assumptions behind `beacon`'s retry strategy, leaving configuration steps and flag specifications to sibling guides.

## Why fixed intervals amplify outages

Historically, early monitoring scripts retried failed HTTP probes at fixed intervals such as every two seconds. That approach works when one probe checks an isolated server, because one extra request per second rarely stresses an upstream server.

In distributed fleets, fixed intervals break down. When an upstream service restarts or drops packets under heavy load, dozens of `beacon` agents notice the timeout at the same instant. If every agent waits two seconds and fires again in unison, the synchronized wave hits the recovering service like a denial-of-service spike. Network engineers call this pattern a thundering herd.

An HTTP retry loop in `beacon` is analogous to collision avoidance in shared Ethernet networks. When two devices transmit at once and collide, both wait a random interval that grows after each failure so they stop stepping on each other. Unlike Ethernet frames that collide on a local wire, HTTP health checks also hold open sockets, TLS state, and load-balancer slots on the target server, which makes synchronized retries even more costly.

## How exponential backoff with jitter works

When a probe encounters a transient failure, `beacon` interacts with the upstream endpoint as follows:

- **First failure.** A connection timeout or HTTP 503 response signals temporary saturation, so `beacon` schedules a short delay before attempting again.
- **Repeated failures.** Each consecutive failure doubles the base wait window so that the upstream service has breathing room while queues drain.
- **Randomized jitter.** `beacon` adds a random offset to each delay so that independent agents spread their retries across time instead of aligning on the same second.
- **Retry cap.** Once attempts exhaust the configured ceiling, `beacon` reports the endpoint as unhealthy so alerting pipelines react within a predictable window.

Backoff with jitter outperforms fixed polling in production clusters because it breaks synchronized retry storms. The trade-off is slower detection of a brief one-second blip, because a check that fails twice may wait several seconds before confirming recovery, yet preventing secondary outages outweighs saving two seconds on recovery detection.

## Weighing alternatives and failure classes

Some teams prefer fixed short retries because steady intervals simplify incident timelines and alert math. Fixed retries can fit a closed lab environment with one probe and ample server headroom. In multi-region deployments, though, predictable timing becomes a liability the moment an upstream dependency degrades.

Not every failure deserves a retry. Transient network glitches and HTTP 502 or 503 responses often resolve on their own, so `beacon` retries them. A TLS certificate mismatch, an expired certificate, or an HTTP 401 authentication rejection points to a configuration defect rather than short-lived congestion.

The reason `beacon` fails fast on TLS verification errors is twofold. First, retrying an expired certificate ten times wastes time and fills logs without any chance of success. Second, treating TLS failures as silent transient noise hides security regressions until a broader outage strikes. A strict fail-fast stance forces operators to notice broken trust chains right away.

## Related documentation

- For step-by-step instructions on tuning retry windows and custom certificate authorities, see [How to configure retry policies](../how-to/configure-retry-policies.md).
- For the complete list of retry flags, default durations, and `beacon.yaml` fields, see the [`beacon check` reference](../reference/beacon-check.md).
- For a guided first walkthrough with a local endpoint, see the [`beacon` getting-started tutorial](../tutorial/first-health-check.md).
