package agentruntime

import (
	"fmt"
	"os"
	"strings"

	"osamu/internal/runner/executor"
)

// buildSystem é o nosso Context Builder. Só o nome e a descrição de cada skill
// entram aqui; o texto é carregado quando o agente pede (progressive disclosure).
func buildSystem(task executor.Task) string {
	var b strings.Builder
	b.WriteString(systemPrompt)
	if task.System != "" {
		fmt.Fprintf(&b, "\n\nSeu papel:\n%s", task.System)
	}
	if len(task.Skills) > 0 {
		b.WriteString("\n\nSiga estas skills em ordem. Antes de começar cada passo, abra a skill com read_skill.\n")
		for i, s := range task.Skills {
			fmt.Fprintf(&b, "%d. %s: %s\n", i+1, s.Name, s.Description)
		}
	}
	return b.String()
}

// skillTools cria as ferramentas que entregam o conteúdo das skills desta execução.
// Elas não dependem de permissão: não tocam em arquivos.
func skillTools(skills []executor.Skill) []tool {
	if len(skills) == 0 {
		return nil
	}
	find := func(name string) (executor.Skill, error) {
		for _, s := range skills {
			if s.Name == name {
				return s, nil
			}
		}
		return executor.Skill{}, fmt.Errorf("unknown skill %q", name)
	}

	out := []tool{newTool("", "read_skill", "Abre o passo a passo de uma skill.", []string{"name"},
		func(_ *os.Root, a toolArgs) (string, error) {
			s, err := find(a.Name)
			if err != nil || len(s.References) == 0 {
				return s.Body, err
			}
			names := make([]string, len(s.References))
			for i, r := range s.References {
				names[i] = r.Name
			}
			return fmt.Sprintf("%s\n\nReferences desta skill (abra com read_reference): %s",
				s.Body, strings.Join(names, ", ")), nil
		})}

	for _, s := range skills {
		if len(s.References) == 0 {
			continue
		}
		return append(out, newTool("", "read_reference", "Abre um material de apoio de uma skill.", []string{"skill", "name"},
			func(_ *os.Root, a toolArgs) (string, error) {
				s, err := find(a.Skill)
				if err != nil {
					return "", err
				}
				for _, r := range s.References {
					if r.Name == a.Name {
						return r.Content, nil
					}
				}
				return "", fmt.Errorf("skill %q has no reference %q", a.Skill, a.Name)
			}))
	}
	return out
}
