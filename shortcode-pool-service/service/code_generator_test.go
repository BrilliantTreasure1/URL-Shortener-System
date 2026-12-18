package service

import "testing"

func TestCodeGeneratorGenerate(t *testing.T) {
	g := NewCodeGenerator()

	t.Run("generates requested count with fixed length and allowed chars", func(t *testing.T) {
		codes, err := g.Generate(1000, 6)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(codes) != 1000 {
			t.Fatalf("expected 1000 codes, got %d", len(codes))
		}

		allowed := make(map[byte]bool, len(base62Alphabet))
		for i := 0; i < len(base62Alphabet); i++ {
			allowed[base62Alphabet[i]] = true
		}

		seen := make(map[string]struct{}, len(codes))
		for _, code := range codes {
			if len(code) != 6 {
				t.Fatalf("expected length 6, got %d (%q)", len(code), code)
			}
			for i := 0; i < len(code); i++ {
				if !allowed[code[i]] {
					t.Fatalf("unexpected char %q in code %q", code[i], code)
				}
			}
			seen[code] = struct{}{}
		}

		// Not a strict uniqueness guarantee of the generator API, but collisions in
		// 1000 samples out of 62^6 should be extremely unlikely.
		if len(seen) != len(codes) {
			t.Fatalf("expected no duplicates in sample, got %d unique out of %d", len(seen), len(codes))
		}
	})

	t.Run("zero count returns empty", func(t *testing.T) {
		codes, err := g.Generate(0, 6)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(codes) != 0 {
			t.Fatalf("expected 0 codes, got %d", len(codes))
		}
	})

	t.Run("invalid length", func(t *testing.T) {
		_, err := g.Generate(1, 0)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if err.Error() != "length must be positive" {
			t.Fatalf("expected error %q, got %q", "length must be positive", err.Error())
		}
	})

	t.Run("negative count", func(t *testing.T) {
		_, err := g.Generate(-1, 6)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if err.Error() != "count cannot be negative" {
			t.Fatalf("expected error %q, got %q", "count cannot be negative", err.Error())
		}
	})
}
