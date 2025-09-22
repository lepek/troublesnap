package cmd

import (
	"fmt"
	"troublesnap/embeddings"
	"troublesnap/parser"

	"github.com/spf13/cobra"
)

var compareCmd = &cobra.Command{
	Use:   "compare [new-bundle] [store]",
	Short: "Compare a new bundle with stored snapshots",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		newBundle := args[0]
		storeDir := args[1]

		// 1. Parse and embed the new bundle
		text, err := parser.ParseBundle(newBundle)
		if err != nil {
			fmt.Printf("Error parsing new bundle: %v\n", err)
			return
		}

		newEmb, err := embeddings.GetEmbedding(text) // Usa tu wrapper a OpenAI
		if err != nil {
			fmt.Printf("Error generating embedding: %v\n", err)
			return
		}

		// 2. Load stored embeddings
		stored, err := embeddings.LoadStoredEmbeddings(storeDir)
		if err != nil {
			fmt.Printf("Error loading store: %v\n", err)
			return
		}

		// 3. Compare
		fmt.Println("🔍 Similarity results:")
		for _, s := range stored {
			sim, err := embeddings.CosineSimilarity(newEmb, s.Embedding)
			if err != nil {
				fmt.Printf("⚠️  Error comparing with %s: %v\n", s.Name, err)
				continue
			}
			fmt.Printf("- %s: %.4f\n", s.Name, sim)
		}
	},
}
