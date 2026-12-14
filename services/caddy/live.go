package caddy

import (
	"context"
	"encoding/json"
	"net"
	"reflect"
	"strconv"
)

// Caddy's /adapt returns the native document inside result. Compare the
// decoded objects so key ordering and whitespace don't trigger reloads.
func sameDocument(live, adapted []byte) bool {
	var doc, envelope map[string]any
	if json.Unmarshal(live, &doc) != nil || json.Unmarshal(adapted, &envelope) != nil {
		return false
	}
	result, ok := envelope["result"].(map[string]any)
	return ok && doc != nil && reflect.DeepEqual(doc, result)
}

// HTTPListeners uses only the running HTTP servers, never the admin port.
func (c *AdminClient) HTTPListeners(ctx context.Context) (map[uint16]bool, error) {
	raw, err := c.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	var config struct {
		Apps struct {
			HTTP struct {
				Servers map[string]struct{ Listen []string }
			}
		}
	}
	if err = json.Unmarshal(raw, &config); err != nil {
		return nil, err
	}
	ports := map[uint16]bool{}
	for _, srv := range config.Apps.HTTP.Servers {
		for _, addr := range srv.Listen {
			host, p, err := net.SplitHostPort(addr)
			if err != nil || (host != "" && host != "0.0.0.0" && host != "::") {
				continue
			}
			if port, err := strconv.ParseUint(p, 10, 16); err == nil && port > 0 {
				ports[uint16(port)] = true
			}
		}
	}
	return ports, nil
}
