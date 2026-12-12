# Peer metrics

A peer that refuses a daemon or stops answering is a condition, not a fault:
it belongs in a series an alert reads, not in Sentry and not in a log line.
Each guard counts its calls by class and every daemon serving a registry
registers `peer_up` and `peer_calls_total` over its guards and holds
(`error-handling/infrastructure.md`, Peers). What is left is reading them and
widening who serves them.

## Order

1. Alerts in the deployment's observability rules, beside
   `UpstreamCallsFailing`: a peer down past a window, and a peer answering
   `forbidden` - a token expired or missing a privilege, whether a caller's call
   or a tick's met it. One dashboard over both series by daemon, peer and class.
   The series appear with each scraped daemon's next deploy
2. Every deployed daemon serves its registry, in waves of about five. The code
   is the same in each: the option gains `Metric option.Web`, `main` calls
   `a.Metric()` and sets `o.Metric.Address`, and `Run` builds `metric.New()`,
   serves it as a second server and hands it the workers
   (`m.Peers(d.Workers())`, which `unmeasured_peers` then holds). The deploying
   repository's manifests gain a `metric` container port of 9090, a `metric`
   port on the Service and a `ServiceMonitor`; no daemon runs on the host
   network, so the fixed port is safe beside a web `hostPort`. A daemon with no
   guard or hold has nothing to serve - `metric.New` starts an empty registry -
   and gets none until it measures something. Each wave changes images and shows
   its series only after its deploy. Of the deployed daemons with a peer,
   gobandd is the one left, waiting on the NetBox client's migration to build
   again. What is left in a repository:
   `for d in pkg/tool/*/daemon; do t=${d%/daemon}; grep -rlq 'metric.New()' --include=*.go $t || echo $t; done`,
   which also lists the daemons that run only on a workstation. Nothing scrapes
   those - Prometheus reads the cluster and a few static hosts, and they would
   share one default metrics port on one machine - so they serve no registry
   until scraping the workstation is decided. The deploying side holds that a
   served metric port is exposed and scraped once declared; what nothing holds
   yet is that a deployed daemon with a peer declares one at all - only its code
   knows it has peers, and only the manifests know it is deployed
3. One fact, one channel. Once the alerts have fired for real, the guard's own
   Sentry reports of the same conditions retire: the outage captured after
   `Lasting` (`go:pkg/peer/outage_tracker`) and `Do`'s report of each distinct
   refusal. So do the "else log a line" branches beside background reporting
   (`daemon-ownership.md`, Order), which keep `classify.Reportable` for faults

## Open

- The per-host HTTP histogram (`go:pkg/web/observe_transport`, fed through
  `go:pkg/metric.Metric.Upstream` and the client builder's `Observe`) answers a
  different question - HTTP traffic and latency, not peer health - and only
  `go:pkg/netbox` feeds it. It stays where it is and is not extended without a
  need; `UpstreamCallsFailing` reads it, and whether that alert retires beside
  the peer alerts is decided with them (step 1)
- A call around the guard is not measured: gochromed's `readyState`
  (`daemon-ownership.md`) passes `unguarded_peer`
- goi9nd registers its series in Prometheus's global registry and serves it
  with `promhttp.Handler`, where every other daemon keeps its own
