// Package view charge et rend les templates HTML côté serveur.
package view

import (
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"time"
)

// Renderer rend les templates HTML.
type Renderer struct {
	templates *template.Template
}

// New parse les templates se trouvant sous `templates/` dans le système de
// fichiers fourni.
func New(fsys fs.FS) (*Renderer, error) {
	tmpl, err := template.New("app").
		Funcs(template.FuncMap{"formatTime": formatTime}).
		ParseFS(fsys, "templates/*.html", "templates/ticket/*.html", "templates/auth/*.html", "templates/operator/*.html", "templates/account/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	return &Renderer{templates: tmpl}, nil
}

// Render exécute le template nommé et écrit le résultat dans w.
func (r *Renderer) Render(w io.Writer, name string, data any) error {
	if err := r.templates.ExecuteTemplate(w, name, data); err != nil {
		return fmt.Errorf("execute template %q: %w", name, err)
	}
	return nil
}

// formatTime formate une date pour l'affichage dans les vues.
func formatTime(t time.Time) string {
	return t.Format("02/01/2006 15:04")
}
