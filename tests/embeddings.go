package tests

import (
	"cmp"
	"hash/fnv"
	"math"
	"slices"
	"strings"

	"go.laravel.com/httpclienttest"

	"app/models"
)

// EmbeddingURL and RerankURL are where tests send embedding and rerank
// requests; the fakes answer them.
const (
	EmbeddingURL = "http://embeddings.test"
	RerankURL    = "http://reranker.test"
)

// concepts stands in for a real model's sense of meaning: words in one group
// share a dimension, so "groceries" lands close to "Buy milk".
var concepts = [][]string{
	{"groceries", "grocery", "milk", "bread", "eggs", "cheese", "food", "supermarket", "shopping"},
	{"dentist", "doctor", "appointment", "health", "checkup"},
	{"car", "tires", "oil", "mechanic", "garage"},
}

// fakeEmbeddings answers POST /v1/embeddings like the embeddings container:
// one normalized vector per input, from the concept of each word, or for
// other words a dimension picked by hash, past the concepts'.
func fakeEmbeddings() httpclienttest.Answer {
	return httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		body, err := req.JSON[struct {
			Input []string `json:"input"`
		}]()
		if err != nil {
			return httpclienttest.Status(400)
		}

		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(body.Input))
		for i, text := range body.Input {
			data[i] = item{Index: i, Embedding: embed(text)}
		}

		return httpclienttest.JSON(map[string]any{"data": data})
	})
}

// fakeRerank answers POST /rerank like text-embeddings-inference: a score
// for each text, best first, here the cosine similarity of the fake
// embeddings of the query and the text.
func fakeRerank() httpclienttest.Answer {
	return httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		body, err := req.JSON[struct {
			Query string   `json:"query"`
			Texts []string `json:"texts"`
		}]()
		if err != nil {
			return httpclienttest.Status(400)
		}

		type hit struct {
			Index int     `json:"index"`
			Score float64 `json:"score"`
		}
		query := embed(body.Query)
		hits := make([]hit, len(body.Texts))
		for i, text := range body.Texts {
			var dot float64
			for d, x := range embed(text) {
				dot += float64(x * query[d])
			}
			hits[i] = hit{Index: i, Score: dot}
		}
		slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(b.Score, a.Score) })

		return httpclienttest.JSON(hits)
	})
}

func embed(text string) []float32 {
	v := make([]float32, models.EmbeddingDimensions)
	for _, word := range strings.Fields(strings.ToLower(text)) {
		v[dimension(strings.Trim(word, ".,!?"))]++
	}

	var norm float64
	for _, x := range v {
		norm += float64(x * x)
	}
	if norm > 0 {
		for i := range v {
			v[i] /= float32(math.Sqrt(norm))
		}
	}

	return v
}

func dimension(word string) int {
	for i, group := range concepts {
		for _, w := range group {
			if w == word {
				return i
			}
		}
	}
	h := fnv.New32a()
	h.Write([]byte(word))

	return len(concepts) + int(h.Sum32()%uint32(models.EmbeddingDimensions-len(concepts)))
}
