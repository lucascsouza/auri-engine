package model

type Topic struct {
	Id                 string   `json:"id"`
	Name               string   `json:"name"`
	CategoryId         string   `json:"category_id"`
	Difficulty         int      `json:"difficulty"`
	EstimatedStudyTime int      `json:"estimated_study_time"`
	Prerequisites      []string `json:"prerequisites"`
	Related            []string `json:"related"`
}
