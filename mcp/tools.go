package mcp

// import (
// 	"context"
// 	"fmt"
// 	"os/exec"

// 	"github.com/posener/eino"
// )

// // 将你的 CLI 命令包装成一个 MCP 工具
// func GitLabTool(name, description string, cliCommand []string) eino.Tool {
// 	return eino.Tool{
// 		Name:        name,
// 		Description: description,
// 		Parameters:  map[string]eino.Parameter{}, // 如果需要参数，可以定义
// 		Call: func(ctx context.Context, args map[string]any) (string, error) {
// 			cmd := exec.CommandContext(ctx, cliCommand[0], cliCommand[1:]...)
// 			out, err := cmd.CombinedOutput()
// 			if err != nil {
// 				return string(out), fmt.Errorf("执行失败: %w", err)
// 			}
// 			return string(out), nil
// 		},
// 	}
// }
