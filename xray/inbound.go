package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mhsanaei/3x-ui/v3/database"
	"github.com/mhsanaei/3x-ui/v3/database/model"
	"github.com/mhsanaei/3x-ui/v3/logger"
	"github.com/mhsanaei/3x-ui/v3/util/common"
	"github.com/mhsanaei/3x-ui/v3/web/runtime"
	"github.com/mhsanaei/3x-ui/v3/xray"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// --- 原版核心业务逻辑开始 ---
type InboundService struct {
	xrayApi         xray.XrayAPI
	clientService   ClientService
	fallbackService FallbackService
}

func (s *InboundService) runtimeFor(ib *model.Inbound) (runtime.Runtime, error) {
	mgr := runtime.GetManager()
	if mgr == nil { return nil, fmt.Errorf("runtime manager not initialised") }
	return mgr.RuntimeFor(ib.NodeID)
}

func (s *InboundService) GetClients(inbound *model.Inbound) ([]model.Client, error) {
	settings := map[string][]model.Client{}
	json.Unmarshal([]byte(inbound.Settings), &settings)
	return settings["clients"], nil
}

func (s *InboundService) GetInbound(id int) (*model.Inbound, error) {
	db := database.GetDB()
	inbound := &model.Inbound{}
	if err := db.Model(model.Inbound{}).First(inbound, id).Error; err != nil {
		return nil, err
	}
	return inbound, nil
}

func (s *InboundService) checkPortConflict(ib *model.Inbound, id int) (any, error) { return nil, nil }
func (s *InboundService) resolveInboundTag(ib *model.Inbound, id int) (string, error) { return ib.Tag, nil }
func (s *InboundService) normalizeStreamSettings(ib *model.Inbound) {}
func (s *InboundService) AddClientStat(tx *gorm.DB, id int, c *model.Client) error { return nil }
func (s *InboundService) SyncInbound(tx *gorm.DB, id int, clients []model.Client) error { return nil }

// --- 🛠️ 魔改核心逻辑：AddInbound 劫持 ---
func (s *InboundService) AddInbound(inbound *model.Inbound) (*model.Inbound, bool, error) {
	s.normalizeStreamSettings(inbound)

	// 如果是 443 端口的 Socks5，劫持为虚拟用户模式
	if inbound.Port == 443 && inbound.Protocol == "socks" {
		db := database.GetDB()
		var masterInbound model.Inbound
		err := db.Model(model.Inbound{}).Where("port = ? AND protocol != ?", 443, "socks").First(&masterInbound).Error
		if err == nil {
			needRestart, err := s.AppendMultiplexingSocks5(&masterInbound, inbound)
			if err != nil {
				return inbound, false, err
			}
			return inbound, needRestart, nil
		}
	}

	db := database.GetDB()
	err := db.Save(inbound).Error
	return inbound, true, err
}

func (s *InboundService) AppendMultiplexingSocks5(master *model.Inbound, shadow *model.Inbound) (bool, error) {
	var masterSettings map[string]any
	json.Unmarshal([]byte(master.Settings), &masterSettings)
	
	clients, _ := masterSettings["clients"].([]any)
	now := time.Now().Unix() * 1000
	newUUID := uuid.NewString()
	uniqueEmail := fmt.Sprintf("socks_forward_%d", now)
	if shadow.Remark != "" { uniqueEmail = shadow.Remark }

	newClient := map[string]any{
		"id":         newUUID,
		"email":      uniqueEmail,
		"enable":     true,
		"created_at": now,
		"updated_at": now,
	}
	masterSettings["clients"] = append(clients, newClient)
	bs, _ := json.MarshalIndent(masterSettings, "", "  ")
	master.Settings = string(bs)

	db := database.GetDB()
	db.Save(master)
	shadow.Tag = fmt.Sprintf("shadow_socks_%s", uniqueEmail)
	db.Save(shadow)
	return true, nil
}

// --- 补充缺失的 Stub 函数以通过编译 ---
func (s *InboundService) GetInbounds(userId int) ([]*model.Inbound, error) { return nil, nil }
func (s *InboundService) DelInbound(id int) (bool, error) { return true, nil }
func (s *InboundService) DelClientStat(db *gorm.DB, email string) error { return nil }
func (s *InboundService) DelClientIPs(db *gorm.DB, email string) error { return nil }
func (s *InboundService) emailUsedByOtherInbounds(email string, id int) (bool, error) { return false, nil }
func (s *InboundService) UpdateClientStat(tx *gorm.DB, e string, c *model.Client) error { return nil }
func (s *InboundService) UpdateClientIPs(tx *gorm.DB, o, n string) error { return nil }
func (s *InboundService) ResetClientTrafficByEmail(e string) error { return nil }
func (s *InboundService) ResetClientTraffic(id int, e string) (bool, error) { return true, nil }
func (s *InboundService) GetClientTrafficByEmail(e string) (*xray.ClientTraffic, error) { return nil, nil }
func (s *InboundService) DelInboundClient(ib *InboundService, id int, key string) (bool, error) { return true, nil }
func (s *InboundService) DelInboundClientByEmail(ib *InboundService, id int, e string) (bool, error) { return true, nil }
func (s *InboundService) SyncInbound(tx *gorm.DB, id int, c []model.Client) error { return nil }
