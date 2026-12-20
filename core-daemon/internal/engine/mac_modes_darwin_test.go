//go:build mac_release

package engine

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/hacrubin/hacbox/core-shared/controller"
	"github.com/miekg/dns"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing/common/bufio"
	M "github.com/sagernet/sing/common/metadata"
)

// Offline transports give the same name a different answer per mode. The
// test uses the real DNS router and both DNS handlers over in-memory pipes.
func offlineModes() map[string]string {
	const common = `{"inbounds":[{"type":"mixed","tag":"mixed-in","listen":"127.0.0.1","listen_port":0}],
		"route":{"default_domain_resolver":"dns-direct","rules":[{"port":[53],"action":"hijack-dns"}],"final":`
	const local = `{"type":"hosts","tag":"dns-direct","predefined":{"mode.invalid":"192.0.2.1"}}`
	const rest = common + `"proxy"},"outbounds":[{"type":"direct","tag":"direct"},{"type":"direct","tag":"proxy"}],
		"dns":{"servers":[` + local + `,{"type":"hosts","tag":"dns-remote","predefined":{"mode.invalid":"192.0.2.2"}},
		{"type":"hosts","tag":"rule-dns","predefined":{"mode.invalid":"192.0.2.3"}}],"final":"dns-remote"`
	return map[string]string{
		"RULE":   rest + `,"rules":[{"domain":"mode.invalid","server":"rule-dns"}]}}`,
		"GLOBAL": rest + `}}`,
		"DIRECT": common + `"direct"},"outbounds":[{"type":"direct","tag":"direct"}],
			"dns":{"servers":[` + local + `],"final":"dns-direct"}}`,
	}
}

func TestMacOutboundPersistentDNS(t *testing.T) {
	raw := offlineModes()
	e := New(t.TempDir(), t.TempDir())
	if err := e.StartMacModes(raw, "GLOBAL", controller.Defaults(), controller.RuntimeProfiles{ActiveID: 1}); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	router := &modeRouter{e.box.Router(), e.modes}
	m := adapter.InboundContext{Inbound: "mixed-in", Destination: M.ParseSocksaddr("192.0.2.99:53")}
	tcp, stream := net.Pipe()
	udp, packets := net.Pipe()
	defer tcp.Close()
	defer udp.Close()
	go router.RouteConnectionEx(e.ctx, stream, m, nil)
	go router.RoutePacketConnectionEx(e.ctx, bufio.NewUnbindPacketConnWithAddr(packets, m.Destination), m, nil)
	clients := map[string]*dns.Conn{
		"tcp": {Conn: tcp},
		"udp": {Conn: bufio.NewUnbindPacketConnWithAddr(udp, m.Destination).(net.Conn)},
	}
	prev := "GLOBAL"
	for _, mode := range []string{"GLOBAL", "DIRECT", "RULE", "GLOBAL"} {
		if !e.SwitchMacMode(prev, mode, raw[prev], raw[mode], 1) {
			t.Fatal(mode)
		}
		prev = mode
		for network, client := range clients {
			client.SetDeadline(time.Now().Add(3 * time.Second))
			if err := client.WriteMsg(new(dns.Msg).SetQuestion("mode.invalid.", dns.TypeA)); err != nil {
				t.Fatal(mode, network, err)
			}
			answer, err := client.ReadMsg()
			want := map[string]string{"DIRECT": "192.0.2.1", "GLOBAL": "192.0.2.2", "RULE": "192.0.2.3"}[mode]
			if err != nil || len(answer.Answer) != 1 || answer.Answer[0].(*dns.A).A.String() != want {
				t.Fatalf("%s %s: want %s, got %v (%v)", mode, network, want, answer, err)
			}
		}
	}
}

func TestMacOutboundRejectDifferentResolvers(t *testing.T) {
	for from, to := range map[string]string{"192.0.2.1": "192.0.2.9", `"default_domain_resolver":"dns-direct"`: `"default_domain_resolver":"dns-local"`} {
		raw := offlineModes()
		raw["DIRECT"] = strings.Replace(raw["DIRECT"], from, to, 1)
		if _, ok := macModeConfig(raw); ok {
			t.Fatalf("ignored resolver difference %q", from)
		}
	}
}
