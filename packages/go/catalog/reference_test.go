package catalog

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestControllerParity(t *testing.T) {
	if os.Getenv("KUBAI_REFERENCE") == "" {
		t.Skip("requires npm ci")
	}
	raw, err := exec.Command("node", "reference.mjs").Output()
	if err != nil {
		t.Fatal(err)
	}
	var frames []struct {
		Style  Style
		Name   string
		T      int
		Values []string
	}
	if err = json.Unmarshal(raw, &frames); err != nil || len(frames) == 0 {
		t.Fatal(err)
	}
	var icon *Icon
	var key string
	for _, f := range frames {
		if id := string(f.Style) + "/" + f.Name; id != key {
			key = id
			icon, err = New(f.Style, f.Name, Options{})
			if err != nil {
				t.Fatal(err)
			}
		}
		frame, err := icon.FrameAt(time.Duration(f.T) * time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		d := xml.NewDecoder(strings.NewReader(frame))
		for {
			token, err := d.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if el, ok := token.(xml.StartElement); ok {
				for _, k := range []string{"transform", "opacity", "stroke-dasharray", "stroke-opacity"} {
					for _, a := range el.Attr {
						if a.Name.Local == k {
							got = append(got, k+"="+a.Value)
						}
					}
				}
			}
		}
		if !slices.Equal(got, f.Values) {
			t.Fatalf("%s at %dms: got %v, want %v", key, f.T, got, f.Values)
		}
	}
}
