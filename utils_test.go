package main

import "testing"

func TestFormatSize(t *testing.T) {
	cases := []struct {
		input int64
		want string
	}{
		{500, "500 Б"},
		{12323, "12.0 КБ"},
		{2*1024*1024, "2.0 МБ"},
		{3*1024*1024*1024, "3.0 ГБ"},
	}

	for _, c := range cases {
		got := formatSize(c.input)
		if got != c.want {
			t.Errorf("formatSize(%d) = %q, а ждали %q", c.input, got, c.want)
		}
	}
}