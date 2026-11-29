package gameui

// CreditEntry is one credited asset or third-party notice.
type CreditEntry struct{ Name, Author, License, URL string }

// Credits groups app version/build metadata and acknowledgements.
type Credits struct {
	Title, Version, Build string
	Entries               []CreditEntry
}

func (c Credits) Valid() bool { return c.Title != "" && c.Version != "" }
