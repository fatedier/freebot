package config

type RoleOptions map[string][]string // role -> []string{user1, user2}

type LabelRoles map[string]map[string][]string // label -> role -> users

type Groups map[string][]string // group -> []string{user1, user2}

// Complete expands group names in the role options to the users in the group.
func (ro RoleOptions) Complete(groups Groups) {
	for role, users := range ro {
		expandedUsers := make([]string, 0, len(users))
		for _, user := range users {
			if groupUsers, ok := groups[user]; ok {
				expandedUsers = append(expandedUsers, groupUsers...)
			} else {
				expandedUsers = append(expandedUsers, user)
			}
		}
		ro[role] = expandedUsers
	}
}

// Complete expands group names in the label roles to the users in the group.
func (lr LabelRoles) Complete(groups Groups) {
	for label, roles := range lr {
		RoleOptions(roles).Complete(groups)
	}
}
