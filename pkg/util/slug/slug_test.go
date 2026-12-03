package slug

import "testing"

func TestMake(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Cladflow Academy Angola", "cladflow-academy-angola"},
		{"  Múltiplos   espaços  ", "multiplos-espacos"},
		{"Acentuação ÀÉÍÓÚçñ", "acentuacao-aeioucn"},
		{"underscore_and-hyphen", "underscore-and-hyphen"},
		{"path/with.dots", "path-with-dots"},
		{"!!! symbols ###", "symbols"},
		{"", ""},
		{"   ", ""},
		{"123-abc", "123-abc"},
		{"---leading---trailing---", "leading-trailing"},
	}

	for _, c := range cases {
		got := Make(c.in)
		if got != c.want {
			t.Errorf("Make(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSuffix(t *testing.T) {
	cases := []struct {
		base string
		n    int
		want string
	}{
		{"name", 1, "name"},
		{"name", 0, "name"},
		{"name", 2, "name-2"},
		{"name", 10, "name-10"},
	}

	for _, c := range cases {
		got := Suffix(c.base, c.n)
		if got != c.want {
			t.Errorf("Suffix(%q, %d) = %q, want %q", c.base, c.n, got, c.want)
		}
	}
}
