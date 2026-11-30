//go:build e2e

package e2e

import (
	"context"
	"strconv"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func nodeMetrics(ctx context.Context, t *testing.T) string {
	t.Helper()
	pods, err := cs.CoreV1().Pods(driverNS()).List(ctx, metav1.ListOptions{LabelSelector: "app.kubernetes.io/component=node"})
	if err != nil || len(pods.Items) != 1 {
		t.Fatalf("node plugin pods: %v", err)
	}
	b, err := cs.CoreV1().Pods(driverNS()).ProxyGet("http", pods.Items[0].Name, "9809", "/metrics", nil).DoRaw(ctx)
	if err != nil {
		t.Fatalf("scrape node plugin: %v", err)
	}
	return string(b)
}

func samples(text, name string, labelPairs ...string) []float64 {
	var out []float64
	for _, line := range strings.Split(text, "\n") {
		rest, ok := strings.CutPrefix(line, name+"{")
		if !ok {
			continue
		}
		labels, value, ok := strings.Cut(rest, "} ")
		if !ok {
			continue
		}
		match := true
		for _, w := range labelPairs {
			match = match && strings.Contains(","+labels+",", ","+w+",")
		}
		if v, err := strconv.ParseFloat(value, 64); match && err == nil {
			out = append(out, v)
		}
	}
	return out
}

func poolID(ctx context.Context, t *testing.T, consumer string) string {
	t.Helper()
	p, err := cs.CoreV1().Pods(driverNS()).Get(ctx, mountPodOf(ctx, t, consumer), metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return p.Labels["mergerfs.csi.blackdark.github.io/id"]
}
