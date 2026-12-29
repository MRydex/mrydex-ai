package installer

// Package data for the development tools (cmd/dev). The installer does not use it.

// SkillsCLI is the external skills CLI, with its pinned version.
const SkillsCLI = skillsCLI

// ExternalRepo is an external skills repo with its pinned commit.
type ExternalRepo struct {
	Repo, Ref string
	Skills    []string
}

// StackInfo is a stack: its key, its skill and the external skills it installs.
type StackInfo struct {
	Key, Skill string
	External   []ExternalRepo
}

func exported(sources []pinnedSource) []ExternalRepo {
	repos := make([]ExternalRepo, len(sources))
	for i, source := range sources {
		repos[i] = ExternalRepo{Repo: source.repo, Ref: source.ref, Skills: source.skills}
	}
	return repos
}

// Stacks returns the stacks in the installer's order.
func Stacks() []StackInfo {
	list := make([]StackInfo, len(stackKeys))
	for i, key := range stackKeys {
		list[i] = StackInfo{Key: key, Skill: stacks[key].skill, External: exported(mergeSkillLists(stacks[key].external))}
	}
	return list
}

// ExternalRepos returns the external skills repos of all the stacks, without repeats.
func ExternalRepos() []ExternalRepo { return exported(externalFor(stackKeys)) }

// Pinned returns the pinned commit of an external skills repo, or "".
func Pinned(repo string) string { return pinned[repo] }

// RoleNames returns the names of the subagents the installer defines.
func RoleNames() []string {
	var names []string
	for _, each := range rolesFor(stackKeys) {
		names = append(names, each.name)
	}
	return names
}
