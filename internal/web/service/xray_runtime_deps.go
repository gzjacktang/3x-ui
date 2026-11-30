package service

import (
	"github.com/mhsanaei/3x-ui/v3/internal/web/runtime"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
)

func (s *XrayService) LocalRuntimeDeps() runtime.LocalDeps {
	return runtime.LocalDeps{
		APIPort:        s.GetXrayAPIPort,
		SetNeedRestart: s.SetToNeedRestart,
		InboundApplied: func(inbound *xray.InboundConfig) {
			if process := XrayProcess(); process != nil {
				process.PutInbound(inbound)
			}
		},
		InboundRemoved: func(tag string) {
			if process := XrayProcess(); process != nil {
				process.DropInbound(tag)
			}
		},
	}
}
