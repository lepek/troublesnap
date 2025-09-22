package embeddings

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type StoredEmbedding struct {
	Name      string    `json:"name"`
	Embedding []float64 `json:"embedding"`
}

func LoadStoredEmbeddings(storeDir string) ([]StoredEmbedding, error) {
	var embeddings []StoredEmbedding

	err := filepath.Walk(storeDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".json" {
			return nil
		}
		var emb StoredEmbedding
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		if err := json.NewDecoder(f).Decode(&emb); err != nil {
			return err
		}
		embeddings = append(embeddings, emb)
		return nil
	})

	return embeddings, err
}
