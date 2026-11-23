package ui

type PageData struct {
	Title  string
	Header *Header
	Footer *Footer
	Data   any
}

type PageError struct {
	Title      string
	Header     *Header
	Footer     *Footer
	StatusCode int
	Error      string
}

// the header needs to be a good structured thing
// the idea is the header has a Nav

type NavigationItem struct {
	Title    string
	Children []NavigationItem
	Link     string
}

type Header struct {
	Nav []NavigationItem
}

type Footer struct {
}

var defaultHeader Header = Header{
	Nav: []NavigationItem{
		{Title: "Riders",
			Link: "/riders",
			Children: []NavigationItem{
				{
					Title: "Bikes",
					Link:  "/bikes",
					Children: []NavigationItem{
						{
							Title: "Enduro",
							Link:  "/bikes/enduro",
						},
						{Title: "downhill",
							Link: "/bikes/downhill",
						},
						{Title: "dirtjum",
							Link: "/bikes/dirtjump",
						},
						{Title: "Slopestyle",
							Link: "/bikes/slopestyle",
						},
					},
				},
				{
					Title: "Teams",
					Link:  "/teams",
				},
			},
		},
		{Title: "Teams",
			Link: "/teams",
		},
		{Title: "Competitions",
			Link: "/competitions",
		},
		{Title: "Bikes",
			Link: "/bikes",
		},
	},
}
