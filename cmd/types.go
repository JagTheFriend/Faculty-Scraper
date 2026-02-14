package cmd

type Faculty struct {
	Name        string   `json:"name"`
	Image       string   `json:"image"`
	Email       string   `json:"email"`
	Designation string   `json:"designation"`
	Bio         string   `json:"bio"`
	ProfileURL  string   `json:"profile_url"`
	SocialLinks []string `json:"social_links"`
}
