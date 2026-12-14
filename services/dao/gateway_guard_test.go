package dao

import (
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/yunj-yun/frp-web-panel/models"
	"gorm.io/gorm"
)

func TestGatewayRollbackAndBinding(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&models.GatewayRoute{}, &models.Server{}, &models.PortReservation{}); err != nil {
		t.Fatal(err)
	}
	user := &models.UserEntity{UserID: 7, TenantID: 9, Status: models.STATUS_NORMAL}
	server := &models.ServerEntity{ServerID: "s", UserID: 7, TenantID: 9}
	config := models.DefaultServerConfig()
	if err = server.SetConfigContent(config); err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&models.Server{ServerEntity: server}).Error; err != nil {
		t.Fatal(err)
	}
	config.VhostHTTPPort = 8080
	if err = server.SetConfigContent(config); err != nil {
		t.Fatal(err)
	}
	route := &models.GatewayRoute{ServerID: "s", UserID: 7, TenantID: 9, ProxyID: 1, Domain: "demo.test", ListenPort: 443, UpstreamPort: 8080}
	failure := errors.New("reservation failure")
	err = db.Transaction(func(tx *gorm.DB) error {
		if e := prepareGatewayTx(tx, user, route, server); e != nil {
			return e
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	var stored models.Server
	if err = db.First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	current, err := stored.GetConfigContent()
	if err != nil || current.VhostHTTPPort != 0 {
		t.Fatal(current, err)
	}
	var n int64
	if err = db.Model(&models.PortReservation{}).Count(&n).Error; err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if err = db.Create(route).Error; err != nil {
		t.Fatal(err)
	}
	old := &models.ProxyConfig{Model: &gorm.Model{ID: 1}, ProxyConfigEntity: &models.ProxyConfigEntity{Type: "http", ServerID: "s"}}
	if checkGatewayBindings(db, user, old, "", nil) == nil {
		t.Fatal("deleted a bound HTTP proxy")
	}
	old.ID = 2
	if err = checkGatewayBindings(db, user, old, "", nil); err != nil {
		t.Fatal(err)
	}
}
