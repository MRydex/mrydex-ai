package installer

// Datos del paquete para las herramientas de desarrollo (cmd/dev). El instalador no los usa.

// SkillsCLI es el CLI de skills externas, con su versión fijada.
const SkillsCLI = skillsCLI

// ExternalRepo es un repo de skills externas con su commit fijado.
type ExternalRepo struct {
	Repo, Ref string
	Skills    []string
}

// StackInfo es un stack: su clave, su skill y las skills externas que instala.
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

// Stacks devuelve los stacks en el orden del instalador.
func Stacks() []StackInfo {
	list := make([]StackInfo, len(stackKeys))
	for i, key := range stackKeys {
		list[i] = StackInfo{Key: key, Skill: stacks[key].skill, External: exported(mergeSkillLists(stacks[key].external))}
	}
	return list
}

// ExternalRepos devuelve los repos de skills externas de todos los stacks, sin repetir.
func ExternalRepos() []ExternalRepo { return exported(externalFor(stackKeys)) }

// Pinned devuelve el commit fijado de un repo de skills externas, o "".
func Pinned(repo string) string { return pinned[repo] }

// RoleNames devuelve los nombres de los subagentes que el instalador define.
func RoleNames() []string {
	var names []string
	for _, each := range rolesFor(stackKeys) {
		names = append(names, each.name)
	}
	return names
}
