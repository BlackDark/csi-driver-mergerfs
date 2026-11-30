# Metrics

The node plugin and controller serve Prometheus `/metrics` on port `metrics.port` (default 9809), behind headless `<release>-node-metrics` and `<release>-controller-metrics` Services. `metrics.serviceMonitor.enabled` adds a ServiceMonitor (needs the `monitoring.coreos.com/v1` CRDs). The endpoints are unauthenticated plain HTTP. Mount Pods serve no metrics: mergerfs has none.

`metrics.dashboard.enabled` adds a ConfigMap labelled `grafana_dashboard: "1"` for the Grafana sidecar, with `charts/csi-driver-mergerfs/dashboards/csi-driver-mergerfs.json`: RPC rate, errors and latency, pools by state, unhealthy and lost pools, adoptions, workload heals, pool health by pool id, pools with their consumer pods, free space on RW branches, and Mount Pod memory and CPU. The last two read cAdvisor's `container_*` series (kubelet `/metrics/cadvisor`), since mergerfs itself has no metrics.

| Series | Type | Labels | Component |
|---|---|---|---|
| `csi_mergerfs_requests_total` | counter | `method`, `code` | node, controller |
| `csi_mergerfs_request_duration_seconds` | histogram | `method` | node, controller |
| `csi_mergerfs_pools` | gauge | `state` = `starting`, `ready`, `lost` | node |
| `csi_mergerfs_mount_healthy` | gauge | `id`, `volume_id` | node |
| `csi_mergerfs_pool_info` | gauge, always 1 | `id`, `volume_id`, `pod_namespace`, `pod_name` | node |
| `csi_mergerfs_branch_size_bytes` | gauge | `id`, `branch`, `type`, `mode` | node |
| `csi_mergerfs_branch_available_bytes` | gauge | `id`, `branch`, `type`, `mode` | node |
| `csi_mergerfs_mount_lost_total` | counter | | node |
| `csi_mergerfs_adoptions_total` | counter | `result` = `adopted`, `cleaned` | node |
| `csi_mergerfs_workload_heals_total` | counter | `result` = `evicted`, `skipped`, `blocked` | node |

Plus the Go runtime and process collectors. Labels carry volume IDs, pool ids and consumer pod names, never branch paths or options.

`pool_info` names the consumer pod (`pod_name`, not `pod`: the scrape target already sets `pod` to the node plugin pod). It stays while `mount_healthy` does, also for a lost pool, so alerts can join on `id`.

The branch series are the `statfs` of each branch on the node, measured every 30s in the background, each branch on its own, so a hung branch stalls neither scrapes nor the other branches. `branch` is the index in `branches`; `type` and `mode` are the spec values (`hostPath`, `pvcRef`, `csiRef`, `emptyDirRef`; `RW`, `NC`, `RO`). A prefixed branch reports its volume, not the tmpfs above it. A branch whose `statfs` fails has no series. They go away when the pool is lost or unpublished. A pool adopted from a Mount Pod created before 0.5 (no `branches` annotation) has none until its consumer restarts.

Alert ideas: `increase(csi_mergerfs_mount_lost_total[10m]) > 0`; `csi_mergerfs_pools{state="lost"} > 0` for longer than the consumers need to restart; `csi_mergerfs_mount_healthy == 0` with `* on (id) group_left (pod_namespace, pod_name) csi_mergerfs_pool_info` to name the consumer; `csi_mergerfs_branch_available_bytes{mode="RW"}` close to the pool's `minfreespace` (default 4G): below it creates fail, with `EROFS` when the pool has `NC` or `RO` branches ([volume parameters](volume-parameters.md#branches)).
