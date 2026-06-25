package event

type Context struct {
	CurrentZone   string
	CharacterName string
	ServerName    string
	CurrentLevel  int
	LastCastSpell string
}

func (c *Context) Clone() Context {
	return *c
}
