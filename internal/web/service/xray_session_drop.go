package service

import (
	"go.uber.org/atomic"

	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/logger"
)

var pendingXraySessionDrop atomic.Bool

func removalLeavesXraySessions(inbound *model.Inbound) bool {
	if inbound == nil || !inbound.Enable || inbound.NodeID != nil {
		return false
	}
	switch inbound.Protocol {
	case model.WireGuard, model.MTProto:
		return false
	default:
		return true
	}
}

func endDroppedClientSessions(inbound *model.Inbound) bool {
	on, err := (&SettingService{}).GetRestartXrayOnClientDisable()
	if err != nil {
		logger.Warning("get RestartXrayOnClientDisable failed:", err)
	}
	if on && removalLeavesXraySessions(inbound) {
		pendingXraySessionDrop.Store(true)
	}
	return on
}

func (s *XrayService) QueueSessionDropRestart() {
	pendingXraySessionDrop.Store(true)
}

func (s *XrayService) RestartXrayDroppingSessions() error {
	return s.restartXray(false, true)
}
