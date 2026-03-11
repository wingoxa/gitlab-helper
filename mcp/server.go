// package mcp

// import (
// 	"context"
// 	"log"
// 	"os"

// 	"github.com/posener/eino"
// )

// func StartMCP() {
// 	tools := []eino.Tool{
// 		GitLabTool(
// 			"gitlab.update-group",
// 			"更新 GitLab 群组成员权限",
// 			[]string{"gitlab-admin", "group", "update", "--id", "GROUP_ID", "--access-level", "30"},
// 		),
// 		GitLabTool(
// 			"gitlab.update-project",
// 			"更新 GitLab 项目成员权限",
// 			[]string{"gitlab-admin", "project", "update", "--id", "PROJECT_ID", "--access-level", "30"},
// 		),
// 		GitLabTool(
// 			"gitlab.update-all-groups",
// 			"批量更新所有非白名单群组的成员权限",
// 			[]string{"gitlab-admin", "group", "update-all", "--access-level", "30"},
// 		),
// 		GitLabTool(
// 			"gitlab.update-all-projects",
// 			"批量更新所有项目的成员权限",
// 			[]string{"gitlab-admin", "project", "update-all", "--access-level", "30"},
// 		),
// 	}

// 	server := eino.NewServer("gitlab-admin", tools)

// 	// 使用标准输入输出作为传输
// 	if err := server.Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
// 		log.Fatalf("MCP 服务启动失败: %v", err)
// 	}
// }
