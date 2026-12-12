package tests

import (
	"context"
	"hash/fnv"
	"math"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

// concepts stands in for a real model's sense of meaning: words in one group
// share a dimension, so "groceries" lands close to "Buy milk".
var concepts = [][]string{
	{"groceries", "grocery", "milk", "bread", "eggs", "cheese", "food", "supermarket", "shopping"},
	{"dentist", "doctor", "appointment", "health", "checkup"},
	{"car", "tires", "oil", "mechanic", "garage"},
}

// fakeEmbedder embeds each word into its concept's dimension, or another word
// into a dimension picked by hash, past the concepts'.
type fakeEmbedder struct{}

func (fakeEmbedder) Embed(_ context.Context, texts []string) ([]db.Vector, error) {
	vectors := make([]db.Vector, len(texts))
	for i, text := range texts {
		v := make(db.Vector, models.EmbeddingDimensions)
		for _, word := range strings.Fields(strings.ToLower(text)) {
			v[dimension(strings.Trim(word, ".,!?"))]++
		}
		var norm float64
		for _, x := range v {
			norm += float64(x * x)
		}
		for j := range v {
			v[j] /= float32(math.Sqrt(norm))
		}
		vectors[i] = v
	}

	return vectors, nil
}

func dimension(word string) int {
	if i := slices.IndexFunc(concepts, func(group []string) bool { return slices.Contains(group, word) }); i >= 0 {
		return i
	}
	h := fnv.New32a()
	h.Write([]byte(word))

	return len(concepts) + int(h.Sum32()%uint32(models.EmbeddingDimensions-len(concepts)))
}
