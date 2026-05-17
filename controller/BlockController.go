package Controller

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"goEthereum/config"
	"goEthereum/utils"
	"log"
	"math/big"
	"net/http"
	"strconv"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gin-gonic/gin"
)

func GetBlockInfo(c *gin.Context) {
	blockNumber, err := strconv.ParseInt(c.Query("blockNumber"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid block number"})
		return
	}
	client := utils.GetEthClient()
	defer client.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	block, err := client.BlockByNumber(ctx, big.NewInt(blockNumber))

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to get block"})
		return
	}
	fmt.Println("block txn count:", len(block.Transactions()))
	count, err := client.TransactionCount(ctx, block.Hash())
	//解析block信息
	blockInfo := BlockInfo{
		Number:           block.Number().Uint64(),
		Time:             block.Time(),
		Difficulty:       block.Difficulty().Uint64(),
		Hash:             block.Hash().Hex(),
		TransactionCount: count,
	}
	c.JSON(http.StatusOK, gin.H{"block": blockInfo})

}

func SendTransaction(c *gin.Context) {
	amount, _ := new(big.Int).SetString(c.Query("amount"), 10) // 直接用金额单位为wei
	toAddress := common.HexToAddress(c.Query("toAddress"))

	config := config.GetConfig()
	client := utils.GetEthClient()
	defer client.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	privateKey, err := crypto.HexToECDSA(config.Sender.PrivateKey)
	if err != nil {
		log.Fatal(err)
	}

	//从私钥中获取公钥 从公钥中获取地址
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	//获取nonce
	nonce, err := client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	gasLimit := uint64(21000) // in units

	//获取gasPrice
	gasPrice, err := client.SuggestGasPrice(ctx)
	if err != nil {
		log.Fatal(err)
	}

	tx := types.NewTransaction(nonce, toAddress, amount, gasLimit, gasPrice, nil)

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		log.Fatal(err)
	}

	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal(err)
	}
	c.JSON(http.StatusOK, gin.H{"transactionHash": signedTx.Hash().Hex()})
}

type BlockInfo struct {
	Number           uint64
	Time             uint64
	Difficulty       uint64
	Hash             string
	TransactionCount uint
}
