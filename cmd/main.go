package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"slices"

	pkg "github.com/AuraReaper/ccb3sum/pkg/compress"
	"github.com/AuraReaper/ccb3sum/pkg/utils"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("no input file provided")
	}

	inputFile := os.Args[1]
	data, err := os.ReadFile(inputFile)
	if err != nil {
		log.Println("failed to read file")
	}

	hashDigest := compress(data)
	fmt.Println(hashDigest)
}

func compress(data []byte) string {
	var chunks [][]byte

	if len(data) <= 64 {
		hashed := pkg.CompressSingelBlock(data)
		return hex.EncodeToString(utils.Digest(hashed))
	}

	if len(data) > 64 && len(data) <= 1024 {
		hashed := pkg.CompressSingleChunk(data)
		return hex.EncodeToString(hashed)
	}

	for chunk := range slices.Chunk(data, 1024) {
		chunks = append(chunks, chunk)
	}

	// custorm merklee tree
	var currentLevel [][]byte
	for i, chunk := range chunks {
		hased := pkg.CompressChunk(chunk, uint64(i), false, false)
		currentLevel = append(currentLevel, hased)
	}

	for len(currentLevel) > 1 {
		var nextLevel [][]byte
		isRoot := len(currentLevel) == 2

		for i := 0; i+1 < len(currentLevel); i += 2 {
			leftChild := currentLevel[i]
			rightChild := currentLevel[i+1]
			parentHash := pkg.CompressChunk(slices.Concat(leftChild, rightChild), 0, isRoot, true)
			nextLevel = append(nextLevel, parentHash)
		}

		// each time till the end we carry the odd last idx and at the end we have len size 2 it auto-gives the final output
		if len(currentLevel)%2 == 1 {
			nextLevel = append(nextLevel, currentLevel[len(currentLevel)-1])
		}

		currentLevel = nextLevel
	}

	output := utils.Digest(utils.BytesToUint32s(currentLevel[0]))
	return hex.EncodeToString(output)
}
