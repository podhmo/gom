package syntax

import "testing"

func TestGoStringLiteral(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{`"\$NAME"`, `"$NAME"`},
		{`"\0"`, `"\x00"`},
		{`"\u{1F600}"`, `"😀"`},
		{`"a\nb"`, `"a\nb"`},
		{`cost: \${1} / literal \$`, `"cost: ${1} / literal $"`},
	}
	for _, tt := range tests {
		got, err := GoStringLiteral(tt.in)
		if err != nil {
			t.Fatalf("GoStringLiteral(%q): %v", tt.in, err)
		}
		if got != tt.want {
			t.Errorf("GoStringLiteral(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestGoCharLiteral(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{`'\n'`, `'\n'`},
		{`'\0'`, `'\x00'`},
		{`'\u{1F600}'`, `'😀'`},
	}
	for _, tt := range tests {
		got, err := GoCharLiteral(tt.in)
		if err != nil {
			t.Fatalf("GoCharLiteral(%q): %v", tt.in, err)
		}
		if got != tt.want {
			t.Errorf("GoCharLiteral(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
