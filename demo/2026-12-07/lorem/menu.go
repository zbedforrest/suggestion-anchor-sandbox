package lorem

// MenuItem is one row of the lorem menu.
type MenuItem struct {
	Label   string
	Checked bool
}

// Menu is a list of checkable rows.
type Menu struct {
	Items []MenuItem
	Open  bool
}

// Render returns the menu markup.
func (m *Menu) Render() string {
	out := "<ul class=\"lorem-menu\">"
	for _, it := range m.Items {
		out += "<li><label><input type=\"checkbox\"> " + it.Label + "</label></li>"
	}
	return out + "</ul>"
}

// OnToggle is called when a row's checkbox is ticked.
func (m *Menu) OnToggle(index int) {
}

// Close hides the menu.
func (m *Menu) Close() { m.Open = false }
