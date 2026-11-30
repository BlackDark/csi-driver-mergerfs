//go:build e2e

package e2e

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

// TestPoolEmptyDirAndHostPath: an emptyDir RW branch over an allowed hostPath NC branch
// (the "local + remote" layout). Creates land on the emptyDir, reads see both, renames work.
func TestPoolEmptyDirAndHostPath(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	remote := hostDir(t, "pool-remote", map[string]string{"remote.txt": "remote"})
	branches := `[{"type":"emptyDirRef","volumeName":"local"},{"type":"hostPath","path":"` + remote + `","mode":"NC"}]`
	createPod(c, t, "pool", podSpec(emptyDir("local"), poolVolume("media", branches, "category.create=ff,cache.files=off")))
	waitRunning(c, t, "pool")
	out := mustSh(c, t, "pool", `cat /media/remote.txt; echo new > /media/new.txt; mv /media/new.txt /media/moved.txt;
		ls /local; mount | grep ' /media ' | cut -d' ' -f5`)
	if out != "remotemoved.txt\nfuse.mergerfs\n" {
		t.Errorf("got %q", out)
	}
	if got := nodeExec(t, "ls "+remote); got != "remote.txt\n" {
		t.Errorf("NC branch got a create: %q", got)
	}
	if got := nodeExec(t, zombieShimParents); strings.Contains(got, "mergerfs") {
		t.Errorf("a running mergerfs holds a zombie shim: parents %q", got)
	}
}

const zombieShimParents = `for p in $(cat /proc/[0-9]*/stat 2>/dev/null | sed -n 's/.*(mergerfs-fuserm) Z \([0-9]*\) .*/\1/p'); do
	cat /proc/$p/comm 2>/dev/null; done; true`

// TestBranchModes: RO refuses actions on its files; NC takes no creates but allows them.
func TestBranchModes(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	ro := hostDir(t, "modes-ro", map[string]string{"ro.txt": "ro"})
	branches := `[{"type":"emptyDirRef","volumeName":"rw"},{"type":"hostPath","path":"` + ro + `","mode":"RO"},` +
		`{"type":"emptyDirRef","volumeName":"nc","mode":"NC"}]`
	createPod(c, t, "modes", podSpec(emptyDir("rw"), emptyDir("nc"), poolVolume("u", branches, "category.create=mfs")))
	waitRunning(c, t, "modes")
	if _, err := sh(c, t, "modes", "rm /u/ro.txt"); err == nil || !strings.Contains(err.Error(), "Read-only") {
		t.Errorf("unlink on RO branch: %v", err)
	}
	out := mustSh(c, t, "modes", "echo a > /u/a.txt; ls /rw; ls /nc | wc -l")
	if out != "a.txt\n0\n" {
		t.Errorf("creates: %q", out)
	}
}

func TestRejectOutsideAllowlist(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	createPod(c, t, "reject-host", podSpec(poolVolume("u", `[{"type":"hostPath","path":"/etc"}]`, "")))
	waitEvent(c, t, "reject-host", "FailedMount", `hostPath "/etc" is not under an allowed host path`)
}

func TestRejectUnusedVolume(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	spec := podSpec(poolVolume("u", `[{"type":"emptyDirRef","volumeName":"unused"}]`, ""))
	spec.Volumes = append(spec.Volumes, emptyDir("unused")) // in volumes, not in volumeMounts
	createPod(c, t, "reject-unused", spec)
	waitEvent(c, t, "reject-unused", "FailedMount", `volume "unused" is not in any container's volumeMounts`)
}

func TestRejectOption(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	createPod(c, t, "reject-opt", podSpec(emptyDir("a"), poolVolume("u", `[{"type":"emptyDirRef","volumeName":"a"}]`, "log.file=/tmp/x")))
	waitEvent(c, t, "reject-opt", "FailedMount", `"log.file" is not allowed`)
}

// TestDynamicVolume: a StorageClass whose parameters become the pool's attributes.
func TestDynamicVolume(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	dir := hostDir(t, "dynamic", map[string]string{"seed.txt": "seed"})
	sc := &storageClass{name: "e2e-mergerfs", branches: `[{"type":"hostPath","path":"` + dir + `"}]`}
	sc.create(c, t)
	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{Name: "dynamic", Namespace: appNS},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			StorageClassName: ptr.To(sc.name),
			Resources:        corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: oneGi}},
		},
	}
	_ = cs.CoreV1().PersistentVolumeClaims(appNS).Delete(c, pvc.Name, metav1.DeleteOptions{})
	if _, err := cs.CoreV1().PersistentVolumeClaims(appNS).Create(c, pvc, metav1.CreateOptions{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.CoreV1().PersistentVolumeClaims(appNS).Delete(c, pvc.Name, metav1.DeleteOptions{}) })
	vol := corev1.Volume{Name: "data", VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "dynamic"}}}
	createPod(c, t, "dynamic", podSpec(vol))
	waitRunning(c, t, "dynamic")
	if out := mustSh(c, t, "dynamic", "cat /data/seed.txt; echo x > /data/w.txt"); out != "seed" {
		t.Errorf("got %q", out)
	}
	if got := nodeExec(t, "ls "+dir); got != "seed.txt\nw.txt\n" {
		t.Errorf("host dir: %q", got)
	}
}

// TestPrefixBranch: the systemd layout. A hostPath RW disk with all/ and usenet/, and a
// "remote" volume mounted at all/ through prefix. The pool merges all/ from both, keeps
// usenet/ local, puts creates under all/ on the disk, and NC still unlinks and renames
// remote files. The remote here is an inline volume of this driver: a real CSI mount.
func TestPrefixBranch(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	local := hostDir(t, "prefix-local", map[string]string{"marker": "local"})
	remote := hostDir(t, "prefix-remote", nil)
	nodeExec(t, "mkdir -p "+local+"/all/tv/Bar "+local+"/usenet "+remote+"/tv/Foo && echo foo > "+remote+"/tv/Foo/ep1 && "+
		"echo old > "+remote+"/tv/Foo/old && chown -R 1000:1000 "+local+" "+remote)
	branches := `[{"type":"hostPath","path":"` + local + `"},{"type":"csiRef","volumeName":"remote","mode":"NC","prefix":"all"}]`
	createPod(c, t, "prefix", podSpec(
		poolVolume("remote", `[{"type":"hostPath","path":"`+remote+`"}]`, ""),
		poolVolume("media", branches, "category.create=ff")))
	waitRunning(c, t, "prefix")
	out := mustSh(c, t, "prefix", `ls /media; ls /media/all/tv; cat /media/all/tv/Foo/ep1;
		echo new > /media/all/tv/Foo/ep2; rm /media/all/tv/Foo/old; mv /media/all/tv/Foo/ep1 /media/all/tv/Foo/ep1.mkv; ls /media/all/tv/Foo`)
	if out != "all\nmarker\nusenet\nBar\nFoo\nfoo\nep1.mkv\nep2\n" {
		t.Errorf("pool: %q", out)
	}
	if got := nodeExec(t, "cd "+local+" && find all -type f; cd "+remote+" && find . -type f"); got != "all/tv/Foo/ep2\n./tv/Foo/ep1.mkv\n" {
		t.Errorf("branches after writes: %q", got)
	}
}

// TestPrefixFollowsRemount: a remount of a prefixed branch volume after the pool
// started (a replaced rclone Mount Pod) shows up below the prefix (HostToContainer).
func TestPrefixFollowsRemount(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	local := hostDir(t, "prefix-remount", nil)
	branches := `[{"type":"hostPath","path":"` + local + `"},{"type":"emptyDirRef","volumeName":"remote","mode":"NC","prefix":"a/b"}]`
	createPod(c, t, "prefix-remount", podSpec(emptyDir("remote"), poolVolume("media", branches, "cache.files=off,cache.entry=0,cache.attr=0")))
	waitRunning(c, t, "prefix-remount")
	mustSh(c, t, "prefix-remount", "echo before > /remote/f")
	if out := mustSh(c, t, "prefix-remount", "cat /media/a/b/f"); out != "before\n" {
		t.Fatalf("before remount: %q", out)
	}
	pod, err := cs.CoreV1().Pods(appNS).Get(c, "prefix-remount", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	dir := "/var/lib/kubelet/pods/" + string(pod.UID) + "/volumes/kubernetes.io~empty-dir/remote"
	t.Cleanup(func() { _, _ = exec.Command("docker", "exec", kindNode(), "umount", "-l", dir).CombinedOutput() })
	nodeExec(t, "mount -t tmpfs -o uid=1000,gid=1000 e2e-remount "+dir+" && echo after > "+dir+"/f")
	if out := mustSh(c, t, "prefix-remount", "cat /media/a/b/f"); out != "after\n" {
		t.Errorf("after remount: %q", out)
	}
}

func TestRejectPrefixRW(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	createPod(c, t, "reject-prefix", podSpec(emptyDir("a"),
		poolVolume("u", `[{"type":"emptyDirRef","volumeName":"a","prefix":"all"}]`, "")))
	waitEvent(c, t, "reject-prefix", "FailedMount", "branches[0]: prefix needs mode NC or RO")
}

// TestPrefixStatfs: the dirs above a prefixed volume add nothing to the pool's size.
// The local branch is its own 64M tmpfs, so a disk-backed parent (the kubelet disk,
// 0.4.0) would show up as extra size; the parent tmpfs adds at most 1Mi.
func TestPrefixStatfs(t *testing.T) {
	t.Parallel()
	c := ctx(t)
	local := filepath.Join(hostRoot, "prefix-statfs")
	t.Cleanup(func() {
		_, _ = exec.Command("docker", "exec", kindNode(), "sh", "-c", "umount -l "+local+"; rm -rf "+local).CombinedOutput()
	})
	nodeExec(t, "mkdir -p "+local+" && mount -t tmpfs -o size=64m,uid=1000,gid=1000 e2e-statfs "+local)
	branches := `[{"type":"hostPath","path":"` + local + `"},{"type":"emptyDirRef","volumeName":"remote","mode":"NC","prefix":"all"}]`
	createPod(c, t, "prefix-statfs", podSpec(emptyDir("remote"), poolVolume("media", branches, "")))
	waitRunning(c, t, "prefix-statfs")
	kb := lines(t, mustSh(c, t, "prefix-statfs", "stat -f -c '%b %S' /media | awk '{print $1 * $2 / 1024}'"))
	if kb < 64*1024 || kb > 65*1024 {
		t.Errorf("pool size %d KiB, want the 64M local branch plus at most 1Mi", kb)
	}

	id := `id="` + poolID(c, t, "prefix-statfs") + `"`
	var m string
	poll(c, t, "pool metrics", func() (bool, error) {
		m = nodeMetrics(c, t)
		return len(samples(m, "csi_mergerfs_branch_size_bytes", id)) == 2, nil
	})
	if got := samples(m, "csi_mergerfs_pool_info", id, `pod_namespace="`+appNS+`"`, `pod_name="prefix-statfs"`); len(got) != 1 {
		t.Errorf("pool_info: %v", got)
	}
	if got := samples(m, "csi_mergerfs_branch_size_bytes", id, `branch="0"`, `type="hostPath"`, `mode="RW"`); len(got) != 1 || got[0] != 64<<20 {
		t.Errorf("hostPath branch size: %v", got)
	}
	if got := samples(m, "csi_mergerfs_branch_size_bytes", id, `branch="1"`, `type="emptyDirRef"`, `mode="NC"`); len(got) != 1 || got[0] <= 1<<20 {
		t.Errorf("prefixed branch size %v: want its volume, not the 1Mi tmpfs above it", got)
	}
	if got := samples(m, "csi_mergerfs_branch_available_bytes", id, `branch="0"`); len(got) != 1 || got[0] <= 0 || got[0] > 64<<20 {
		t.Errorf("hostPath branch available: %v", got)
	}
	deletePod(c, t, "prefix-statfs")
	poll(c, t, "pool metrics gone", func() (bool, error) {
		return !strings.Contains(nodeMetrics(c, t), id), nil
	})
}
