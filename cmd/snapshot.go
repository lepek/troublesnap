package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"troublesnap/embeddings"
	"troublesnap/parser"

	"github.com/spf13/cobra"
)

var useFullEmbedding bool

var snapshotCmd = &cobra.Command{
	Use:   "snapshot [bundle-path] [output-name]",
	Short: "Process a troubleshoot bundle and generate its embedding",
	Args:  cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
		bundlePath := args[0]
		outputName := "snapshot"
		if len(args) == 2 {
			outputName = args[1]
		}
		fmt.Printf("📦 Processing bundle at %s\n", bundlePath)

		txt, err := parser.ParseBundle(bundlePath)
		if err != nil {
			fmt.Printf("Error parsing bundle: %v\n", err)
			return
		}

		var emb []float64
		if useFullEmbedding {
			emb, err = embeddings.GetEmbedding(txt)
		} else {
			emb, err = embeddings.GetEmbeddingTruncated(txt)
		}
		if err != nil {
			fmt.Printf("Error generating embedding: %v\n", err)
			return
		}

		fmt.Printf("Embedding generated with length %d\n", len(emb))

		store := embeddings.StoredEmbedding{
			Name:      outputName,
			Embedding: emb,
		}
		file, err := os.Create(filepath.Join("store", outputName+".json"))
		if err != nil {
			fmt.Printf("Error saving embedding: %v\n", err)
			return
		}
		defer file.Close()
		err = json.NewEncoder(file).Encode(store)
		if err != nil {
			fmt.Printf("Error encoding embedding: %v\n", err)
			return
		}
		fmt.Println("Embedding stored successfully.")
	},
}

func init() {
	snapshotCmd.Flags().BoolVar(&useFullEmbedding, "full", false, "Use full embedding with chunking (default: false for free tier)")
}
