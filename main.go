package main

import (
	"fmt"

	"github.com/decembaek/coin/blockchain"
)

// B1
// 	b1Hash = (data + "")

// B2
// 	b2Hash = (data + b1Hash)

// B3
// 	b3Hash = (data + b2Hash)

// func main() {
// 	genesisBlock := block{data: "Genesis Block", hash: "", prevHash: ""}
// 	// genesisBlock.hash = sha256.Sum256([]byte(genesisBlock.data + genesisBlock.prevHash))
// 	hash := sha256.Sum256([]byte(genesisBlock.data + genesisBlock.prevHash))
// 	hexHash := fmt.Sprintf("%x", hash)
// 	genesisBlock.hash = hexHash
// 	fmt.Println(genesisBlock)
// }

// type block struct {
// 	data string
// 	hash string
// 	prevHash string
// }

// type blockchain struct {
// 	blocks []block
// }

// func (b *blockchain) getLastHash() string {
// 	if len(b.blocks) > 0 {
// 		return b.blocks[len(b.blocks) - 1].hash
// 	}
// 	return ""
// }

// func (b *blockchain) addBlock(data string){
// 	newBlock := block{data: data, hash: "", prevHash: b.getLastHash()}
// 	hash := sha256.Sum256([]byte(newBlock.data + newBlock.prevHash))
// 	newBlock.hash = fmt.Sprintf("%x", hash)
// 	b.blocks = append(b.blocks, newBlock)
// }

// func (b *blockchain) listBlocks() {
// 	for _, block := range b.blocks {
// 		fmt.Printf("Data: %s\n", block.data)
// 		fmt.Printf("Hash: %s\n", block.hash)
// 		fmt.Printf("PreHash: %s\n", block.prevHash)
// 	}
// }

// func main() {
// 	chain := blockchain{}
// 	chain.addBlock("Genesis Block")
// 	chain.addBlock("Second Block")
// 	chain.addBlock("Third Block")
// 	chain.listBlocks()
// }

func main() {
	chain := blockchain.GetBlockchain()
	chain.AddBlock("Second Block")
	chain.AddBlock("Third Block")
	chain.AddBlock("Fourth Block")
	for _, block := range chain.AllBlocks() {
		fmt.Printf("Data: %s\n", block.Data)
		fmt.Printf("Hash: %s\n", block.Hash)
		fmt.Printf("Prev Hash: %s\n", block.PrevHash)
	}
}