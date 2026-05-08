package main

import (
	"fmt"
	"os"
	"scan_opc/config"
	"scan_opc/logger"
	"scan_opc/node"
	output "scan_opc/writer"
	"time"
)

func main() {
	startTime := time.Now()
	fmt.Println("========================================")
	fmt.Println("       OPC UA 节点扫描工具 v1.0")
	fmt.Println("========================================")
	fmt.Println()

	if err := logger.Init(""); err != nil {
		fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		os.Exit(1)
	}

	cfg, err := config.Load("config.toml")
	if err != nil {
		logger.Errorf("加载配置失败: %v", err)
		os.Exit(1)
	}

	logger.Infof("配置文件加载成功")
	logger.Infof("服务器: %s", cfg.Server.Endpoint)
	logger.Infof("共 %d 个扫描任务", len(cfg.Scan))

	scanner := node.NewScanner(cfg)
	if err := scanner.Connect(); err != nil {
		logger.Errorf("连接服务器失败: %v", err)
		os.Exit(1)
	}
	defer scanner.Disconnect()

	var totalCount int

	for i, scanCfg := range cfg.Scan {
		fmt.Println()
		logger.Infof("=== 扫描任务 %d/%d ===", i+1, len(cfg.Scan))
		logger.Infof("根节点: %s, 输出文件: %s, 最大深度: %d",
			scanCfg.RootNode, scanCfg.OutputFile, scanCfg.MaxDepth)

		csvWriter, err := output.NewCSVWriter(scanCfg.OutputFile)
		if err != nil {
			logger.Errorf("创建CSV写入器失败: %v", err)
			continue
		}

		if err := scanner.Scan(scanCfg.RootNode, scanCfg.MaxDepth, csvWriter); err != nil {
			logger.Errorf("扫描节点失败: %v", err)
			csvWriter.Close()
			continue
		}

		csvWriter.Close()
		totalCount += csvWriter.Count()
	}

	duration := time.Since(startTime)
	fmt.Println()
	fmt.Println("========================================")
	fmt.Printf("全部扫描完成! 共 %d 个任务, 总计 %d 条记录\n", len(cfg.Scan), totalCount)
	fmt.Printf("总耗时: %v\n", duration)
	fmt.Println("========================================")
}
