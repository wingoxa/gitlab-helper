// cmd/protected_branch.go

package cmd

import (
	"log"

	"github.com/spf13/cobra"
	gitlab "github.com/xanzy/go-gitlab"
)

var (
	projectID        int
	branchName       string
	mergeAccessLevel int
	pushAccessLevel  int
)

var protectedBranchCmd = &cobra.Command{
	Use:   "protected-branch",
	Short: "管理 GitLab 项目中的保护分支规则",
}

var addProtectedBranchCmd = &cobra.Command{
	Use:   "add",
	Short: "新增保护分支规则",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig(configPath)
		if err != nil {
			log.Printf("加载配置失败: %v", err)
			return err
		}

		client, err := gitlab.NewClient(cfg.GitLabToken, gitlab.WithBaseURL(cfg.GitLabURL))
		if err != nil {
			log.Printf("创建 GitLab 客户端失败: %v", err)
			return err
		}

		opt := &gitlab.ProtectRepositoryBranchesOptions{
			Name:                            gitlab.String(branchName),
			DevelopersCanPush:               gitlab.Bool(false),
			DevelopersCanMerge:              gitlab.Bool(false),
			PreventSecretDetectionHijacking: gitlab.Bool(false),
		}

		if mergeAccessLevel > 0 {
			opt.MergeAccessLevel = gitlab.AccessLevel(mergeAccessLevel)
		}
		if pushAccessLevel > 0 {
			opt.PushAccessLevel = gitlab.AccessLevel(pushAccessLevel)
		}

		_, err = client.ProtectedBranches.ProtectRepositoryBranches(projectID, opt)
		if err != nil {
			log.Printf("新增保护分支失败: %v", err)
			return err
		}

		log.Printf("成功新增保护分支 %s 到项目 %d", branchName, projectID)
		return nil
	},
}

var updateProtectedBranchCmd = &cobra.Command{
	Use:   "update",
	Short: "更新已有保护分支的权限",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig(configPath)
		if err != nil {
			log.Printf("加载配置失败: %v", err)
			return err
		}

		client, err := gitlab.NewClient(cfg.GitLabToken, gitlab.WithBaseURL(cfg.GitLabURL))
		if err != nil {
			log.Printf("创建 GitLab 客户端失败: %v", err)
			return err
		}

		opt := &gitlab.UnprotectRepositoryBranchesOptions{}
		if mergeAccessLevel > 0 {
			opt.MergeAccessLevel = gitlab.AccessLevel(mergeAccessLevel)
		}
		if pushAccessLevel > 0 {
			opt.PushAccessLevel = gitlab.AccessLevel(pushAccessLevel)
		}

		// 先取消保护
		_, err = client.ProtectedBranches.UnprotectRepositoryBranches(projectID, branchName)
		if err != nil {
			log.Printf("取消保护分支失败: %v", err)
			return err
		}

		// 重新保护
		opt2 := &gitlab.ProtectRepositoryBranchesOptions{
			Name:                            gitlab.String(branchName),
			MergeAccessLevel:                opt.MergeAccessLevel,
			PushAccessLevel:                 opt.PushAccessLevel,
			DevelopersCanPush:               gitlab.Bool(false),
			DevelopersCanMerge:              gitlab.Bool(false),
			PreventSecretDetectionHijacking: gitlab.Bool(false),
		}
		_, err = client.ProtectedBranches.ProtectRepositoryBranches(projectID, opt2)
		if err != nil {
			log.Printf("重新保护分支失败: %v", err)
			return err
		}

		log.Printf("成功更新保护分支 %s 的权限", branchName)
		return nil
	},
}

var updateAllProtectedBranchCmd = &cobra.Command{
	Use:   "update-all",
	Short: "批量更新所有项目中指定分支的保护权限",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig(configPath)
		if err != nil {
			log.Printf("加载配置失败: %v", err)
			return err
		}

		client, err := gitlab.NewClient(cfg.GitLabToken, gitlab.WithBaseURL(cfg.GitLabURL))
		if err != nil {
			log.Printf("创建 GitLab 客户端失败: %v", err)
			return err
		}

		whitelist := make(map[string]bool)
		for _, g := range cfg.GroupWhitelist {
			whitelist[g] = true
		}

		// 获取所有项目
		projects, _, err := client.Projects.ListProjects(&gitlab.ListProjectsOptions{})
		if err != nil {
			log.Printf("获取项目列表失败: %v", err)
			return err
		}

		optUnprotect := &gitlab.UnprotectRepositoryBranchesOptions{}
		if mergeAccessLevel > 0 {
			optUnprotect.MergeAccessLevel = gitlab.AccessLevel(mergeAccessLevel)
		}
		if pushAccessLevel > 0 {
			optUnprotect.PushAccessLevel = gitlab.AccessLevel(pushAccessLevel)
		}

		for _, p := range projects {
			// 检查是否属于白名单群组
			groupPath := p.Namespace.FullPath
			if whitelist[groupPath] {
				log.Printf("跳过白名单群组项目: %s", p.PathWithNamespace)
				continue
			}

			// 取消保护
			_, err = client.ProtectedBranches.UnprotectRepositoryBranches(p.ID, branchName)
			if err != nil {
				log.Printf("取消保护分支失败（项目 %s）: %v", p.PathWithNamespace, err)
				continue
			}

			// 重新保护
			optProtect := &gitlab.ProtectRepositoryBranchesOptions{
				Name:                            gitlab.String(branchName),
				MergeAccessLevel:                optUnprotect.MergeAccessLevel,
				PushAccessLevel:                 optUnprotect.PushAccessLevel,
				DevelopersCanPush:               gitlab.Bool(false),
				DevelopersCanMerge:              gitlab.Bool(false),
				PreventSecretDetectionHijacking: gitlab.Bool(false),
			}
			_, err = client.ProtectedBranches.ProtectRepositoryBranches(p.ID, optProtect)
			if err != nil {
				log.Printf("重新保护分支失败（项目 %s）: %v", p.PathWithNamespace, err)
			} else {
				log.Printf("成功更新项目 %s 的保护分支 %s 权限", p.PathWithNamespace, branchName)
			}
		}

		log.Printf("所有项目中分支 %s 的保护权限已更新完成", branchName)
		return nil
	},
}

func init() {
	protectedBranchCmd.PersistentFlags().StringVar(&branchName, "branch-name", "", "保护分支名称（如 main）")
	protectedBranchCmd.PersistentFlags().IntVar(&mergeAccessLevel, "merge-access-level", 40, "合并权限等级：10=Guest, 20=Reporter, 30=Developer, 40=Maintainer, 50=Owner")
	protectedBranchCmd.PersistentFlags().IntVar(&pushAccessLevel, "push-access-level", 40, "推送权限等级：10=Guest, 20=Reporter, 30=Developer, 40=Maintainer, 50=Owner")

	addProtectedBranchCmd.Flags().IntVar(&projectID, "project-id", 0, "项目 ID")
	_ = addProtectedBranchCmd.MarkFlagRequired("project-id")
	_ = addProtectedBranchCmd.MarkFlagRequired("branch-name")

	updateProtectedBranchCmd.Flags().IntVar(&projectID, "project-id", 0, "项目 ID")
	_ = updateProtectedBranchCmd.MarkFlagRequired("project-id")
	_ = updateProtectedBranchCmd.MarkFlagRequired("branch-name")

	cmd.RootCmd.AddCommand(protectedBranchCmd)
	protectedBranchCmd.AddCommand(addProtectedBranchCmd)
	protectedBranchCmd.AddCommand(updateProtectedBranchCmd)
	protectedBranchCmd.AddCommand(updateAllProtectedBranchCmd)
}
