package dto

type Create struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Track       string `json:"track"`
	GithubLink  string `json:"github_link"`
	FigmaLink   string `json:"figma_link"`
	OtherLink   string `json:"other_link"`
}

type Update struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	GithubLink string `json:"github_link"`
	FigmaLink string `json:"figma_link"`
	OtherLink string `json:"other_link"`
}
