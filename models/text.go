package models

// Text holds the interface strings of the page in one language.
// Career content lives in career.json.
type Text struct {
	HTMLLang     string
	Role         string
	Experience   string
	Projects     string
	Academic     string
	AcademicNote string
	Skills       string
	Education    string
	Certificates string
	Contact      string
	Code         string
	Site         string
	Since        string

	PacketIntro   string
	PacketData    string
	PacketOK      string
	PacketBad     string // {sent} and {got} are replaced in app.js
	PacketRestore string
	PacketByte    string
}

var texts = map[string]Text{
	"en": {
		HTMLLang:     "en",
		Role:         "Backend developer",
		Experience:   "Experience",
		Projects:     "Projects",
		Academic:     "College projects",
		AcademicNote: "Built in teams at FATEC, for partner companies.",
		Skills:       "What I work with",
		Education:    "Education",
		Certificates: "Certificates",
		Contact:      "Get in touch",
		Code:         "See the code",
		Site:         "Open the site",
		Since:        "Since",

		PacketIntro:   "At TECSUS I received packets like this one from devices in the field. Press a byte to corrupt it on the way.",
		PacketData:    "Sample packet",
		PacketOK:      "CRC-16 matches. Packet accepted.",
		PacketBad:     "The packet says {sent}, the math says {got}. Packet dropped.",
		PacketRestore: "Restore packet",
		PacketByte:    "Byte",
	},
	"pt": {
		HTMLLang:     "pt-BR",
		Role:         "Desenvolvedor backend",
		Experience:   "Experiência",
		Projects:     "Projetos",
		Academic:     "Projetos da faculdade",
		AcademicNote: "Feitos em equipe na FATEC, para empresas parceiras.",
		Skills:       "Com o que trabalho",
		Education:    "Formação",
		Certificates: "Certificados",
		Contact:      "Fale comigo",
		Code:         "Ver o código",
		Site:         "Abrir o site",
		Since:        "Desde",

		PacketIntro:   "Na TECSUS, eu recebia pacotes como este de dispositivos em campo. Aperte um byte para corrompê-lo no caminho.",
		PacketData:    "Pacote de exemplo",
		PacketOK:      "O CRC-16 confere. Pacote aceito.",
		PacketBad:     "O pacote diz {sent}, a conta dá {got}. Pacote descartado.",
		PacketRestore: "Restaurar pacote",
		PacketByte:    "Byte",
	},
}
