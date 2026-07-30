package model

type Resource struct {
	Id     string   `json:"id"`
	Title  string   `json:"title"`
	Author string   `json:"author,omitempty"`
	Type   string   `json:"type"`
	Topics []string `json:"topics"`
}
