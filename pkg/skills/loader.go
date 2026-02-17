package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Skill struct {
	Name        string
	Description string
	Content     string
}

type Loader struct {
	workspacePath string
}

func NewLoader(workspacePath string) *Loader {
	return &Loader{workspacePath: workspacePath}
}

func (l *Loader) LoadAll() ([]Skill, error) {
	skillsPath := filepath.Join(l.workspacePath, "skills")
	entries, err := os.ReadDir(skillsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Skill{}, nil
		}
		return nil, err
	}

	var skills []Skill
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		skillPath := filepath.Join(skillsPath, entry.Name(), "SKILL.md")
		if _, err := os.Stat(skillPath); err == nil {
			skill, err := l.loadSkill(skillPath)
			if err != nil {
				fmt.Printf("Warning: failed to load skill %s: %v\n", entry.Name(), err)
				continue
			}
			skills = append(skills, skill)
		}
	}
	return skills, nil
}

func (l *Loader) LoadByName(name string) (Skill, error) {
	skillPath := filepath.Join(l.workspacePath, "skills", name, "SKILL.md")
	return l.loadSkill(skillPath)
}

func (l *Loader) loadSkill(skillPath string) (Skill, error) {
	content, err := os.ReadFile(skillPath)
	if err != nil {
		return Skill{}, err
	}

	lines := strings.Split(string(content), "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return Skill{}, fmt.Errorf("invalid SKILL.md format: missing frontmatter")
	}

	skill := Skill{}
	inFrontmatter := true
	contentStartIdx := 0

	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "---" {
			inFrontmatter = false
			contentStartIdx = i + 1
			break
		}
		if !inFrontmatter {
			break
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		switch key {
		case "name":
			skill.Name = value
		case "description":
			skill.Description = value
		}
	}

	if skill.Name == "" {
		return Skill{}, fmt.Errorf("missing name in frontmatter")
	}

	if contentStartIdx < len(lines) {
		skill.Content = strings.TrimSpace(strings.Join(lines[contentStartIdx:], "\n"))
	}

	return skill, nil
}
