package server

import (
	"context"
	"github.com/yunj-yun/frp-web-panel/services/caddy"
	"os"
	"runtime"
	"time"

	"github.com/yunj-yun/frp-web-panel/biz/common"
	"github.com/yunj-yun/frp-web-panel/pb"
	"github.com/yunj-yun/frp-web-panel/services/app"
	"github.com/yunj-yun/frp-web-panel/services/ports"
	"github.com/yunj-yun/frp-web-panel/utils/logger"
)

func ReportNodePortSnapshot(appInstance app.Application, serverID, serverSecret string) error {
	if runtime.GOOS != "linux" || appInstance.GetMasterCli() == nil {
		return nil
	}

	sockets, err := ports.NewScanner().Scan(context.Background())
	if err != nil {
		return err
	}
	// Sibling containers share sockets but not process IDs. Only attribute
	// anonymous listeners confirmed by this node's running Caddy config.
	if url := os.Getenv("CADDY_ADMIN_URL"); url != "" {
		if admin, e := caddy.NewAdminClient(url, nil); e == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			listeners, _ := admin.HTTPListeners(ctx)
			cancel()
			for i, s := range sockets {
				if s.Protocol == "tcp" && s.Process == "" && listeners[s.Port] {
					sockets[i].Process = "caddy"
				}
			}
		}
	}
	_, err = appInstance.GetMasterCli().Call().ReportNodePortSnapshot(context.Background(), &pb.ReportNodePortSnapshotReq{
		ServerBase: &pb.ServerBase{ServerId: serverID, ServerSecret: serverSecret},
		ObservedAt: time.Now().UnixMilli(),
		Sockets:    common.PortSockets(sockets),
	})
	if err != nil {
		logger.Logger(context.Background()).WithError(err).Warnf("report server port snapshot failed, server id: [%s]", serverID)
	}
	return err
}
