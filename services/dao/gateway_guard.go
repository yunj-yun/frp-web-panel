package dao

import (
	"fmt"
	"strings"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/yunj-yun/frp-web-panel/models"
	"gorm.io/gorm"
)

// Check the actual route domain so a local service change remains possible.
func checkGatewayBindings(db *gorm.DB, user models.UserInfo, old *models.ProxyConfig, serverID string, next *v1.TypedProxyConfig) error {
	if old == nil || old.Model == nil || old.Type != "http" {
		return nil
	}
	var routes []models.GatewayRoute
	if err := db.Where(gatewayRouteScope(user)).Where("proxy_id = ?", old.ID).Find(&routes).Error; err != nil {
		return err
	}
	if len(routes) == 0 {
		return nil
	}
	var host string
	if next != nil && serverID == old.ServerID {
		var server models.Server
		if err := db.Where("server_id = ?", serverID).First(&server).Error; err != nil {
			return err
		}
		cfg, err := server.GetConfigContent()
		if err != nil {
			return err
		}
		host = cfg.SubDomainHost
	}
	for _, route := range routes {
		if next != nil && route.ServerID == serverID && next.GetBaseConfig().Name == old.Name && ExposesDomain(*next, host, route.Domain) {
			continue
		}
		return fmt.Errorf("tunnel %q is bound to HTTPS gateway %s:%d, remove or change the route first", old.Name, route.Domain, route.ListenPort)
	}
	return nil
}

func ExposesDomain(cfg v1.TypedProxyConfig, host, domain string) bool {
	h, ok := cfg.ProxyConfigurer.(*v1.HTTPProxyConfig)
	if !ok || h == nil {
		return false
	}
	normalize := func(s string) string { return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".") }
	for _, d := range h.CustomDomains {
		if normalize(d) == normalize(domain) {
			return true
		}
	}
	return h.SubDomain != "" && host != "" && normalize(h.SubDomain+"."+host) == normalize(domain)
}
