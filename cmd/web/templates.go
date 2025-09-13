package main

import (
	"github.com/Chin-eng/snippetbox/pkg/models"
)

type templateData struct {
	Snippet  *models.Snippets
	Snippets []*models.Snippets
}
