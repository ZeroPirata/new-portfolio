package models

import (
	"fmt"
	"os"
	"sort"
	"time"
)

// PageData is the normalized struct passed to HTML templates.
type PageData struct {
	Lang           string // "en" | "pt"
	OtherLangURL   string // "/" | "/pt"
	OtherLangLabel string // "PT" | "EN"

	ProfileImage    string
	FullName        string
	Phone           string
	Email           string
	About           string
	LinkedIn        string
	GitHub          string
	Education       []Education
	Experiences     []Experience
	SkillCategories []string
	SkillGroups     map[string][]Skill
	Projects        []Project
	Certificates    []Certificate
}

type Education struct {
	Institution string
	Course      string
	Period      string
	Description string
}

type Experience struct {
	Company      string
	Role         string
	Description  string
	IsCurrentJob bool
	Period       string
	TechStack    []string
	Achievements []string
}

type Skill struct {
	Name    string
	Level   string
	Percent int // 40 / 60 / 80 / 100
}

type Project struct {
	Name        string
	Description string
	URL         string
	Tags        []string
	Period      string
	StartDate   string // ISO — used for sorting only
	Academic    bool
}

type Certificate struct {
	Name         string
	Organization string
	IssueDate    string
	URL          string
}

// ─── Builder ─────────────────────────────────────────────────────────────────

// BuildPageData builds the template data for the given lang ("en" or "pt").
func BuildPageData(c Career, lang, localProfileImage string) PageData {
	if lang == "pt" {
		return buildPT(c, localProfileImage)
	}
	return buildEN(c, localProfileImage)
}

func buildEN(c Career, localProfileImage string) PageData {
	en := c.EN

	var edu []Education
	for _, e := range en.Education {
		edu = append(edu, Education{
			Institution: e.Institution,
			Course:      e.Course,
			Period:      formatPeriod(e.StartDate, e.EndDate, "Present"),
			Description: e.Description,
		})
	}

	rawExps := make([]ExperienceEN, len(en.Experiences))
	copy(rawExps, en.Experiences)
	sort.Slice(rawExps, func(i, j int) bool {
		return rawExps[i].StartDate > rawExps[j].StartDate
	})

	var exps []Experience
	for _, e := range rawExps {
		endDate := ""
		if e.EndDate != nil {
			endDate = *e.EndDate
		}
		exps = append(exps, Experience{
			Company:      e.Company,
			Role:         e.Role,
			Description:  e.Description,
			IsCurrentJob: e.IsCurrentJob,
			Period:       formatPeriod(e.StartDate, endDate, "Present"),
			TechStack:    e.TechStack,
			Achievements: e.Achievements,
		})
	}

	var entries []skillEntry
	for _, s := range en.Skills {
		entries = append(entries, skillEntry{
			Category: s.Category,
			Skill:    Skill{Name: s.Name, Level: s.Level, Percent: levelPercent(s.Level)},
		})
	}
	groups, cats := groupSkills(entries)

	// copy + sort projects newest → oldest by start date
	rawProjs := make([]ProjectEN, len(en.Projects))
	copy(rawProjs, en.Projects)
	sort.Slice(rawProjs, func(i, j int) bool {
		return rawProjs[i].StartDate > rawProjs[j].StartDate
	})

	var projs []Project
	for _, p := range rawProjs {
		projs = append(projs, Project{
			Name:        p.Name,
			Description: p.Description,
			URL:         p.URL,
			Tags:        p.Tags,
			Period:      formatPeriod(p.StartDate, p.EndDate, "Present"),
			StartDate:   p.StartDate,
			Academic:    p.Academic,
		})
	}

	var certs []Certificate
	for _, cert := range en.Certificates {
		certs = append(certs, Certificate{
			Name:         cert.Name,
			Organization: cert.Organization,
			IssueDate:    formatMonth(cert.IssueDate),
			URL:          cert.URL,
		})
	}

	return PageData{
		Lang: "en", OtherLangURL: "/pt", OtherLangLabel: "PT-BR",
		ProfileImage:    resolveProfileImage(localProfileImage, c.Icon),
		FullName:        c.Contact.FullName,
		Phone:           c.Contact.Phone,
		Email:           c.Contact.Email,
		About:           en.Profile.About,
		LinkedIn:        en.Links.LinkedIn,
		GitHub:          en.Links.GitHub,
		Education:       edu,
		Experiences:     exps,
		SkillCategories: cats,
		SkillGroups:     groups,
		Projects:        projs,
		Certificates:    certs,
	}
}

func buildPT(c Career, localProfileImage string) PageData {
	pt := c.PTBR

	var edu []Education
	for _, e := range pt.Formacao {
		edu = append(edu, Education{
			Institution: e.Instituicao,
			Course:      e.Curso,
			Period:      formatPeriod(e.DataInicio, e.DataFim, "Presente"),
			Description: e.Descricao,
		})
	}

	rawExps := make([]ExperiencePTBR, len(pt.Experiencias))
	copy(rawExps, pt.Experiencias)
	sort.Slice(rawExps, func(i, j int) bool {
		return rawExps[i].DataInicio > rawExps[j].DataInicio
	})

	var exps []Experience
	for _, e := range rawExps {
		endDate := ""
		if e.DataFim != nil {
			endDate = *e.DataFim
		}
		exps = append(exps, Experience{
			Company:      e.Empresa,
			Role:         e.Cargo,
			Description:  e.Descricao,
			IsCurrentJob: e.EmpregoAtual,
			Period:       formatPeriod(e.DataInicio, endDate, "Presente"),
			TechStack:    e.Stack,
			Achievements: e.Conquistas,
		})
	}

	var entries []skillEntry
	for _, s := range pt.Habilidades {
		entries = append(entries, skillEntry{
			Category: s.Categoria,
			Skill:    Skill{Name: s.Nome, Level: s.Nivel, Percent: levelPercent(s.Nivel)},
		})
	}
	groups, cats := groupSkills(entries)

	rawProjs := make([]ProjectPTBR, len(pt.Projetos))
	copy(rawProjs, pt.Projetos)
	sort.Slice(rawProjs, func(i, j int) bool {
		return rawProjs[i].DataInicio > rawProjs[j].DataInicio
	})

	var projs []Project
	for _, p := range rawProjs {
		projs = append(projs, Project{
			Name:        p.Nome,
			Description: p.Descricao,
			URL:         p.URL,
			Tags:        p.Tags,
			Period:      formatPeriod(p.DataInicio, p.DataFim, "Presente"),
			StartDate:   p.DataInicio,
			Academic:    p.Academico,
		})
	}

	var certs []Certificate
	for _, cert := range pt.Certificados {
		certs = append(certs, Certificate{
			Name:         cert.Nome,
			Organization: cert.Organizacao,
			IssueDate:    formatMonth(cert.DataEmissao),
			URL:          cert.URL,
		})
	}

	return PageData{
		Lang: "pt", OtherLangURL: "/", OtherLangLabel: "EN",
		ProfileImage:    resolveProfileImage(localProfileImage, c.Icon),
		FullName:        c.Contact.FullName,
		Phone:           c.Contact.Phone,
		Email:           c.Contact.Email,
		About:           pt.Perfil.Sobre,
		LinkedIn:        pt.Links.LinkedIn,
		GitHub:          pt.Links.GitHub,
		Education:       edu,
		Experiences:     exps,
		SkillCategories: cats,
		SkillGroups:     groups,
		Projects:        projs,
		Certificates:    certs,
	}
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

type skillEntry struct {
	Category string
	Skill    Skill
}

func groupSkills(entries []skillEntry) (map[string][]Skill, []string) {
	groups := make(map[string][]Skill)
	seen := make(map[string]bool)
	var order []string

	for _, e := range entries {
		if !seen[e.Category] {
			order = append(order, e.Category)
			seen[e.Category] = true
		}
		groups[e.Category] = append(groups[e.Category], e.Skill)
	}

	// Sort each category by level descending so the top 3 shown are the strongest
	for cat := range groups {
		sort.Slice(groups[cat], func(i, j int) bool {
			return groups[cat][i].Percent > groups[cat][j].Percent
		})
	}

	return groups, order
}

func levelPercent(level string) int {
	switch level {
	case "expert":
		return 100
	case "advanced":
		return 80
	case "intermediate":
		return 60
	default:
		return 40
	}
}

func formatPeriod(start, end, currentLabel string) string {
	s := formatMonth(start)
	if end == "" {
		if currentLabel != "" {
			return s + " — " + currentLabel
		}
		return s
	}
	return s + " — " + formatMonth(end)
}

func formatMonth(dateStr string) string {
	if dateStr == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	return fmt.Sprintf("%s %d", t.Month().String()[:3], t.Year())
}

// resolveProfileImage returns the local static path when the file exists, otherwise
// falls back to the CDN URL from career.json.
// To use your own photo: place it at static/images/profile.jpg
func resolveProfileImage(localPath, fallbackURL string) string {
	if localPath != "" {
		if _, err := os.Stat("." + localPath); err == nil {
			return localPath
		}
	}
	return fallbackURL
}
