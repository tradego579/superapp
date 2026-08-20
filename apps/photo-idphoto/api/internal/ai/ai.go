// Package ai 证件照 AI 图像处理：人像抠图（ONNX u2net）、人脸检测（pigo）、
// 质量检测、证件照生成与工具类图像处理。
// 模型/动态库缺失时优雅降级：Available()=false，服务其余功能不受影响。
package ai

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	ort "github.com/yalue/onnxruntime_go"
)

// Config AI 配置（由 config.Config.AI 转换而来，避免包依赖）
type Config struct {
	ModelPath   string
	ORTLibPath  string
	CascadePath string
	MaxSide     int
}

var (
	cfgMu sync.RWMutex
	cfg   = Config{ModelPath: "./models/u2net_human_seg.onnx", CascadePath: "./assets/facefinder", MaxSide: 1280}

	envOnce sync.Once
	envOK   bool
)

// Init 启动时初始化：加载 onnxruntime 动态库 + 初始化环境 + 预载人脸检测级联。
// 失败仅记日志，不 panic，服务其余功能照常。
func Init(c Config) {
	cfgMu.Lock()
	if c.ModelPath != "" {
		cfg.ModelPath = c.ModelPath
	}
	cfg.ORTLibPath = c.ORTLibPath
	if c.CascadePath != "" {
		cfg.CascadePath = c.CascadePath
	}
	if c.MaxSide > 0 {
		cfg.MaxSide = c.MaxSide
	}
	cfgMu.Unlock()

	initEnv()
	if envOK {
		log.Printf("[ai] onnxruntime environment initialized")
	} else {
		log.Printf("[ai] onnxruntime unavailable, matting endpoints will degrade (503)")
	}
	if faceAvailable() {
		log.Printf("[ai] face detector cascade loaded")
	} else {
		log.Printf("[ai] face cascade unavailable, face/quality checks will degrade")
	}
}

func getCfg() Config {
	cfgMu.RLock()
	defer cfgMu.RUnlock()
	return cfg
}

func initEnv() {
	envOnce.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[ai] ort init panic: %v", r)
				envOK = false
			}
		}()
		c := getCfg()
		lib := c.ORTLibPath
		if lib == "" {
			name := "libonnxruntime.so"
			if runtime.GOOS == "darwin" {
				name = "libonnxruntime.dylib"
			}
			cand := filepath.Join("lib", name)
			if _, err := os.Stat(cand); err == nil {
				abs, _ := filepath.Abs(cand)
				lib = abs
			}
		}
		if lib != "" {
			if _, err := os.Stat(lib); err == nil {
				ort.SetSharedLibraryPath(lib)
			} else {
				log.Printf("[ai] ort lib not found at %s, falling back to system library", lib)
			}
		}
		if err := ort.InitializeEnvironment(); err != nil {
			log.Printf("[ai] ort InitializeEnvironment: %v", err)
			envOK = false
			return
		}
		envOK = true
	})
}
