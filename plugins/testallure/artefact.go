package testallure

import "github.com/Nikita-Filonov/axiom"

const (
	contentTypeBytes = "application/octet-stream"
	contentTypeJSON  = "application/json"
	contentTypeText  = "text/plain"
)

func (a *attempt) handleArtefact(artefact axiom.Artefact) {
	var contentType string
	switch artefact.Type {
	case axiom.ArtefactTypeBytes:
		contentType = contentTypeBytes
	case axiom.ArtefactTypeJSON:
		contentType = contentTypeJSON
	case axiom.ArtefactTypeText:
		contentType = contentTypeText
	default:
		return
	}

	ctx := a.current.Load()
	if ctx == nil {
		a.cfg.Log(axiom.Log{
			Level: axiom.LogLevelWarning,
			Text:  "failed to add allure attachment: no active allure test context",
		})
		return
	}

	ctx.Attachment(artefact.Name, artefact.Data, contentType)
}
