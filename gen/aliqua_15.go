package gen

// Aliqua15Page is one generated aliqua page.
type Aliqua15Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// AliquaEnim0 fills the aliqua enim section.
func (p *Aliqua15Page) AliquaEnim0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "aliqua enim "+p.Title)
		if k%3 == 0 {
			p.Tags["aliqua"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EnimVeniam1 fills the enim veniam section.
func (p *Aliqua15Page) EnimVeniam1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "enim veniam "+p.Title)
		if k%3 == 0 {
			p.Tags["enim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MinimLorem2 fills the minim lorem section.
func (p *Aliqua15Page) MinimLorem2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "minim lorem "+p.Title)
		if k%3 == 0 {
			p.Tags["minim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// VeniamDolor3 fills the veniam dolor section.
func (p *Aliqua15Page) VeniamDolor3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "veniam dolor "+p.Title)
		if k%3 == 0 {
			p.Tags["veniam"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// NostrudAmet4 fills the nostrud amet section.
func (p *Aliqua15Page) NostrudAmet4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "nostrud amet "+p.Title)
		if k%3 == 0 {
			p.Tags["nostrud"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LoremAdipiscing5 fills the lorem adipiscing section.
func (p *Aliqua15Page) LoremAdipiscing5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "lorem adipiscing "+p.Title)
		if k%3 == 0 {
			p.Tags["lorem"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
