package cmd

import (
	"log/slog"

	"github.com/spf13/cobra"
	"github.com/wingoxa/gitlab-helper/config"
	gitlab "github.com/xanzy/go-gitlab"
)

var groupUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "批量更新 GitLab 群组所有成员权限",
	RunE: func(cmd *cobra.Command, args []string) error {

		client, err := gitlab.NewClient(config.CFG.GitLabToken, gitlab.WithBaseURL(config.CFG.GitLabURL))
		if err != nil {
			slog.Error("创建 GitLab 客户端失败", "error", err)
			return err
		}

		groupID := groupIDFlag
		accessLevel := gitlab.AccessLevelValue(accessLevelFlag)

		slog.Info("开始更新群组成员权限", "group", groupID, "access_level", accessLevel)

		members, _, err := client.GroupMembers.ListAllGroupMembers(groupID, nil, nil)
		if err != nil {
			slog.Error("获取群组成员失败", "group", groupID, "error", err)
			return err
		}

		for _, m := range members {
			if m.ID == 0 {
				continue
			}
			opt := &gitlab.EditGroupMemberOptions{
				AccessLevel: &accessLevel,
			}
			_, _, err := client.GroupMembers.EditGroupMember(groupID, m.ID, opt, nil)
			if err != nil {
				slog.Error("更新群组成员权限失败", "user_id", m.ID, "group", groupID, "error", err)
			} else {
				slog.Info("更新群组成员权限成功", "user_id", m.ID, "group", groupID, "access_level", accessLevel)
			}
		}

		slog.Info("群组成员权限更新完成", "group", groupID)
		return nil
	},
}

var groupUpdateAllCmd = &cobra.Command{
	Use:   "update-all",
	Short: "批量更新所有群组（除白名单外）的成员权限",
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

		slog.Info("开始批量更新所有群组成员权限", "access_level", accessLevel)

		// 获取所有群组
		groups, _, err := client.Groups.ListGroups(&gitlab.ListGroupsOptions{})
		if err != nil {
			slog.Error("获取群组列表失败", "error", err)
			return err
		}

		whitelist := make(map[string]bool)
		for _, g := range cfg.GroupWhitelist {
			whitelist[g] = true
		}

		for _, g := range groups {
			if whitelist[g.FullPath] || whitelist[g.Name] || whitelist[g.Path] {
				slog.Info("跳过白名单群组", "group", g.FullPath)
				continue
			}

			slog.Info("正在更新群组成员权限", "group", g.FullPath)

			members, _, err := client.GroupMembers.ListAllGroupMembers(g.ID, nil, nil)
			if err != nil {
				slog.Error("获取群组成员失败", "group", g.FullPath, "error", err)
				continue
			}

			for _, m := range members {
				if m.ID == 0 {
					continue
				}
				opt := &gitlab.EditGroupMemberOptions{
					AccessLevel: &accessLevel,
				}
				_, _, err := client.GroupMembers.EditGroupMember(g.ID, m.ID, opt, nil)
				if err != nil {
					slog.Error("更新群组成员权限失败", "user_id", m.ID, "group", g.FullPath, "error", err)
				} else {
					slog.Info("更新群组成员权限成功", "user_id", m.ID, "group", g.FullPath, "access_level", accessLevel)
				}
			}
		}

		slog.Info("所有群组成员权限更新完成")
		return nil
	},
}

func init() {
	groupUpdateAllCmd.Flags().IntVar(&accessLevelFlag, "access-level", 30, "权限等级：10=Guest, 20=Reporter, 30=Developer, 40=Maintainer, 50=Owner")
	_ = groupUpdateAllCmd.MarkFlagRequired("access-level")

	groupCmd.AddCommand(groupUpdateAllCmd)
}

var (
	groupIDFlag     string
	accessLevelFlag int
)

func init() {
	groupUpdateCmd.Flags().StringVar(&groupIDFlag, "id", "", "群组 ID 或路径（必填）")
	groupUpdateCmd.Flags().IntVar(&accessLevelFlag, "access-level", 30, "权限等级：10=Guest, 20=Reporter, 30=Developer, 40=Maintainer, 50=Owner")

	_ = groupUpdateCmd.MarkFlagRequired("id")
	_ = groupUpdateCmd.MarkFlagRequired("access-level")

	groupCmd.AddCommand(groupUpdateCmd)
}

var groupCmd = &cobra.Command{
	Use:   "group",
	Short: "管理 GitLab 群组成员权限",
}

var groupUpdateAllCmd = &cobra.Command{
	Use:   "update-all",
	Short: "批量更新所有群组（除白名单外）的成员权限",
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

		slog.Info("开始批量更新所有群组成员权限", "access_level", accessLevel)

		// 获取所有群组
		groups, _, err := client.Groups.ListGroups(&gitlab.ListGroupsOptions{})
		if err != nil {
			slog.Error("获取群组列表失败", "error", err)
			return err
		}

		whitelist := make(map[string]bool)
		for _, g := range cfg.GroupWhitelist {
			whitelist[g] = true
		}

		for _, g := range groups {
			if whitelist[g.FullPath] || whitelist[g.Name] || whitelist[g.Path] {
				slog.Info("跳过白名单群组", "group", g.FullPath)
				continue
			}

			slog.Info("正在更新群组成员权限", "group", g.FullPath)

			members, _, err := client.GroupMembers.ListAllGroupMembers(g.ID, nil, nil)
			if err != nil {
				slog.Error("获取群组成员失败", "group", g.FullPath, "error", err)
				continue
			}

			for _, m := range members {
				if m.ID == 0 {
					continue
				}
				opt := &gitlab.EditGroupMemberOptions{
					AccessLevel: &accessLevel,
				}
				_, _, err := client.GroupMembers.EditGroupMember(g.ID, m.ID, opt, nil)
				if err != nil {
					slog.Error("更新群组成员权限失败", "user_id", m.ID, "group", g.FullPath, "error", err)
				} else {
					slog.Info("更新群组成员权限成功", "user_id", m.ID, "group", g.FullPath, "access_level", accessLevel)
				}
			}
		}

		slog.Info("所有群组成员权限更新完成")
		return nil
	},
}

func init() {
	groupUpdateAllCmd.Flags().IntVar(&accessLevelFlag, "access-level", 30, "权限等级：10=Guest, 20=Reporter, 30=Developer, 40=Maintainer, 50=Owner")
	_ = groupUpdateAllCmd.MarkFlagRequired("access-level")

	groupCmd.AddCommand(groupUpdateAllCmd)
}

func init() {
	rootCmd.AddCommand(groupCmd)
}
