package lima

import (
	"context"
	"errors"
	"net/netip"
	"reflect"
	"slices"
	"testing"
)

// Output of "ip -4 addr" in Debian 13 (iproute2) and Alpine 3.24 (BusyBox).
const (
	debianAddresses = `1: lo: <LOOPBACK,UP,LOWER_UP> mtu 65536 qdisc noqueue state UNKNOWN group default qlen 1000
    inet 127.0.0.1/8 scope host lo
       valid_lft forever preferred_lft forever
2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc fq_codel state UP group default qlen 1000
    altname enx5255555ae6ed
    inet 10.0.0.1/24 metric 200 brd 10.0.0.255 scope global dynamic eth0
       valid_lft 3141sec preferred_lft 3141sec
3: lima1@if7: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc noqueue state UP group default
    inet 192.168.1.40/24 brd 192.168.1.255 scope global dynamic lima1
`
	alpineAddresses = `1: lo: <LOOPBACK,UP,LOWER_UP> mtu 65536 qdisc noqueue state UNKNOWN group default qlen 1000
    inet 127.0.0.1/8 scope host lo
       valid_lft forever preferred_lft forever
2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc pfifo_fast state UP group default qlen 1000
    inet 192.168.5.15/24 brd 192.168.5.255 scope global dynamic noprefixroute eth0
       valid_lft 86155sec preferred_lft 75355sec
`
)

func TestClientGuestAddresses(t *testing.T) {
	runner := &fakeRunner{result: Result{Stdout: []byte(debianAddresses)}}
	got, err := Client{Runner: runner}.GuestAddresses(context.Background(), "lab-1")
	want := []GuestAddress{
		{Interface: "eth0", Address: netip.MustParsePrefix("10.0.0.1/24")},
		{Interface: "lima1", Address: netip.MustParsePrefix("192.168.1.40/24")},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("GuestAddresses() = (%v, %v)", got, err)
	}
	command := runner.commands[0]
	if !slices.Equal(command.Args,
		[]string{"shell", "--start=false", "--workdir=/", "lab-1", "ip", "-4", "addr"}) || command.Detached {
		t.Errorf("command = %+v", command)
	}
	if got := parseGuestAddresses([]byte(alpineAddresses)); len(got) != 1 ||
		got[0] != (GuestAddress{Interface: "eth0", Address: netip.MustParsePrefix("192.168.5.15/24")}) {
		t.Errorf("BusyBox = %v", got)
	}
}

// The answer comes from the guest: what is not well formed is left out.
func TestGuestAddressesIgnoreWhatCannotBeTrusted(t *testing.T) {
	output := "    inet 10.9.9.9/24 scope global before-any-interface\n" +
		"2: bad name!: <UP>\n    inet 10.1.1.1/24 scope global x\n" +
		"3: eth0: <UP>\n    inet nonsense scope global eth0\n    inet 300.1.1.1/24 scope global eth0\n" +
		"    inet6 fd00::1/64 scope global\n    inet 10.0.0.1/24 scope global eth0\n"
	got := parseGuestAddresses([]byte(output))
	if len(got) != 1 || got[0].Address != netip.MustParsePrefix("10.0.0.1/24") {
		t.Errorf("addresses = %v", got)
	}
	for name, client := range map[string]Client{
		"failure":  {Runner: &fakeRunner{err: errors.New("down")}},
		"bad name": {Runner: &fakeRunner{}},
	} {
		instance := "lab-1"
		if name == "bad name" {
			instance = "--start"
		}
		if _, err := client.GuestAddresses(context.Background(), instance); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
