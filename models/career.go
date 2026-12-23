package models

// Career is the root JSON structure from career.json
type Career struct {
	Icon    string       `json:"icon"`
	Contact Contact      `json:"contact"`
	PTBR    LanguagePTBR `json:"ptbr"`
	EN      LanguageEN   `json:"en"`
}

// Contact holds shared personal info across languages
type Contact struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

// Links holds social/professional profile URLs
type Links struct {
	LinkedIn  string `json:"linkedin"`
	GitHub    string `json:"github"`
	Portfolio string `json:"portfolio"`
}

// ─── PT-BR ───────────────────────────────────────────────────────────────────

type LanguagePTBR struct {
	Perfil       ProfilePTBR       `json:"perfil"`
	Links        Links             `json:"links"`
	Formacao     []EducationPTBR   `json:"formacao"`
	Experiencias []ExperiencePTBR  `json:"experiencias"`
	Habilidades  []SkillPTBR       `json:"habilidades"`
	Projetos     []ProjectPTBR     `json:"projetos"`
	Certificados []CertificatePTBR `json:"certificados"`
	FiltrosVaga  []string          `json:"filtros_vaga"`
}

type ProfilePTBR struct {
	Sobre string `json:"sobre"`
	Local string `json:"local"`
}

type EducationPTBR struct {
	Instituicao string `json:"instituicao"`
	Curso       string `json:"curso"`
	DataInicio  string `json:"data_inicio"`
	DataFim     string `json:"data_fim"`
	Descricao   string `json:"descricao"`
}

type ExperiencePTBR struct {
	Empresa      string   `json:"empresa"`
	Cargo        string   `json:"cargo"`
	Descricao    string   `json:"descricao"`
	EmpregoAtual bool     `json:"emprego_atual"`
	DataInicio   string   `json:"data_inicio"`
	DataFim      *string  `json:"data_fim"`
	Stack        []string `json:"stack"`
	Conquistas   []string `json:"conquistas"`
	Tags         []string `json:"tags"`
}

type SkillPTBR struct {
	Categoria string   `json:"categoria"`
	Nome      string   `json:"nome"`
	Nivel     string   `json:"nivel"`
	Tags      []string `json:"tags"`
}

type ProjectPTBR struct {
	Parceiro   string   `json:"parceiro"` // company the project was made for
	Nome       string   `json:"nome"`
	Descricao  string   `json:"descricao"`
	URL        string   `json:"url"`
	Tags       []string `json:"tags"`
	DataInicio string   `json:"data_inicio"`
	DataFim    string   `json:"data_fim"`
	Academico  bool     `json:"academico"`
	Site       string   `json:"site"`     // when url is the source code
	Sprite     string   `json:"sprite"`   // 8x8 icon, see spritePath
	Destaque   bool     `json:"destaque"` // shown large at the top of the section
}

type CertificatePTBR struct {
	Nome        string   `json:"nome"`
	Organizacao string   `json:"organizacao"`
	DataEmissao string   `json:"data_emissao"`
	URL         string   `json:"url"`
	Tags        []string `json:"tags"`
}

// ─── EN ──────────────────────────────────────────────────────────────────────

type LanguageEN struct {
	Profile      ProfileEN       `json:"profile"`
	Links        Links           `json:"links"`
	Education    []EducationEN   `json:"education"`
	Experiences  []ExperienceEN  `json:"experiences"`
	Skills       []SkillEN       `json:"skills"`
	Projects     []ProjectEN     `json:"projects"`
	Certificates []CertificateEN `json:"certificates"`
	JobFilters   []string        `json:"job_filters"`
}

type ProfileEN struct {
	About    string `json:"about"`
	Location string `json:"location"`
}

type EducationEN struct {
	Institution string `json:"institution"`
	Course      string `json:"course"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Description string `json:"description"`
}

type ExperienceEN struct {
	Company      string   `json:"company"`
	Role         string   `json:"role"`
	Description  string   `json:"description"`
	IsCurrentJob bool     `json:"is_current_job"`
	StartDate    string   `json:"start_date"`
	EndDate      *string  `json:"end_date"`
	TechStack    []string `json:"tech_stack"`
	Achievements []string `json:"achievements"`
	Tags         []string `json:"tags"`
}

type SkillEN struct {
	Category string   `json:"category"`
	Name     string   `json:"name"`
	Level    string   `json:"level"`
	Tags     []string `json:"tags"`
}

type ProjectEN struct {
	Partner     string   `json:"partner"` // company the project was made for
	Name        string   `json:"name"`
	Description string   `json:"description"`
	URL         string   `json:"url"`
	Tags        []string `json:"tags"`
	StartDate   string   `json:"start_date"`
	EndDate     string   `json:"end_date"`
	Academic    bool     `json:"academic"`
	Site        string   `json:"site"`     // when url is the source code
	Sprite      string   `json:"sprite"`   // 8x8 icon, see spritePath
	Featured    bool     `json:"featured"` // shown large at the top of the section
}

type CertificateEN struct {
	Name         string   `json:"name"`
	Organization string   `json:"organization"`
	IssueDate    string   `json:"issue_date"`
	URL          string   `json:"url"`
	Tags         []string `json:"tags"`
}
