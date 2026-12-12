package render

import "encoding/json"

type SiteDraft struct {
	SchemaVersion int         `json:"schema_version"`
	Pages         []DraftPage `json:"pages"`
}

type DraftPage struct {
	ID     string       `json:"id"`
	Name   string       `json:"name"`
	Path   string       `json:"path"`
	Prompt string       `json:"prompt"`
	Blocks []DraftBlock `json:"blocks"`
}

type DraftBlock struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Title      string         `json:"title"`
	Visible    bool           `json:"visible"`
	Prompt     string         `json:"prompt"`
	ThemeColor string         `json:"theme_color"`
	Content    map[string]any `json:"content"`
}

type SiteMeta struct {
	Name              string `json:"name"`
	Slug              string `json:"slug"`
	SiteType          string `json:"site_type"`
	LogoText          string `json:"logo_text"`
	LogoImageKey      string `json:"logo_image_key"`
	FaviconKey        string `json:"favicon_key"`
	SeoTitle          string `json:"seo_title"`
	SeoDescription    string `json:"seo_description"`
	ContactButtonText string `json:"contact_button_text"`
	PrimaryColor      string `json:"primary_color"`
	VisualStyle       string `json:"visual_style"`
}

func ParseDraft(data string) (*SiteDraft, error) {
	draft := &SiteDraft{}
	if err := json.Unmarshal([]byte(data), draft); err != nil {
		return nil, err
	}
	return draft, nil
}
