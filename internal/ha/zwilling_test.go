package ha

import "testing"

// One speaker of two integrations is one: by the number both know, and where
// Music Assistant gives its own (up…), by the model when only one is left.
func TestTwinsOfASpeakerMusicAssistantNumbersItself(t *testing.T) {
	dev := func(id, von, nr, modell string) device {
		return device{ID: id, Model: modell, Identifiers: [][]string{{von, nr}}}
	}
	mini := []device{dev("c1", "cast", "5ddbba04a6a6d08b", "Mini"), dev("m1", "music_assistant", "5ddbba04-a6a6-d08b", "Mini")}
	bar := []device{dev("c2", "cast", "8d5bf5520180c737", "Bar 9 "), dev("m2", "music_assistant", "up9138d4b0", "Bar 9")}
	for name, c := range map[string]struct {
		devices []device
		paar    [2]string
		want    bool
	}{
		"the number both know":         {mini, [2]string{"c1", "m1"}, true},
		"its own number, one model":    {append(mini[:2:2], bar...), [2]string{"c2", "m2"}, true},
		"the others stay as they are":  {append(mini[:2:2], bar...), [2]string{"c1", "m2"}, false},
		"two of that model at Cast":    {append(bar[:2:2], dev("c3", "cast", "aaaabbbbccccdddd", "Bar 9")), [2]string{"c2", "m2"}, false},
		"another model":                {[]device{bar[0], dev("m3", "music_assistant", "up11111111", "Voice")}, [2]string{"c2", "m3"}, false},
		"a number that is not its own": {[]device{bar[0], dev("m4", "music_assistant", "0011223344556677", "Bar 9")}, [2]string{"c2", "m4"}, false},
		"no model":                     {[]device{dev("c5", "cast", "8d5bf5520180c737", ""), dev("m5", "music_assistant", "up9138d4b0", "")}, [2]string{"c5", "m5"}, false},
	} {
		z := twins(c.devices)
		if got := z[c.paar[0]] != "" && z[c.paar[0]] == z[c.paar[1]]; got != c.want {
			t.Errorf("%s: %v, want %v (%v)", name, got, c.want, z)
		}
	}
}
