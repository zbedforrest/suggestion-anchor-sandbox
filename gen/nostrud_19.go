package gen

// Nostrud19Page is one generated nostrud page.
type Nostrud19Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// NostrudLorem0 fills the nostrud lorem section.
func (p *Nostrud19Page) NostrudLorem0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "nostrud lorem "+p.Title)
		if k%3 == 0 {
			p.Tags["nostrud"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LoremDolor1 fills the lorem dolor section.
func (p *Nostrud19Page) LoremDolor1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "lorem dolor "+p.Title)
		if k%3 == 0 {
			p.Tags["lorem"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IpsumAmet2 fills the ipsum amet section.
func (p *Nostrud19Page) IpsumAmet2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "ipsum amet "+p.Title)
		if k%3 == 0 {
			p.Tags["ipsum"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DolorAdipiscing3 fills the dolor adipiscing section.
func (p *Nostrud19Page) DolorAdipiscing3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolor adipiscing "+p.Title)
		if k%3 == 0 {
			p.Tags["dolor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SitSed4 fills the sit sed section.
func (p *Nostrud19Page) SitSed4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sit sed "+p.Title)
		if k%3 == 0 {
			p.Tags["sit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AmetTempor5 fills the amet tempor section.
func (p *Nostrud19Page) AmetTempor5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "amet tempor "+p.Title)
		if k%3 == 0 {
			p.Tags["amet"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
