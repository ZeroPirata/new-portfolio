package models

// Text holds the interface strings of the page in one language.
// Career content lives in career.json.
type Text struct {
	HTMLLang     string
	Role         string
	Experience   string
	Projects     string
	Others       string
	College      string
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
	PacketNext    string
	PacketByte    string
	PacketRoute   [5]string // from the device to the queue; the CRC check is the third stop
}

var texts = map[string]Text{
	"en": {
		HTMLLang:     "en",
		Role:         "Backend developer",
		Experience:   "Experience",
		Projects:     "Projects",
		Others:       "Project inventory",
		College:      "College project",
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
		PacketNext:    "Receive another",
		PacketByte:    "Byte",
		PacketRoute:   [5]string{"ESP32", "Backend, over UDP", "CRC-16 check", "Parser", "SQS queue"},
	},
	"pt": {
		HTMLLang:     "pt-BR",
		Role:         "Desenvolvedor backend",
		Experience:   "Experiência",
		Projects:     "Projetos",
		Others:       "Inventário de projetos",
		College:      "Projeto da faculdade",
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
		PacketNext:    "Receber outro",
		PacketByte:    "Byte",
		PacketRoute:   [5]string{"ESP32", "Backend, por UDP", "Confere o CRC-16", "Parser", "Fila SQS"},
	},
}
