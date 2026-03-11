package cmd

import (
	"log/slog"

	"github.com/spf13/cobra"
	gitlab "github.com/xanzy/go-gitlab"
)

var projectUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "批量更新 GitLab 项目成员权限，可选更新保护分支规则",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig(configPath)
		if err != nil {
			slog.Error("加载配置失败", "error", err)
			return err
		}

		client, err := gitlab.NewClient(cfg.GitLabToken, gitlab.WithBaseURL(cfg.GitLabURL))
		if err != nil {
			slog.Error("创建 GitLab 客户端失败", "error", err)
			return err
		}

		projectID := projectIDFlag
		accessLevel := gitlab.AccessLevelValue(accessLevelFlag)

		slog.Info("开始更新项目成员权限", "project", projectID, "access_level", accessLevel)

		members, _, err := client.ProjectMembers.ListAllProjectMembers(projectID, nil, nil)
		if err != nil {
			slog.Error("获取项目成员失败", "project", projectID, "error", err)
			return err
		}

		for _, m := range members {
			if m.ID == 0 {
				continue
			}
			opt := &gitlab.EditProjectMemberOptions{
				AccessLevel: &accessLevel,
			}
			_, _, err := client.ProjectMembers.EditProjectMember(projectID, m.ID, opt, nil)
			if err != nil {
				slog.Error("更新项目成员权限失败", "user_id", m.ID, "project", projectID, "error", err)
			} else {
				slog.Info("更新项目成员权限成功", "user_id", m.ID, "project", projectID, "access_level", accessLevel)
			}
		}

		if branchNameFlag != "" {
			accessLevel := gitlab.DeveloperPermissions
			if branchAccessFlag == "maintainer" {
				accessLevel = gitlab.MaintainerPermissions
			}
			opt := &gitlab.ProtectRepositoryBranchesOptions{
				Name:                 gitlab.String(branchNameFlag),
				PushAccessLevel:      gitlab.AccessLevel(gitlab.AccessLevelValue(accessLevel)),
				MergeAccessLevel:     gitlab.AccessLevel(gitlab.AccessLevelValue(accessLevel)),
				UnprotectAccessLevel: gitlab.AccessLevel(gitlab.AccessLevelValue(gitlab.MaintainerPermissions)),
			}
			_, _, err := client.ProtectedBranches.ProtectRepositoryBranches(projectID, opt, nil)
			if err != nil {
				slog.Error("保护分支更新失败", "branch", branchNameFlag, "project", projectID, "error", err)
			} else {
				slog.Info("保护分支更新成功", "branch", branchNameFlag, "project", projectID, "access_level", branchAccessFlag)
			}
		}

		slog.Info("项目成员权限更新完成", "project", projectID)
		return nil
	},
}

var (
	projectIDFlag    string
	accessLevelFlag  int
	branchNameFlag   string
	branchAccessFlag string
)

func init() {
	projectUpdateCmd.Flags().StringVar(&projectIDFlag, "id", "", "项目 ID 或路径（必填）")
	projectUpdateCmd.Flags().IntVar(&accessLevelFlag, "access-level", 30, "权限等级：10=Guest, 20=Reporter, 30=Developer, 40=Maintainer, 50=Owner")
	projectUpdateCmd.Flags().StringVar(&branchNameFlag, "branch", "", "分支名称（可选）")
	projectUpdateCmd.Flags().StringVar(&branchAccessFlag, "branch-access", "developer", "分支访问权限：developer/maintainer")

	_ = projectUpdateCmd.MarkFlagRequired("id")
	_ = projectUpdateCmd.MarkFlagRequired("access-level")

	projectCmd.AddCommand(projectUpdateCmd)
}

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "管理 GitLab 项目成员权限及保护分支",
}

var projectUpdateAllCmd = &cobra.Command{
	Use:   "update-all",
	Short: "批量更新所有项目中的成员权限",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig(configPath)
		if err != nil {
			slog.Error("加载配置失败", "error", err)
			return err
		}

		client, err := gitlab.NewClient(cfg.GitLabToken, gitlab.WithBaseURL(cfg.GitLabURL))
		if err != nil {
			slog.Error("创建 GitLab 客户端失败", "error", err)
			return err
		}

		accessLevel := gitlab.AccessLevelValue(accessLevelFlag)

		slog.Info("开始批量更新所有项目成员权限", "access_level", accessLevel)

		// 获取所有项目
		projects, _, err := client.Projects.ListProjects(&gitlab.ListProjectsOptions{})
		if err != nil {
			slog.Error("获取项目列表失败", "error", err)
			return err
		}

		for _, p := range projects {
			slog.Info("正在更新项目成员权限", "project", p.PathWithNamespace)

			members, _, err := client.ProjectMembers.ListAllProjectMembers(p.ID, nil, nil)
			if err != nil {
				slog.Error("获取项目成员失败", "project", p.PathWithNamespace, "error", err)
				continue
			}

			for _, m := range members {
				if m.ID == 0 {
					continue
				}
				opt := &gitlab.EditProjectMemberOptions{
					AccessLevel: &accessLevel,
				}
				_, _, err := client.ProjectMembers.EditProjectMember(p.ID, m.ID, opt, nil)
				if err != nil {
					slog.Error("更新项目成员权限失败", "user_id", m.ID, "project", p.PathWithNamespace, "error", err)
				} else {
					slog.Info("更新项目成员权限成功", "user_id", m.ID, "project", p.PathWithNamespace, "access_level", accessLevel)
				}
			}
		}

		slog.Info("所有项目成员权限更新完成")
		return nil
	},
}

func init() {
	projectUpdateAllCmd.Flags().IntVar(&accessLevelFlag, "access-level", 30, "权限等级：10=Guest, 20=Reporter, 30=Developer, 40=Maintainer, 50=Owner")
	_ = projectUpdateAllCmd.MarkFlagRequired("access-level")

	projectCmd.AddCommand(projectUpdateAllCmd)
}

func init() {
	rootCmd.AddCommand(projectCmd)
}
