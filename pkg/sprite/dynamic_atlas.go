package sprite

// DynamicAtlas is a deterministic metadata packer for runtime images. The
// caller uploads the returned page rectangles to its rendering surface.
type DynamicAtlas struct {
	pageSize int
	padding  int
	maxFrame int
	pages    []dynamicPage
	frames   map[string]DynamicFrame
}

type DynamicAtlasOptions struct{ PageSize, MaxFrame, Padding int }
type DynamicFrame struct{ Page, X, Y, W, H int }
type dynamicPage struct{ x, y, row int }

func NewDynamicAtlas(options DynamicAtlasOptions) *DynamicAtlas {
	if options.PageSize <= 0 {
		options.PageSize = 1024
	}
	if options.MaxFrame <= 0 {
		options.MaxFrame = options.PageSize
	}
	if options.Padding < 0 {
		options.Padding = 0
	}
	return &DynamicAtlas{pageSize: options.PageSize, maxFrame: options.MaxFrame, padding: options.Padding, frames: map[string]DynamicFrame{}}
}

func (a *DynamicAtlas) Add(name string, width, height int) (DynamicFrame, bool) {
	if a == nil || name == "" || width <= 0 || height <= 0 || width > a.maxFrame || height > a.maxFrame {
		return DynamicFrame{}, false
	}
	if old, ok := a.frames[name]; ok {
		return old, true
	}
	w, h := width+a.padding*2, height+a.padding*2
	for i := range a.pages {
		if f, ok := a.place(i, w, h, width, height, name); ok {
			return f, true
		}
	}
	a.pages = append(a.pages, dynamicPage{})
	f, ok := a.place(len(a.pages)-1, w, h, width, height, name)
	return f, ok
}

func (a *DynamicAtlas) place(page, w, h, width, height int, name string) (DynamicFrame, bool) {
	p := &a.pages[page]
	if p.x+w > a.pageSize {
		p.x, p.y, p.row = 0, p.y+p.row, 0
	}
	if p.y+h > a.pageSize {
		return DynamicFrame{}, false
	}
	f := DynamicFrame{Page: page, X: p.x + a.padding, Y: p.y + a.padding, W: width, H: height}
	p.x += w
	if h > p.row {
		p.row = h
	}
	a.frames[name] = f
	return f, true
}

func (a *DynamicAtlas) Remove(name string) bool {
	if a == nil {
		return false
	}
	_, ok := a.frames[name]
	delete(a.frames, name)
	return ok
}
func (a *DynamicAtlas) Frame(name string) (DynamicFrame, bool) {
	if a == nil {
		return DynamicFrame{}, false
	}
	f, ok := a.frames[name]
	return f, ok
}
func (a *DynamicAtlas) PageCount() int {
	if a == nil {
		return 0
	}
	return len(a.pages)
}
