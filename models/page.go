package models

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// PageData is the normalized struct passed to HTML templates.
type PageData struct {
	Lang           string // "en" | "pt"
	OtherLangURL   string // "/" | "/pt"
	OtherLangLabel string // "Português" | "English"
	T              Text   // interface strings in Lang

	ProfileImage     string
	FullName         string
	Phone            string
	Email            string
	About            string
	Location         string
	LinkedIn         string
	GitHub           string
	Portfolio        string
	Education        []Education
	Experiences      []Experience
	SkillCategories  []string
	SkillGroups      map[string][]Skill
	FeaturedProjects []Project
	OtherProjects    []Project  // the inventory
	EmptySlots       []struct{} // fill the last row of the inventory
	Certificates     []Certificate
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
	Partner     string // company it was made for, if any
	Name        string
	Description string
	URL         string
	Tags        []string
	Period      string
	StartDate   string // ISO — used for sorting only
	Academic    bool
	Featured    bool
	Site        string // running app, when URL is the source code
	Icon        string // SVG path on an 8x8 grid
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
			Period:      formatPeriod(e.StartDate, e.EndDate, "en"),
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
			Period:       formatPeriod(e.StartDate, endDate, "en"),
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
			Period:      formatPeriod(p.StartDate, p.EndDate, "en"),
			StartDate:   p.StartDate,
			Academic:    p.Academic,
			Featured:    p.Featured,
			Site:        p.Site,
			Icon:        spritePath(p.Sprite, p.Name),
			Partner:     p.Partner,
		})
	}

	featured, others := splitProjects(projs)

	var certs []Certificate
	for _, cert := range en.Certificates {
		certs = append(certs, Certificate{
			Name:         cert.Name,
			Organization: cert.Organization,
			IssueDate:    formatMonth(cert.IssueDate, "en"),
			URL:          cert.URL,
		})
	}

	return PageData{
		Lang: "en", OtherLangURL: "/pt", OtherLangLabel: "Português",
		T:                texts["en"],
		ProfileImage:     resolveProfileImage(localProfileImage, c.Icon),
		FullName:         c.Contact.FullName,
		Phone:            c.Contact.Phone,
		Email:            c.Contact.Email,
		About:            en.Profile.About,
		Location:         en.Profile.Location,
		LinkedIn:         en.Links.LinkedIn,
		GitHub:           en.Links.GitHub,
		Portfolio:        en.Links.Portfolio,
		Education:        edu,
		Experiences:      exps,
		SkillCategories:  cats,
		SkillGroups:      groups,
		FeaturedProjects: featured,
		OtherProjects:    others,
		EmptySlots:       emptySlots(len(others)),
		Certificates:     certs,
	}
}

func buildPT(c Career, localProfileImage string) PageData {
	pt := c.PTBR

	var edu []Education
	for _, e := range pt.Formacao {
		edu = append(edu, Education{
			Institution: e.Instituicao,
			Course:      e.Curso,
			Period:      formatPeriod(e.DataInicio, e.DataFim, "pt"),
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
			Period:       formatPeriod(e.DataInicio, endDate, "pt"),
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
			Period:      formatPeriod(p.DataInicio, p.DataFim, "pt"),
			StartDate:   p.DataInicio,
			Academic:    p.Academico,
			Featured:    p.Destaque,
			Site:        p.Site,
			Icon:        spritePath(p.Sprite, p.Nome),
			Partner:     p.Parceiro,
		})
	}

	featured, others := splitProjects(projs)

	var certs []Certificate
	for _, cert := range pt.Certificados {
		certs = append(certs, Certificate{
			Name:         cert.Nome,
			Organization: cert.Organizacao,
			IssueDate:    formatMonth(cert.DataEmissao, "pt"),
			URL:          cert.URL,
		})
	}

	return PageData{
		Lang: "pt", OtherLangURL: "/", OtherLangLabel: "English",
		T:                texts["pt"],
		ProfileImage:     resolveProfileImage(localProfileImage, c.Icon),
		FullName:         c.Contact.FullName,
		Phone:            c.Contact.Phone,
		Email:            c.Contact.Email,
		About:            pt.Perfil.Sobre,
		Location:         pt.Perfil.Local,
		LinkedIn:         pt.Links.LinkedIn,
		GitHub:           pt.Links.GitHub,
		Portfolio:        pt.Links.Portfolio,
		Education:        edu,
		Experiences:      exps,
		SkillCategories:  cats,
		SkillGroups:      groups,
		FeaturedProjects: featured,
		OtherProjects:    others,
		EmptySlots:       emptySlots(len(others)),
		Certificates:     certs,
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

// inventoryColumns matches the .slots grid in style.css.
const inventoryColumns = 4

func emptySlots(filled int) []struct{} {
	return make([]struct{}, (inventoryColumns-filled%inventoryColumns)%inventoryColumns)
}

// splitProjects separates featured projects from the inventory, keeping the
// date order. Among the featured, the ones with public code come first.
func splitProjects(all []Project) (featured, others []Project) {
	for _, p := range all {
		if p.Featured {
			featured = append(featured, p)
		} else {
			others = append(others, p)
		}
	}
	sort.SliceStable(featured, func(i, j int) bool {
		return featured[i].HasCode() && !featured[j].HasCode()
	})
	return featured, others
}

// HasCode reports whether the project's URL is its source code.
func (p Project) HasCode() bool {
	return strings.HasPrefix(p.URL, "https://github.com/")
}

// Year is the year the project started.
func (p Project) Year() string {
	year, _, _ := strings.Cut(p.StartDate, "-")
	return year
}

func formatPeriod(start, end, lang string) string {
	s := formatMonth(start, lang)
	if end == "" {
		return texts[lang].Since + " " + s
	}
	return s + " – " + formatMonth(end, lang)
}

var monthsPT = [...]string{"jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"}

func formatMonth(dateStr, lang string) string {
	if dateStr == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	month := t.Month().String()[:3]
	if lang == "pt" {
		month = monthsPT[t.Month()-1]
	}
	return fmt.Sprintf("%s %d", month, t.Year())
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
