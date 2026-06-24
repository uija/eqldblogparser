package event

type Context struct {
	CurrentZone string
}

func (c *Context) Clone() Context {
	return *c
}
