package core

import "log/slog"

func ExecUpdateGroupUserRoleByGroupID() error {
	client, err := gitlab.NewClient(config.GitLabToken, gitlab.WithBaseURL(cfg.GitLabURL))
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
}

func ExecUpdateGroupUserRoleByAll() error {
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
}
