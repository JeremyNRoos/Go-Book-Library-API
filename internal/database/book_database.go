package database

type Book struct {
	BookIdentifier string `json:"bookId"`
	Title          string `json:"title"`
	Author         string `json:"author"`
}

var Database = []Book{
	Book{
		BookIdentifier: "83388c8d-5bab-4dd3-bfd5-1511f5c300a3",
		Title:          "League of Legends",
		Author:         "Me",
	},
	Book{
		BookIdentifier: "f34178ac-bfb8-4999-9358-9c19f98a6f0e",
		Title:          "Roblox",
		Author:         "TheMe",
	},
}