package model

type PageMeta struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
	Pages int `json:"pages"`
}

type PaginatedResponse struct {
	Data []User   `json:"data"`
	Meta PageMeta `json:"meta"`
}
