package service

import (
	"crypto/rand"
	"errors"
)

const base62Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

type CodeGenerator struct{}

func NewCodeGenerator() *CodeGenerator {
	return &CodeGenerator{}
}

func (g *CodeGenerator) Generate(count int, length int) ([]string, error) {
	if count < 0 {
		return nil, errors.New("count cannot be negative")
	}
	if length <= 0 {
		return nil, errors.New("length must be positive")
	}
	if count == 0 {
		return []string{}, nil
	}

	codes := make([]string, 0, count)
	// Rejection sampling to avoid modulo bias (62*4 == 248).
	maxUsable := byte((256 / len(base62Alphabet)) * len(base62Alphabet))

	buf := make([]byte, length)
	for len(codes) < count {
		n, err := rand.Read(buf)
		if err != nil {
			return nil, err
		}
		if n != length {
			return nil, errors.New("failed to read random bytes")
		}

		out := make([]byte, length)
		for i := 0; i < length; i++ {
			b := buf[i]
			if b >= maxUsable {
				// redraw this position only
				rb := make([]byte, 1)
				for {
					if _, err := rand.Read(rb); err != nil {
						return nil, err
					}
					if rb[0] < maxUsable {
						b = rb[0]
						break
					}
				}
			}
			out[i] = base62Alphabet[int(b)%len(base62Alphabet)]
		}
		codes = append(codes, string(out))
	}

	return codes, nil
}
