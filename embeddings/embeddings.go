package embeddings

import (
	"context"
	"errors"
	"fmt"
	"github.com/sashabaranov/go-openai"
	"math"
)

var (
	apiKey = ``
)

type EmbeddingRequest struct {
	Input string `json:"input"`
	Model string `json:"model"`
}

type EmbeddingResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
}

// 8191 tokens = ~32,000 chars (~32 KB text)
const chunkSize = 20000

func GetEmbedding(text string) ([]float64, error) {
	client := openai.NewClient(apiKey)

	// Chunk the input text
	chunks := splitIntoChunks(text, chunkSize)
	embeddings := make([][]float32, 0, len(chunks))

	for _, chunk := range chunks {
		resp, err := client.CreateEmbeddings(context.Background(), openai.EmbeddingRequest{
			Model: openai.SmallEmbedding3,
			Input: []string{chunk},
		})
		if err != nil {
			return nil, fmt.Errorf("OpenAI embedding error: %w", err)
		}
		if len(resp.Data) == 0 {
			continue
		}
		embeddings = append(embeddings, resp.Data[0].Embedding)
	}

	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embeddings returned from chunks")
	}

	// Average the embeddings
	return averageEmbeddings(embeddings), nil
}

func splitIntoChunks(text string, size int) []string {
	var chunks []string
	for i := 0; i < len(text); i += size {
		end := i + size
		if end > len(text) {
			end = len(text)
		}
		chunks = append(chunks, text[i:end])
	}
	return chunks
}

func averageEmbeddings(chunks [][]float32) []float64 {
	if len(chunks) == 0 {
		return nil
	}
	dim := len(chunks[0])
	avg := make([]float64, dim)

	for _, emb := range chunks {
		for i, val := range emb {
			avg[i] += float64(val)
		}
	}
	for i := range avg {
		avg[i] /= float64(len(chunks))
	}
	return avg
}

func CosineSimilarity(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, errors.New("embedding length mismatch")
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0, errors.New("zero norm in embedding")
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}

func GetEmbeddingTruncated(text string) ([]float64, error) {
	const maxChars = 12000 // Aprox. 3000 tokens

	if len(text) > maxChars {
		text = text[:maxChars]
	}

	client := openai.NewClient(apiKey)

	resp, err := client.CreateEmbeddings(context.Background(), openai.EmbeddingRequest{
		Model: openai.SmallEmbedding3,
		Input: []string{text},
	})
	if err != nil {
		return nil, fmt.Errorf("OpenAI embedding error: %w", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	result := make([]float64, len(resp.Data[0].Embedding))
	for i, v := range resp.Data[0].Embedding {
		result[i] = float64(v)
	}
	return result, nil
}
