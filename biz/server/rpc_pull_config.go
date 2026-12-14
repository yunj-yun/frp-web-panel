package server

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/samber/lo"
	"github.com/yunj-yun/frp-web-panel/conf"
	"github.com/yunj-yun/frp-web-panel/defs"
	"github.com/yunj-yun/frp-web-panel/pb"
	"github.com/yunj-yun/frp-web-panel/services/app"
	"github.com/yunj-yun/frp-web-panel/services/server"
	"github.com/yunj-yun/frp-web-panel/utils"
	"github.com/yunj-yun/frp-web-panel/utils/logger"
)

func PullConfig(appInstance app.Application, serverID, serverSecret string) error {
	ctx := app.NewContext(context.Background(), appInstance)

	logger.Logger(ctx).Infof("start to pull server config, serverID: [%s]", serverID)

	cli := appInstance.GetMasterCli()
	resp, err := cli.Call().PullServerConfig(ctx, &pb.PullServerConfigReq{
		Base: &pb.ServerBase{
			ServerId:     serverID,
			ServerSecret: serverSecret,
		},
	})
	if err != nil {
		logger.Logger(context.Background()).WithError(err).Error("cannot pull server config")
		return err
	}

	if len(resp.GetServer().GetConfig()) == 0 {
		logger.Logger(ctx).Infof("server [%s] config is empty, wait for server init", serverID)
		return nil
	}

	s, err := utils.LoadServerConfig([]byte(resp.GetServer().GetConfig()), true)
	if err != nil {
		logger.Logger(context.Background()).WithError(err).Error("cannot load server config")
		return err
	}

	InjectAuthPlugin(ctx, s)
	return applyFrpsConfig(appInstance.GetServerController(), serverID, s)
}

// RPC updates and periodic pulls can race for the same listener.
var reloadMu sync.Mutex

func applyFrpsConfig(ctrl app.ServerController, id string, cfg *v1.ServerConfig) error {
	reloadMu.Lock()
	defer reloadMu.Unlock()
	cfg.Complete()
	old := ctrl.Get(id)
	if old != nil {
		if reflect.DeepEqual(old.GetCommonCfg(), cfg) {
			return nil
		}
		ctrl.Delete(id)
	}
	start := func(config *v1.ServerConfig) error {
		handler, err := server.NewServerHandler(config)
		if err != nil {
			return err
		}
		ctrl.Add(id, handler)
		ctrl.Run(id)
		return nil
	}
	if err := start(cfg); err != nil {
		if old != nil {
			if restoreErr := start(old.GetCommonCfg()); restoreErr != nil {
				return fmt.Errorf("reload frps: %w, restore previous config: %v", err, restoreErr)
			}
		}
		return fmt.Errorf("reload frps: %w", err)
	}
	return nil
}

func InjectAuthPlugin(ctx *app.Context, cfg *v1.ServerConfig) {
	cfg.HTTPPlugins = lo.Filter(cfg.HTTPPlugins, func(item v1.HTTPPluginOptions, _ int) bool {
		return item.Name != defs.FRP_Plugin_Multiuser
	})
	cfg.HTTPPlugins = append(
		cfg.HTTPPlugins,
		conf.FRPsAuthOption(ctx.GetApp().GetConfig()),
	)
}
