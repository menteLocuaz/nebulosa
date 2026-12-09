package model

type Book struct {
	id     int    `json: "id"`
	title  string `json:"title" `
	author string `json:"author"`
}
