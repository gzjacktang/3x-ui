package entity

import "testing"

func TestPathHasForbiddenChar(t *testing.T) {
	valid := []string{
		"",
		"/",
		"/sub/",
		"/json/",
		"/a/b/c/",
		"/My-Path_123/",
	}
	for _, p := range valid {
		if pathHasForbiddenChar(p) {
			t.Errorf("pathHasForbiddenChar(%q) = true, want false", p)
		}
	}

	invalid := []string{
		"/sub path/",
		"/back\\slash/",
		"/tab\there/",
		"/new\nline/",
		"/\x7f/",
	}
	for _, p := range invalid {
		if !pathHasForbiddenChar(p) {
			t.Errorf("pathHasForbiddenChar(%q) = false, want true", p)
		}
	}
}

func TestCheckValidNormalizesWebDomain(t *testing.T) {
	tests := []struct {
		name, in, want, wantErr string
	}{
		{"empty", "", "", ""},
		{"capitals, spaces and root dot", " Panel.Example.COM. ", "panel.example.com", ""},
		{"IPv6 address", "2001:DB8::1", "2001:db8::1", ""},
		{"scheme", "https://panel.example.com", "", "web domain must be a bare host name without scheme, port or path: https://panel.example.com"},
		{"port", "panel.example.com:8443", "", "web domain must be a bare host name without scheme, port or path: panel.example.com:8443"},
		{"path", "panel.example.com/x", "", "web domain must be a bare host name without scheme, port or path: panel.example.com/x"},
		{"inner space", "panel example.com", "", "web domain must be a bare host name without scheme, port or path: panel example.com"},
		{"bracketed IPv6", "[2001:db8::1]", "", "web domain must be a bare host name without scheme, port or path: [2001:db8::1]"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := &AllSetting{WebPort: 2053, WebDomain: tc.in}
			err := s.CheckValid()
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("CheckValid(%q) error = %v, want %q", tc.in, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("CheckValid(%q): unexpected error %v", tc.in, err)
			}
			if s.WebDomain != tc.want {
				t.Errorf("CheckValid(%q) saved %q, want %q", tc.in, s.WebDomain, tc.want)
			}
		})
	}
}
