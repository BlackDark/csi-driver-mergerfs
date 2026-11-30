# Metrics

The node plugin and controller serve Prometheus `/metrics` on port `metrics.port` (default 9809), behind headless `<release>-node-metrics` and `<release>-controller-metrics` Services. `metrics.serviceMonitor.enabled` adds a ServiceMonitor (needs the `monitoring.coreos.com/v1` CRDs). The endpoints are unauthenticated plain HTTP. Mount Pods serve no metrics: mergerfs has none.

`metrics.dashboard.enabled` adds a ConfigMap labelled `grafana_dashboard: "1"` for the Grafana sidecar, with `charts/csi-driver-mergerfs/dashboards/csi-driver-mergerfs.json`: RPC rate, errors and latency, pools by state, unhealthy and lost pools, adoptions, workload heals, pool health by pool id, and Mount Pod memory and CPU. The last two read cAdvisor's `container_*` series (kubelet `/metrics/cadvisor`), since mergerfs itself has no metrics.

| Series | Type | Labels | Component |
|---|---|---|---|
| `csi_mergerfs_requests_total` | counter | `method`, `code` | node, controller |
| `csi_mergerfs_request_duration_seconds` | histogram | `method` | node, controller |
| `csi_mergerfs_pools` | gauge | `state` = `starting`, `ready`, `lost` | node |
| `csi_mergerfs_mount_healthy` | gauge | `id`, `volume_id` | node |
| `csi_mergerfs_mount_lost_total` | counter | | node |
| `csi_mergerfs_adoptions_total` | counter | `result` = `adopted`, `cleaned` | node |
| `csi_mergerfs_workload_heals_total` | counter | `result` = `evicted`, `skipped`, `blocked` | node |

Plus the Go runtime and process collectors. Labels carry volume IDs and pool ids, never branch paths or options.

Alert ideas: `increase(csi_mergerfs_mount_lost_total[10m]) > 0`; `csi_mergerfs_pools{state="lost"} > 0` for longer than the consumers need to restart.
