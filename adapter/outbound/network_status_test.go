//go:build with_gvisor && !no_tailscale && !no_zerotier

package outbound

import (
	"testing"

	"github.com/metacubex/tailscale/ipn"
)

func captureStatus(t *testing.T) *[]NetworkStatus {
	t.Helper()
	var got []NetworkStatus
	SetNetworkStatusHook(func(s NetworkStatus) { got = append(got, s) })
	t.Cleanup(func() { SetNetworkStatusHook(nil) })
	return &got
}

func TestTailscaleReportStatus(t *testing.T) {
	got := captureStatus(t)
	ts := &Tailscale{Base: NewBase(BaseOption{Name: "ts1"})}

	ts.reportStatus(ipn.NeedsLogin, "https://login.tailscale.com/a/abc")
	ts.reportStatus(ipn.NoState, "https://login.tailscale.com/a/abc") // BrowseToURL 先于首个状态到达
	ts.reportStatus(ipn.Running, "")
	ts.reportStatus(ipn.NeedsMachineAuth, "")

	want := []NetworkStatus{
		{Kind: NetworkKindTailscale, Name: "ts1", State: NetworkStateNeedsLogin, AuthURL: "https://login.tailscale.com/a/abc", Message: "NeedsLogin"},
		{Kind: NetworkKindTailscale, Name: "ts1", State: NetworkStateNeedsLogin, AuthURL: "https://login.tailscale.com/a/abc", Message: "NoState"},
		{Kind: NetworkKindTailscale, Name: "ts1", State: NetworkStateRunning, Message: "Running"},
		{Kind: NetworkKindTailscale, Name: "ts1", State: NetworkStateNeedsMachineAuth, Message: "NeedsMachineAuth"},
	}
	if len(*got) != len(want) {
		t.Fatalf("got %d reports, want %d: %+v", len(*got), len(want), *got)
	}
	for i := range want {
		if (*got)[i] != want[i] {
			t.Errorf("report %d = %+v, want %+v", i, (*got)[i], want[i])
		}
	}
}

func TestZeroTierReportStatus(t *testing.T) {
	got := captureStatus(t)
	zt := &ZeroTier{Base: NewBase(BaseOption{Name: "zt1"})}
	zt.reportStatus(NetworkStateAccessDenied, "", "ZeroTier network access denied")
	want := NetworkStatus{Kind: NetworkKindZeroTier, Name: "zt1", State: NetworkStateAccessDenied, Message: "ZeroTier network access denied"}
	if len(*got) != 1 || (*got)[0] != want {
		t.Fatalf("got %+v, want [%+v]", *got, want)
	}
}

func TestReportWithoutHookIsNoop(t *testing.T) {
	SetNetworkStatusHook(nil)
	reportNetworkStatus(NetworkStatus{Name: "x"}) // 不 panic
}
