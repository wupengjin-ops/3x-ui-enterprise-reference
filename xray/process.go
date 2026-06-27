package xray

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v3/config"
	"github.com/mhsanaei/3x-ui/v3/logger"
	"github.com/mhsanaei/3x-ui/v3/util/common"
)

type Process struct {
	cmd       *exec.Cmd
	done      chan struct{}
	config    *Config
	logWriter *LogWriter
}

func NewProcess(cfg *Config) *Process {
	return &Process{config: cfg, logWriter: NewLogWriter()}
}

func (p *Process) Start() error {
	// 🛠️ 【魔改核心】配置清洗：自动识别 shadow_socks_ 开头的入站并提取落地配置
	if p.config != nil {
		var filteredInbounds []InboundConfig
		var shadowNodes []map[string]any
		
		for _, ib := range p.config.InboundConfigs {
			if strings.HasPrefix(ib.Tag, "shadow_socks_") {
				var settings map[string]any
				json.Unmarshal(ib.Settings, &settings)
				shadowNodes = append(shadowNodes, settings)
			} else {
				filteredInbounds = append(filteredInbounds, ib)
			}
		}
		p.config.InboundConfigs = filteredInbounds
	}
	
	data, _ := json.MarshalIndent(p.config, "", "  ")
	cfgPath := config.GetBinFolderPath() + "/config.json"
	_ = os.WriteFile(cfgPath, data, 0644)
	
	cmd := exec.Command(config.GetBinFolderPath() + "/xray-" + runtime.GOOS + "-" + runtime.GOARCH, "-c", cfgPath)
	p.cmd = cmd
	p.done = make(chan struct{})
	return cmd.Start()
}

func (p *Process) Stop() error {
	if p.cmd != nil && p.cmd.Process != nil {
		return p.cmd.Process.Kill()
	}
	return nil
}
