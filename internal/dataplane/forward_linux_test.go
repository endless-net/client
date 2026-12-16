package dataplane

import (
	"os"
	"strings"
	"testing"

	"github.com/endless-net/client/internal/state"
)

func TestForwardPolicyBoundary(t *testing.T) {
	id, _ := linuxPolicyFixture()
	receipt := state.LinuxNetworkReceipt{Owner: id.owner, Table: id.table}
	const host = "-P FORWARD DROP\n-A FORWARD -j DOCKER-USER\n"
	for _, listing := range []string{"", "-P FORWARD ACCEPT\n"} {
		if delta, err := forwardChanges(receipt, true, listing); err != nil || delta != "" {
			t.Fatalf("unrelated chain: %q %v", delta, err)
		}
	}
	delta, err := forwardChanges(receipt, true, host)
	if err != nil || strings.Count(delta, "-j ACCEPT") != 2 || !strings.Contains(delta, "-i en0123456789ab -m conntrack --ctstate NEW,ESTABLISHED --ctdir ORIGINAL -m connmark --mark 0x8a45ee3") || !strings.Contains(delta, "-o en0123456789ab -m conntrack --ctstate ESTABLISHED --ctdir REPLY -m connmark --mark 0x8a45ee3") {
		t.Fatalf("scope: %q %v", delta, err)
	}
	rules := strings.TrimSuffix(strings.TrimPrefix(delta, "*filter\n"), "COMMIT\n")
	if _, err := forwardChanges(receipt, false, host+strings.ReplaceAll(rules, "-j ACCEPT", "-j DROP")); err != ErrPolicyOwnership {
		t.Fatal("modified host rule was not preserved", err)
	}
	listing := host + strings.ReplaceAll(rules, id.owner, "other") + rules
	if again, err := forwardChanges(receipt, true, listing); err != nil || again != "" {
		t.Fatalf("duplicate: %q %v", again, err)
	}
	for _, active := range []bool{false, true} {
		if active {
			listing = strings.Replace(listing, "DROP", "ACCEPT", 1)
		}
		if retire, err := forwardChanges(receipt, active, listing); err != nil || retire != strings.ReplaceAll(delta, "-A FORWARD", "-D FORWARD") {
			t.Fatalf("retire: %q %v", retire, err)
		}
	}
}

func TestLinuxForwardHostReload(t *testing.T) {
	if !linuxNetworkTest(t) {
		return
	}
	ctx := t.Context()
	id, plan := linuxPolicyFixture()
	s := &LinuxSession{identity: id, receipt: state.LinuxNetworkReceipt{Owner: id.owner, Table: id.table}}
	w, err := watchForward()
	if err != nil {
		t.Fatal(err)
	}
	s.forward = w
	defer s.stopForwardWatch()
	apply := func(rules string) {
		t.Helper()
		if err := linuxNFTApply(ctx, rules); err != nil {
			t.Fatal(err, rules)
		}
	}
	check := func(want int) {
		t.Helper()
		listing, err := hostForward(ctx)
		if err != nil || !strings.HasPrefix(listing, "-P FORWARD DROP\n-A FORWARD -p tcp") || strings.Count(listing, "-A FORWARD") != want {
			t.Fatalf("host chain: %s %v", listing, err)
		}
	}
	if err := syncForward(ctx, s.receipt, true); err != nil {
		t.Fatal(err)
	}
	initial, err := plan.transaction(id, true, linuxDeny, nil)
	if err != nil {
		t.Fatal(err)
	}
	apply(initial)
	const host = `add table ip filter
add chain ip filter FORWARD { type filter hook forward priority 0; policy drop; }
add rule ip filter FORWARD tcp dport 25 drop
`
	for _, change := range []string{host, "flush chain ip filter FORWARD\nadd rule ip filter FORWARD tcp dport 25 drop\n", "delete table ip filter\n" + host} {
		apply(change)
		if err = s.reconcileForward(ctx); err != nil {
			t.Fatal(err)
		}
		check(3)
		if err = s.reconcileForward(ctx); err != nil {
			t.Fatal(err)
		}
		check(3)
	}
	apply("add rule ip filter FORWARD tcp dport 80 drop\n")
	if err = s.reconcileForward(ctx); err != nil {
		t.Fatal(err)
	}
	check(4)
	listing, err := hostForward(ctx)
	if err != nil || !strings.Contains(strings.Split(listing, "\n")[2], "--dport 80") {
		t.Fatal("host deny shadowed", err, listing)
	}
	// Simulate a process crash: the next process only has the ledger, no
	// session, netlink subscription or in-memory rule handles.
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	ledger := state.NewLinuxNetworkLedger(dir)
	s.receipt.Forward = true
	if err := ledger.Prepare(ctx, s.receipt); err != nil {
		t.Fatal(err)
	}
	s.stopForwardWatch()
	if err = CleanLinuxNetwork(ctx, ledger); err != nil {
		t.Fatal(err)
	}
	if err = CleanLinuxNetwork(ctx, ledger); err != nil {
		t.Fatal(err)
	}
	check(2)
}
