package node

import (
	"context"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	corev1 "k8s.io/api/core/v1"

	"github.com/BlackDark/csi-driver-mergerfs/internal/mountpod"
)

var poolSeries = []string{"csi_mergerfs_pool_info", "csi_mergerfs_branch_size_bytes", "csi_mergerfs_branch_available_bytes"}

func collectorRegistry(s *Server) *prometheus.Registry {
	reg := prometheus.NewRegistry()
	reg.MustRegister(s.Collector())
	return reg
}

func TestPoolInfoAndBranchCapacity(t *testing.T) {
	h := newHarness(t)
	p := h.publish()
	eventually(t, "branch capacity", func() bool { return allMeasured(p) })
	reg := collectorRegistry(h.srv)
	want := `
# HELP csi_mergerfs_branch_available_bytes Bytes available to unprivileged users under a pool branch (statfs).
# TYPE csi_mergerfs_branch_available_bytes gauge
csi_mergerfs_branch_available_bytes{branch="0",id="ID",mode="RW",type="hostPath"} 60
csi_mergerfs_branch_available_bytes{branch="1",id="ID",mode="NC",type="pvcRef"} 60
# HELP csi_mergerfs_branch_size_bytes Size of the filesystem under a pool branch (statfs).
# TYPE csi_mergerfs_branch_size_bytes gauge
csi_mergerfs_branch_size_bytes{branch="0",id="ID",mode="RW",type="hostPath"} 100
csi_mergerfs_branch_size_bytes{branch="1",id="ID",mode="NC",type="pvcRef"} 100
# HELP csi_mergerfs_pool_info 1 per pool, naming its consumer pod.
# TYPE csi_mergerfs_pool_info gauge
csi_mergerfs_pool_info{id="ID",pod_name="jellyfin-0",pod_namespace="media",volume_id="vol-1"} 1
`
	if err := testutil.GatherAndCompare(reg, strings.NewReader(strings.ReplaceAll(want, "ID", p.id)), poolSeries...); err != nil {
		t.Error(err)
	}

	if _, err := h.srv.NodeUnpublishVolume(context.Background(), &csi.NodeUnpublishVolumeRequest{VolumeId: "vol-1", TargetPath: h.target()}); err != nil {
		t.Fatal(err)
	}
	if n, err := testutil.GatherAndCount(reg, poolSeries...); err != nil || n != 0 {
		t.Errorf("%d pool series after unpublish (%v)", n, err)
	}
}

func TestLostPoolKeepsInfoOnly(t *testing.T) {
	h := newHarness(t)
	p := h.publish()
	eventually(t, "branch capacity", func() bool { return allMeasured(p) })
	pod := h.mountPods()[0]
	pod.Status.Phase = corev1.PodFailed
	h.srv.MountPodChanged(&pod, false)
	eventually(t, "mount pod deleted", func() bool { return len(h.mountPods()) == 0 })
	h.srv.Wait()
	reg := collectorRegistry(h.srv)
	for name, want := range map[string]int{"csi_mergerfs_pool_info": 1, "csi_mergerfs_branch_size_bytes": 0, "csi_mergerfs_branch_available_bytes": 0} {
		if n, err := testutil.GatherAndCount(reg, name); err != nil || n != want {
			t.Errorf("%s: %d series, want %d (%v)", name, n, want, err)
		}
	}
}

func TestAdoptKeepsBranches(t *testing.T) {
	h := newHarness(t)
	p := h.publish()
	h.addMount(p.fuseDir)
	restarted := New(h.srv.cfg, h.srv.deps)
	if err := restarted.Adopt(context.Background()); err != nil {
		t.Fatal(err)
	}
	adopted := restarted.getPool(p.id)
	if adopted == nil || !reflect.DeepEqual(adopted.branches, p.branches) || len(p.branches) != 2 {
		t.Fatalf("adopted branches %+v, published %+v", adopted, p.branches)
	}
	eventually(t, "adopted branch capacity", func() bool { return allMeasured(adopted) })
	restarted.stopPool(adopted)
}

func allMeasured(p *pool) bool {
	for i := range p.capacity {
		if p.capacity[i].Load() == nil {
			return false
		}
	}
	return true
}

func TestBranchCapacityPerBranch(t *testing.T) {
	hung := make(chan struct{})
	defer close(hung)
	s := New(Config{}, Deps{Statfs: func(path string) (Usage, error) {
		switch path {
		case "/remote":
			<-hung
		case "/broken":
			return Usage{}, syscall.ENOTCONN
		}
		return Usage{TotalBytes: 10, AvailableBytes: 4}, nil
	}})
	p := s.newPool("id", "/t", "vol", nil, []mountpod.Branch{{Path: "/remote"}, {Path: "/local"}, {Path: "/broken"}})
	defer close(p.served)
	s.watchCapacity(p)
	eventually(t, "local branch measured", func() bool { return p.capacity[1].Load() != nil })
	if p.capacity[0].Load() != nil || p.capacity[2].Load() != nil {
		t.Error("hung or failing branch measured")
	}
	if got := p.sample().branches; len(got) != 1 || got[0].index != 1 || got[0].avail != 4 {
		t.Errorf("samples %+v", got)
	}
}
