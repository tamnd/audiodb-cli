package audiodb

import (
	"testing"
)

// These tests exercise the URI driver's pure string functions, which need no network.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "audiodb" {
		t.Errorf("Scheme = %q, want audiodb", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "audiodb" {
		t.Errorf("Identity.Binary = %q, want audiodb", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		in  string
		typ string
		id  string
	}{
		{"Coldplay", "artist", "Coldplay"},
		{"The Beatles", "artist", "The Beatles"},
		{"Pink Floyd", "artist", "Pink Floyd"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ || id != tc.id {
			t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
				tc.in, typ, id, err, tc.typ, tc.id)
		}
	}
}

func TestLocate(t *testing.T) {
	cases := []struct {
		uriType string
		id      string
		want    string
	}{
		{"artist", "Coldplay", "https://" + Host + "/artist/Coldplay"},
		{"album", "2110183", "https://" + Host + "/album/2110183"},
		{"track", "32425523", "https://" + Host + "/track/32425523"},
	}
	for _, tc := range cases {
		got, err := Domain{}.Locate(tc.uriType, tc.id)
		if err != nil || got != tc.want {
			t.Errorf("Locate(%q, %q) = (%q, %v), want (%q, nil)", tc.uriType, tc.id, got, err, tc.want)
		}
	}
}
