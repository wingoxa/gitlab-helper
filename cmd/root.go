package cmd

import (
	"github.com/spf13/cobra"
)

var (
	configPath string
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "gitlab-hepler",
	Short: "GitLab 管理工具，支持批量更新群组/项目成员权限及保护分支",
	Long:  `gitlab-hepler 是一个用于批量管理 GitLab 群组、项目成员权限的 CLI 工具，支持保护分支更新。`,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "config.yaml", "配置文件路径")
}

func Execute() error {
	return rootCmd.Execute()
}
