package decoy

import "testing"

func TestMiLiPoolIntegrity(t *testing.T) {
	total, cf, ir, gl := MiLiPoolCounts()
	if total <= 250 {
		t.Fatalf("expected > 250 unique decoy domains, got %d", total)
	}
	if cf < 100 || ir < 80 || gl < 60 {
		t.Fatalf("unexpected pool sizes: cf=%d ir=%d global=%d", cf, ir, gl)
	}
	seen := make(map[string]bool, total)
	for _, d := range miliAllDecoys {
		if !validName(d) {
			t.Errorf("invalid decoy domain in pool: %q", d)
		}
		if seen[d] {
			t.Errorf("duplicate decoy domain in pool: %q", d)
		}
		seen[d] = true
	}
}

func TestMiLiPoolParsing(t *testing.T) {
	cases := []struct {
		spec   string
		method string
		drop   string
		dns    bool
	}{
		{"smart", "hello", "auto", false},
		{"auto.smart", "hello", "auto", false},
		{"auto.cf", "hello", "auto", false},
		{"auto.ir", "hello", "auto", false},
		{"auto.global", "hello", "auto", false},
		{"dns.cf", "hello", "auto", true},
		{"dns.smart", "hello", "auto", true},
		{"swap.smart", "swap", "auto", false},
		{"swap.auto.smart", "swap", "auto", false},
		{"get.smart", "get", "auto", false},
		{"post.cf", "post", "auto", false},
		{"ipopt.smart", "hello", "ipopt", false},
		{"md5.smart", "hello", "md5", false},
		{"embed.auto.smart", "embed", "auto", false},
		{"embed.smart", "embed", "auto", false},
		{"strict.auto.cf", "hello", "auto", false},
	}
	for _, tc := range cases {
		opt, ok := Parse(tc.spec)
		if !ok || opt == nil {
			t.Fatalf("Parse(%q) failed", tc.spec)
		}
		if opt.Method() != tc.method {
			t.Errorf("Parse(%q): method=%q want %q", tc.spec, opt.Method(), tc.method)
		}
		if opt.Drop() != tc.drop {
			t.Errorf("Parse(%q): drop=%q want %q", tc.spec, opt.Drop(), tc.drop)
		}
		if opt.DNS() != tc.dns {
			t.Errorf("Parse(%q): dns=%v want %v", tc.spec, opt.DNS(), tc.dns)
		}
		if !validName(opt.EmbedName()) || opt.EmbedName() == "smart" || opt.EmbedName() == "cf" {
			t.Errorf("Parse(%q): decoy not resolved to real domain: %q", tc.spec, opt.EmbedName())
		}
	}
}
