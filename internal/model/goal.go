package model

type Goal struct {
	Id     string   `json:"id"`
	Name   string   `json:"name"`
	Topics []string `json:"topics"`
}
