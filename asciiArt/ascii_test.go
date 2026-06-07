package asciiart

import (
	"os"
	"testing"
)

func TestAsciiFs(t *testing.T) {
	_ = os.Chdir("../")

	test := []struct {
		Name     string
		Input    string
		Expected string
	}{
		{
			Name:     "check new line",
			Input:    "\n",
			Expected: "\n",
		},
	}
	for _, tt := range test {
		t.Run(tt.Name, func(t *testing.T) {
			got := AsciiArtFs(tt.Input, tt.Name)
			if got != tt.Expected {
				t.Errorf("Test:\n %q failed\nExpected:\n%s Got:\n%s", tt.Input, tt.Expected, got)
			}

		})
	}

}
