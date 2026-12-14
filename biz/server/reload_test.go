package server

import (
	"net"
	"testing"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/yunj-yun/frp-web-panel/services/tunnel"
)

func TestReloadReleasesHTTPListenerAndRestoresOnConflict(t *testing.T) {
	listen := func() net.Listener {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	control, http, busy := listen(), listen(), listen()
	defer busy.Close()
	port := func(l net.Listener) int { return l.Addr().(*net.TCPAddr).Port }
	config := func(host string, vhost int) *v1.ServerConfig {
		cfg := &v1.ServerConfig{}
		cfg.BindAddr = "127.0.0.1"
		cfg.BindPort = port(control)
		cfg.VhostHTTPPort = vhost
		cfg.SubDomainHost = host
		return cfg
	}
	ctrl := tunnel.NewServerController()
	control.Close()
	http.Close()
	defer ctrl.Delete("test")
	for _, host := range []string{"first.test", "second.test"} {
		if err := applyFrpsConfig(ctrl, "test", config(host, port(http))); err != nil {
			t.Fatal(err)
		}
	}
	if err := applyFrpsConfig(ctrl, "test", config("conflict.test", port(busy))); err == nil {
		t.Fatal("expected port conflict")
	}
	if h := ctrl.Get("test"); h == nil || h.GetCommonCfg().SubDomainHost != "second.test" {
		t.Fatal("previous service was not restored")
	}
	ctrl.Delete("test")
	for _, l := range []net.Listener{control, http} {
		probe, err := net.Listen("tcp", l.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		probe.Close()
	}
}
