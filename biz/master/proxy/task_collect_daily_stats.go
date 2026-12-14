package proxy

import (
	"context"
	"time"

	"github.com/samber/lo"
	"github.com/yunj-yun/frp-web-panel/models"
	"github.com/yunj-yun/frp-web-panel/services/app"
	"github.com/yunj-yun/frp-web-panel/services/dao"
	"github.com/yunj-yun/frp-web-panel/utils/logger"
	"gorm.io/gorm"
)

func CollectDailyStats(appInstance app.Application) error {
	ctx := app.NewContext(context.Background(), appInstance)
	return appInstance.GetDBManager().GetDefaultDB().Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		proxies, err := dao.NewQuery(ctx).AdminGetAllProxyStats(tx)
		if err != nil {
			logger.Logger(context.Background()).WithError(err).Error("CollectDailyStats cannot get proxies")
			return err
		}

		proxyDailyStats := lo.Map(proxies, func(item *models.ProxyStatsEntity, _ int) *models.HistoryProxyStats {

			statDate := time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, now.Location())
			return &models.HistoryProxyStats{
				ProxyID:        item.ProxyID,
				ServerID:       item.ServerID,
				ClientID:       item.ClientID,
				OriginClientID: item.OriginClientID,
				Name:           item.Name,
				Type:           item.Type,
				UserID:         item.UserID,
				TenantID:       item.TenantID,
				TrafficIn:      item.HistoryTrafficIn,
				TrafficOut:     item.HistoryTrafficOut,
				StatDate:       statDate,
			}
		})

		if err := dao.NewMutation(ctx).AdminMSaveTodyStats(tx, proxyDailyStats); err != nil {
			logger.Logger(context.Background()).WithError(err).Error("CollectDailyStats cannot save stats")
			return err
		}

		logger.Logger(ctx).Infof("CollectDailyStats success")

		return nil
	})
}
