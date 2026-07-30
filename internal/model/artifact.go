package model

type Artifact struct {
	Id            string         `json:"id"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Difficulty    int            `json:"difficulty"`
	EstimatedTime int            `json:"estimated_time"`
	Contributions []Contribution `json:"contributions"`
}

type Contribution struct {
	Target string `json:"target"`
	Id     string `json:"id"`
	Weight int    `json:"weight"`
}
